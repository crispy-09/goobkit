#!/bin/sh
# Sets up the Goob apps in one go: asks which ones you want, installs what building them needs, builds and installs
# them, and deletes everything it made along the way. Run it again later to update them, or with --uninstall to
# remove them.
#
#   curl -fsSL https://raw.githubusercontent.com/crispy-09/goobkit/master/scripts/setup.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/crispy-09/goobkit/master/scripts/setup.sh | sh -s -- --dry-run
#   scripts/setup.sh --help
#
# macOS and Linux. It asks its questions on the terminal (it works when piped like the first line). Each app is
# built by its own scripts/install.sh, in a temporary folder with GoobKit beside it; Go, npm and compiler caches go
# into that folder too, so nothing is left behind but the apps, the programs it installed for the build (listed at
# the end, with the command that removes them) and a small state file (setup-state, below).
#
# Development switches (environment variables):
#   GOOB_REPO_BASE      where the repositories are cloned from, instead of https://github.com/crispy-09; it must hold
#                       goobkit.git, goobmusic.git, gooblink.git, goobmessages.git and goobbar.git
#                       (for example file:///path/to/bare-clones, to try local changes)
#   GOOB_BREW_PREFIXES  the Homebrew folders looked in for brew and libmpv (default: "/opt/homebrew /usr/local")
#   XDG_DATA_HOME       the state file is $XDG_DATA_HOME/goob/setup-state (default ~/.local/share/goob/setup-state)
#   GOOBBAR_HOME        GoobBar's folder, where GoobLink's Touch Bar plugin goes (as GoobLink's scripts use it)
#   GOOB_TEST_PLATFORM  with --dry-run only: pretend to be darwin-amd64, darwin-arm64, linux-amd64 or linux-arm64
#                       when choosing the Go and Node.js downloads (their checksums are looked up for real)
#   GOOB_TEST_MACOS     pretend to run this macOS version (for example 11.7), to see which apps are offered
set -eu

GOOB_BASE=${GOOB_REPO_BASE:-https://github.com/crispy-09}
GOOB_BASE=${GOOB_BASE%/}
# What the apps need, in one place.
GO_NEED=1.26          # the apps' go.mod: go 1.26.0
GO_VERSION=1.26.11    # downloaded from go.dev when your Go is missing or older (needs macOS 12)
NODE_VERSION=22.23.5  # downloaded from nodejs.org when your Node.js is missing or older (22 LTS: macOS 11 and newer)
WAILS_VERSION=v3.1.0  # the apps' go.mod pins this version of the Wails command line
MACOS_MIN_APPS=12     # GoobMusic, GoobLink, GoobMessages (and the Go above)
MACOS_MIN_BAR=14      # GoobBar
BREW_PREFIXES=${GOOB_BREW_PREFIXES-/opt/homebrew /usr/local}
STATE_FILE="${XDG_DATA_HOME:-$HOME/.local/share}/goob/setup-state"
HOMEBREW_INSTALLER=https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh
PHONE_APP_DOCS=https://github.com/crispy-09/gooblink#installing-the-phone-app

ALL="music link messages bar plugin" # the order of the checklist
ORDER="music messages link bar plugin" # the order of the builds (the plugin needs GoobBar and GoobLink first)

usage() {
	cat <<'EOF'
Sets up the Goob apps: asks which ones you want, installs what building them needs, builds
and installs them, then deletes everything it made along the way. Run it again to update.

  curl -fsSL https://raw.githubusercontent.com/crispy-09/goobkit/master/scripts/setup.sh | sh

Options (after "sh -s --" when piped):
  --apps LIST      which apps, without asking: music, link, messages, bar, plugin (comma-separated)
  --sign-id ID     macOS: the code-signing identity to sign with (its name or SHA-1, as
                   "security find-identity -p codesigning" shows them; a certificate you
                   made in Keychain Access works too: GoobBar's README, "No Apple developer
                   account?")
  --adhoc          macOS: sign without an identity (the apps then can't talk to each other)
  --system         macOS: install into /Applications instead of ~/Applications
  --prefix DIR     install somewhere else (passed on to each app's scripts/install.sh)
  --yes            don't ask: take the defaults, and install what the build needs
  --rebuild        build again even what is up to date
  --system-tools   install missing Go and Node.js with Homebrew or your package manager
                   (they stay), instead of downloading them for this run only
  --uninstall      remove apps (only the apps; never their settings or data)
  --dry-run        go through the questions and show what would be done, without doing it
  -h, --help       this text

Go and Node.js: yours are used when new enough; otherwise the official builds are downloaded
into the temporary folder (checksums verified) and deleted at the end.
Apps go to ~/Applications on macOS, and to ~/.local on Linux (as each app's install script
does). Nothing is opened for you. What it installed is remembered in
~/.local/share/goob/setup-state, so the next run can offer updates.
EOF
}

# ---- output -------------------------------------------------------------------------------------------------------
BOLD="" RED="" GREEN="" RESET=""
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ] && [ "${TERM:-dumb}" != dumb ] && command -v tput >/dev/null 2>&1 &&
	[ "$(tput colors 2>/dev/null || echo 0)" -ge 8 ] 2>/dev/null; then
	BOLD=$(tput bold) RED=$(tput setaf 1) GREEN=$(tput setaf 2) RESET=$(tput sgr0)
fi
say() { printf '%s\n' "$*"; }
heading() { printf '\n%s%s%s\n' "$BOLD" "$*" "$RESET"; }
die() {
	printf '%s%s%s\n' "$RED" "$*" "$RESET" >&2
	exit 1
}
# A path with the home folder shown as ~.
pretty() {
	case $1 in
	"$HOME"/*) printf '~/%s' "${1#"$HOME"/}" ;;
	*) printf '%s' "$1" ;;
	esac
}
# Quote a word for showing it in a command line.
q() {
	case $1 in
	*[!A-Za-z0-9_./=:@,+-]* | '') printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")" ;;
	*) printf '%s' "$1" ;;
	esac
}

# ---- small helpers ------------------------------------------------------------------------------------------------
setv() { eval "$1=\$2"; }
getv() { eval "printf '%s' \"\${$1-}\""; }
inset() {
	case " $2 " in *" $1 "*) return 0 ;; esac
	return 1
}
delset() {
	ds_out=""
	for ds_w in $2; do [ "$ds_w" = "$1" ] || ds_out="$ds_out $ds_w"; done
	printf '%s' "${ds_out# }"
}
# The keys of $1 in the build order.
ordered() {
	o_out=""
	for o_k in $ORDER; do inset "$o_k" "$1" && o_out="$o_out $o_k"; done
	printf '%s' "${o_out# }"
}
names() {
	n_out=""
	for n_k in $1; do n_out="$n_out, $(name_of "$n_k")"; done
	printf '%s' "${n_out#, }"
}
# version_ge A B: is the dotted version A at least B?
version_ge() {
	awk -v a="$1" -v b="$2" 'BEGIN { n = split(a, x, "."); m = split(b, y, ".");
		for (i = 1; i <= (n > m ? n : m); i++) { if (x[i] + 0 > y[i] + 0) exit 0; if (x[i] + 0 < y[i] + 0) exit 1 }
		exit 0 }'
}
short() { printf '%.7s' "$1"; }

name_of() {
	case $1 in
	music) say GoobMusic ;; link) say GoobLink ;; messages) say GoobMessages ;; bar) say GoobBar ;;
	plugin) say "GoobLink's Touch Bar plugin" ;;
	esac
}
desc_of() {
	case $1 in
	music) say "A music player for your own Subsonic or Navidrome server." ;;
	link) say "Links your Android phone to this computer (the phone app is installed separately)." ;;
	messages) say "Your phone's text messages (Google Messages) on the desktop. Unofficial." ;;
	bar) say "Shows what is playing, with lyrics, and plugins on the Touch Bar." ;;
	plugin) say "Your phone's notifications on the Touch Bar. Needs GoobBar, GoobLink and a signing identity." ;;
	esac
}
repo_of() {
	case $1 in music) say goobmusic ;; link | plugin) say gooblink ;; messages) say goobmessages ;; bar) say goobbar ;; kit) say goobkit ;; esac
}
dir_of() {
	case $1 in music) say GoobMusic ;; link | plugin) say GoobLink ;; messages) say GoobMessages ;; bar) say GoobBar ;; kit) say GoobKit ;; esac
}
sign_var_of() {
	case $1 in music) say GOOBMUSIC_SIGN_ID ;; link | plugin) say GOOBLINK_SIGN_ID ;; messages) say GOOBMESSAGES_SIGN_ID ;; esac
}
uses_kit() { [ "$1" != bar ]; } # GoobBar's build uses the settings page committed in its own repository

# ---- the terminal -------------------------------------------------------------------------------------------------
HAVE_TTY=0
if (: </dev/tty) 2>/dev/null; then HAVE_TTY=1; fi
can_ask() { [ "$HAVE_TTY" = 1 ]; }
need_tty() {
	can_ask || die "This needs an answer, but there is no terminal to ask on. Run it in a terminal, or say everything with options: --yes --apps music,link,messages,bar (and on a Mac --sign-id or --adhoc). See --help."
}
# ask PROMPT: the answer in REPLY.
ask() {
	need_tty
	printf '%s' "$1"
	if ! IFS= read -r REPLY </dev/tty; then
		say ""
		die "No answer (the input ended). Nothing more was done."
	fi
}
# yesno PROMPT DEFAULT(y|n): --yes answers yes.
yesno() {
	[ "$OPT_YES" = 1 ] && return 0
	if [ "$2" = y ]; then yn_hint="[Y/n]"; else yn_hint="[y/N]"; fi
	while :; do
		ask "$1 $yn_hint "
		case $REPLY in
		'') [ "$2" = y ] && return 0 || return 1 ;;
		y | Y | yes | Yes | YES) return 0 ;;
		n | N | no | No | NO) return 1 ;;
		esac
		say "Please answer y or n."
	done
}

# ---- options ------------------------------------------------------------------------------------------------------
OPT_APPS="" OPT_SYSTEM_TOOLS=0 OPT_YES=0 OPT_SIGN="" OPT_ADHOC=0 OPT_SYSTEM=0 OPT_PREFIX="" OPT_UNINSTALL=0 OPT_DRY=0 OPT_REBUILD=0
parse_args() {
	while [ $# -gt 0 ]; do
		case $1 in
		--apps) [ $# -ge 2 ] || die "--apps needs a list, for example --apps music,link"; OPT_APPS=$2; shift ;;
		--apps=*) OPT_APPS=${1#--apps=} ;;
		--sign-id) [ $# -ge 2 ] && [ -n "$2" ] || die "--sign-id needs an identity (its name or SHA-1)"; OPT_SIGN=$2; shift ;;
		--sign-id=*) OPT_SIGN=${1#--sign-id=} ;;
		--adhoc) OPT_ADHOC=1 ;;
		--system) OPT_SYSTEM=1 ;;
		--prefix) [ $# -ge 2 ] && [ -n "$2" ] || die "--prefix needs a folder"; OPT_PREFIX=$2; shift ;;
		--prefix=*) OPT_PREFIX=${1#--prefix=} ;;
		--yes | -y) OPT_YES=1 ;;
		--rebuild) OPT_REBUILD=1 ;;
		--system-tools) OPT_SYSTEM_TOOLS=1 ;;
		--uninstall) OPT_UNINSTALL=1 ;;
		--dry-run | -n) OPT_DRY=1 ;;
		-h | --help) usage; exit 0 ;;
		*) die "Unknown option: $1 (see --help)" ;;
		esac
		shift
	done
	[ -n "$OPT_SIGN" ] && [ "$OPT_ADHOC" = 1 ] && die "Use --sign-id or --adhoc, not both."
	[ -n "$OPT_PREFIX" ] && [ "$OPT_SYSTEM" = 1 ] && die "Use --prefix or --system, not both."
	if [ -n "$OPT_PREFIX" ]; then
		case $OPT_PREFIX in /*) ;; *) OPT_PREFIX="$(pwd)/$OPT_PREFIX" ;; esac
		OPT_PREFIX=${OPT_PREFIX%/}
	fi
	if [ -n "$OPT_APPS" ]; then
		APPS_LIST=""
		for a in $(printf '%s' "$OPT_APPS" | tr ',' ' ' | tr '[:upper:]' '[:lower:]'); do
			case $a in
			all) APPS_LIST="music link messages bar plugin" ;;
			music | goobmusic) APPS_LIST="$APPS_LIST music" ;;
			link | gooblink) APPS_LIST="$APPS_LIST link" ;;
			messages | goobmessages) APPS_LIST="$APPS_LIST messages" ;;
			bar | goobbar) APPS_LIST="$APPS_LIST bar" ;;
			plugin | bar-plugin) APPS_LIST="$APPS_LIST plugin" ;;
			*) die "Unknown app in --apps: $a (choose from music, link, messages, bar, plugin)" ;;
			esac
		done
		OPT_APPS=$(ordered "$APPS_LIST")
		[ -n "$OPT_APPS" ] || die "--apps names no app"
	fi
}

# ---- the state file -----------------------------------------------------------------------------------------------
# KEY=value lines, read and never run:  sign=adhoc|none|<SHA-1>   app.<key>=<commit> <GoobKit commit> <sign> <where>
# <where> is default, system, or a folder (for the plugin: its path). Commits are full hashes.
LAST_SIGN=""
load_state() {
	for ls_k in $ALL; do setv "STC_$ls_k" ""; done
	[ -f "$STATE_FILE" ] || return 0
	while IFS= read -r ls_line || [ -n "$ls_line" ]; do
		case $ls_line in
		sign=*) LAST_SIGN=${ls_line#sign=} ;;
		app.*=*)
			ls_line=${ls_line#app.}
			ls_k=${ls_line%%=*}
			inset "$ls_k" "$ALL" || continue
			ls_v=${ls_line#*=}
			setv "STC_$ls_k" "${ls_v%% *}"; ls_v=${ls_v#* }
			setv "STK_$ls_k" "${ls_v%% *}"; ls_v=${ls_v#* }
			setv "STS_$ls_k" "${ls_v%% *}"; ls_v=${ls_v#* }
			setv "STL_$ls_k" "$ls_v"
			;;
		esac
	done <"$STATE_FILE"
}
installed_keys() {
	ik_out=""
	for ik_k in $ORDER; do [ -n "$(getv "STC_$ik_k")" ] && ik_out="$ik_out $ik_k"; done
	printf '%s' "${ik_out# }"
}
write_state() {
	[ "$OPT_DRY" = 1 ] && return 0
	if [ -z "$(installed_keys)" ]; then
		rm -f "$STATE_FILE"
		rmdir "$(dirname "$STATE_FILE")" 2>/dev/null || true
		return 0
	fi
	mkdir -p "$(dirname "$STATE_FILE")"
	(
		umask 077
		{
			say "# Written by GoobKit's scripts/setup.sh: which Goob apps it installed, where, and from which commits."
			say "# No secrets. If you delete this file, the script forgets them (the apps themselves stay)."
			say "version=1"
			say "sign=$LAST_SIGN"
			for ws_k in $ORDER; do
				ws_c=$(getv "STC_$ws_k")
				[ -n "$ws_c" ] || continue
				printf 'app.%s=%s %s %s %s\n' "$ws_k" "$ws_c" "$(getv "STK_$ws_k")" "$(getv "STS_$ws_k")" "$(getv "STL_$ws_k")"
			done
		} >"$STATE_FILE.new"
	)
	mv -f "$STATE_FILE.new" "$STATE_FILE"
}

# ---- where each app goes ------------------------------------------------------------------------------------------
apps_dir() { # macOS: the folder the .app goes into
	case $1 in default) printf '%s' "$HOME/Applications" ;; system) printf '/Applications' ;; *) printf '%s' "$1" ;; esac
}
plugin_path() { printf '%s' "${GOOBBAR_HOME:-$HOME/Library/Application Support/GoobBar}/Plugins/dev.goob.link.bar.goobplugin"; }
# What the app is installed as (macOS: the .app; Linux: the program).
app_path() {
	if [ "$1" = plugin ]; then plugin_path; return; fi
	if [ "$OS" = Darwin ]; then
		printf '%s/%s.app' "$(apps_dir "$2")" "$(dir_of "$1")"
		return
	fi
	case $2 in default) ap_p="" ;; *) ap_p=$2 ;; esac
	case $1 in
	link) printf '%s/GoobLink' "${ap_p:-$HOME/.local/opt/goob}" ;;
	music) printf '%s/opt/goob/goobmusic' "${ap_p:-$HOME/.local}" ;;
	messages) printf '%s/opt/goob/goobmessages' "${ap_p:-$HOME/.local}" ;;
	esac
}
# The program that runs when the app runs (to see whether it is running).
exe_path() {
	if [ "$1" = plugin ]; then printf '%s/' "$(plugin_path)"; return; fi
	if [ "$OS" != Darwin ]; then app_path "$1" "$2"; return; fi
	case $1 in
	music) printf '%s/Contents/MacOS/goobmusic' "$(app_path music "$2")" ;;
	messages) printf '%s/Contents/MacOS/goobmessages' "$(app_path messages "$2")" ;;
	link) printf '%s/Contents/MacOS/GoobLink' "$(app_path link "$2")" ;;
	bar) printf '%s/Contents/MacOS/' "$(app_path bar "$2")" ;; # GoobBar and its Now Playing plugin
	esac
}
is_present() { [ -e "$(app_path "$1" "$2")" ]; }
# Is a program running whose path starts with $1?
is_running() {
	{
		ps -A -o args= 2>/dev/null
		[ "$OS" = Darwin ] && ps -A -o comm= 2>/dev/null
	} | P="$1" awk 'index($0, ENVIRON["P"]) == 1 { found = 1 } END { exit !found }'
}
where_text() {
	case $1 in default) printf 'the usual place' ;; system) printf '/Applications' ;; *) pretty "$1" ;; esac
}
loc_for() { # the location to use for app $1 in this run
	if [ "$OPT_SYSTEM" = 1 ]; then printf system
	elif [ -n "$OPT_PREFIX" ]; then printf '%s' "$OPT_PREFIX"
	elif [ -n "$(getv "STC_$1")" ] && [ "$1" != plugin ]; then getv "STL_$1"
	else printf default
	fi
}

# ---- the machine --------------------------------------------------------------------------------------------------
has_touch_bar() {
	pgrep -x TouchBarServer >/dev/null 2>&1 || ioreg -l -w0 2>/dev/null | grep -q -E '\+-o (dfr-drv|dispdfr)'
}
# The components this machine can take (OFFERED), and why the others aren't offered (HIDDEN_WHY).
work_out_offered() {
	OFFERED="music link messages"
	HIDDEN_WHY=""
	if [ "$OS" != Darwin ]; then
		HIDDEN_WHY="GoobBar isn't offered: it is for Macs with a Touch Bar."
		return
	fi
	MACOS_VER=${GOOB_TEST_MACOS:-$(sw_vers -productVersion 2>/dev/null || echo 0)}
	mv_major=${MACOS_VER%%.*}
	case $mv_major in '' | *[!0-9]*) mv_major=0 ;; esac
	if [ "$mv_major" -lt "$MACOS_MIN_APPS" ]; then
		OFFERED=""
		HIDDEN_WHY="This Mac runs macOS $MACOS_VER. The Goob apps need macOS $MACOS_MIN_APPS or newer (GoobBar $MACOS_MIN_BAR), and so does the Go that builds them."
	elif [ "$mv_major" -lt "$MACOS_MIN_BAR" ]; then
		HIDDEN_WHY="GoobBar isn't offered: it needs macOS $MACOS_MIN_BAR or newer (this Mac runs $MACOS_VER)."
	elif has_touch_bar; then
		OFFERED="music link messages bar plugin"
	else
		HIDDEN_WHY="GoobBar isn't offered: this Mac has no Touch Bar, and GoobBar shows everything there."
	fi
}

# ---- signing (macOS) ----------------------------------------------------------------------------------------------
# "SHA-1 kind name" lines, kind being "team" (a certificate issued through Apple, with a developer Team ID) or
# "own" (a certificate without one, such as one made in Keychain Access: the apps then trust each other through
# that same certificate). `security find-identity -v` lists only certificates trusted through a chain, which a
# self-signed one isn't, so the full list is read and the ones not trusted only for that reason are kept; expired
# or revoked ones are left out.
identities() {
	security find-identity -p codesigning 2>/dev/null | awk '
		/Valid identities only/ { exit }
		match($0, /^ *[0-9]+\) [0-9A-Fa-f]{40} "/) {
			sha = substr($0, RSTART, RLENGTH); sub(/^ *[0-9]+\) /, "", sha); sha = substr(sha, 1, 40)
			rest = substr($0, RSTART + RLENGTH)
			status = ""
			if (match(rest, /" \([A-Z_]+\)$/)) { status = substr(rest, RSTART + 3, RLENGTH - 4); rest = substr(rest, 1, RSTART - 1) }
			else if (substr(rest, length(rest), 1) == "\"") { rest = substr(rest, 1, length(rest) - 1) }
			else next
			if (status != "" && status != "CSSMERR_TP_NOT_TRUSTED") next
			kind = (status == "" && rest ~ /^(Apple Development|Apple Distribution|Developer ID Application|Mac Developer|3rd Party Mac Developer Application): /) ? "team" : "own"
			if (!(sha in seen)) { seen[sha] = 1; print sha " " kind " " rest }
		}'
}
# The SHA-1 of the identity named or hashed $1, or nothing.
resolve_identity() {
	ri_want=$(printf '%s' "$1" | tr '[:lower:]' '[:upper:]')
	identities | while IFS= read -r ri_line; do
		ri_sha=$(printf '%s' "${ri_line%% *}" | tr '[:lower:]' '[:upper:]')
		ri_name=${ri_line#* }; ri_name=${ri_name#* }
		if [ "$ri_sha" = "$ri_want" ] || [ "$ri_name" = "$1" ]; then
			printf '%s\n' "$ri_sha"
			break
		fi
	done
}
# "name", or "name (your own certificate, no Apple team)", for the identity hashed $1.
identity_label() {
	il_name=${1#* }; il_kind=${il_name%% *}; il_name=${il_name#* }
	if [ "$il_kind" = own ]; then printf '%s (your own certificate, no Apple team)\n' "$il_name"; else printf '%s\n' "$il_name"; fi
}
identity_name() {
	identities | while IFS= read -r in_line; do
		if [ "$(printf '%s' "${in_line%% *}" | tr '[:lower:]' '[:upper:]')" = "$1" ]; then
			identity_label "$in_line"
			break
		fi
	done
}
sign_text() {
	case $1 in adhoc) printf 'ad hoc (no identity)' ;; none | '') printf 'not signed' ;; *) printf '%s' "$(identity_name "$1")" ;; esac
}
adhoc_limits() {
	say "Without an identity, this is what will not work:"
	for al_k in $1; do
		case $al_k in
		bar) say "  - GoobBar runs, but shows no plugins at all (not even what is playing, or lyrics), sees no"
			say "    music player and can't add plugins. At most its own brightness and volume buttons work." ;;
		music) say "  - GoobMusic: GoobBar and GoobLink can't see or control what it plays." ;;
		link) say "  - GoobLink: it can't see music players, its Touch Bar plugin can't be used, and its command"
			say "    line can't reach the running app. (It hasn't been tried with a real phone like this.)" ;;
		messages) say "  - GoobMessages works on its own; only its appearance setting isn't shared with signed apps." ;;
		esac
	done
	say "  - After every update, macOS may ask again whether the apps may use their keychain items"
	say "    (and GoobLink: Bluetooth and notifications). Choose Always Allow."
	say "  - The apps share their appearance setting with each other, but not with signed Goob apps."
}
# Sets SIGN: adhoc, none (Linux) or a SHA-1. $1 = the components being built; $2 = 1 to reuse the last choice.
choose_signing() {
	if [ "$OS" != Darwin ]; then SIGN=none; return; fi
	if [ "$OPT_ADHOC" = 1 ]; then
		SIGN=adhoc
		heading "Signing: none (ad hoc), as asked."
		adhoc_limits "$1"
		return
	fi
	if [ -n "$OPT_SIGN" ]; then
		SIGN=$(resolve_identity "$OPT_SIGN")
		[ -n "$SIGN" ] || die "No code-signing identity called \"$OPT_SIGN\" was found. Yours are listed by: security find-identity -p codesigning (no Apple developer account? Make your own certificate: GoobBar's README, \"No Apple developer account?\")"
		return
	fi
	cs_prev=""
	case $LAST_SIGN in
	adhoc) cs_prev=adhoc ;;
	'' | none) ;;
	*) [ -n "$(resolve_identity "$LAST_SIGN")" ] && cs_prev=$LAST_SIGN ;;
	esac
	if [ -n "$cs_prev" ] && { [ "$2" = 1 ] || [ "$OPT_YES" = 1 ] || ! can_ask; }; then
		SIGN=$cs_prev
		say "Signing as last time: $(sign_text "$SIGN")."
		[ "$SIGN" = adhoc ] && adhoc_limits "$1"
		return
	fi
	if [ "$OPT_YES" = 1 ] || ! can_ask; then
		die "Choose how to sign the apps: --sign-id \"<identity>\" (see: security find-identity -p codesigning; no Apple developer account? GoobBar's README, \"No Apple developer account?\") or --adhoc."
	fi
	heading "Signing"
	say "The Goob apps only talk to each other (music on the Touch Bar, GoobLink's plugin, and so on) when they"
	say "are signed the same way: by the same Apple developer team, or with the same certificate of your own."
	say "For that you need a code-signing identity in your keychain, such as the free \"Apple Development\" one"
	say "that Xcode makes (Xcode > Settings > Accounts). No Apple developer account? Make your own in Keychain"
	say "Access (Certificate Assistant > Create a Certificate..., Self-Signed Root, Code Signing), as GoobBar's"
	say "README explains (\"No Apple developer account? Make your own signing certificate\"), and pick it here."
	while :; do
		cs_list=$(identities)
		cs_n=0
		cs_default=""
		say ""
		if [ -n "$cs_list" ]; then
			while IFS= read -r cs_line; do
				cs_n=$((cs_n + 1))
				say "  $cs_n) $(identity_label "$cs_line")"
				cs_sha=$(printf '%s' "${cs_line%% *}" | tr '[:lower:]' '[:upper:]')
				[ "$cs_sha" = "$cs_prev" ] && cs_default=$cs_n
			done <<EOF
$cs_list
EOF
		else
			say "  (No code-signing identity was found on this Mac.)"
		fi
		cs_adhoc=$((cs_n + 1))
		say "  $cs_adhoc) No identity (ad hoc)"
		[ -n "$cs_default" ] || { if [ "$cs_prev" = adhoc ] || [ "$cs_n" = 0 ]; then cs_default=$cs_adhoc; else cs_default=1; fi; }
		ask "Which one? [$cs_default] "
		[ -n "$REPLY" ] || REPLY=$cs_default
		case $REPLY in *[!0-9]*) say "Please type one of the numbers."; continue ;; esac
		if [ "$REPLY" -ge 1 ] && [ "$REPLY" -le "$cs_n" ]; then
			SIGN=$(printf '%s\n' "$cs_list" | sed -n "${REPLY}p" | cut -d' ' -f1 | tr '[:lower:]' '[:upper:]')
			return
		elif [ "$REPLY" = "$cs_adhoc" ]; then
			say ""
			adhoc_limits "$1"
			if yesno "Go on without an identity?" n; then SIGN=adhoc; return; fi
		else
			say "Please type one of the numbers."
		fi
	done
}

# ---- what the build needs -----------------------------------------------------------------------------------------
# The machine, for the downloads: PLAT_OS (darwin|linux) and PLAT_ARCH (amd64|arm64, empty when neither).
detect_platform() {
	if [ -n "${GOOB_TEST_PLATFORM:-}" ]; then
		[ "$OPT_DRY" = 1 ] || die "GOOB_TEST_PLATFORM only works with --dry-run."
		PLAT_OS=${GOOB_TEST_PLATFORM%-*} PLAT_ARCH=${GOOB_TEST_PLATFORM#*-}
		return 0
	fi
	if [ "$OS" = Darwin ]; then PLAT_OS=darwin; else PLAT_OS=linux; fi
	dp_m=$(uname -m)
	# A shell running under Rosetta reports x86_64 on an Apple silicon Mac; the native build is the right one.
	if [ "$OS" = Darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null)" = 1 ]; then dp_m=arm64; fi
	case $dp_m in
	arm64 | aarch64) PLAT_ARCH=arm64 ;;
	x86_64 | amd64) PLAT_ARCH=amd64 ;;
	*) PLAT_ARCH="" ;;
	esac
}
go_file() { printf 'go%s.%s-%s.tar.gz' "$GO_VERSION" "$PLAT_OS" "$PLAT_ARCH"; }
go_url() { printf 'https://go.dev/dl/%s' "$(go_file)"; }
node_file() {
	nf_a=$PLAT_ARCH
	[ "$nf_a" = amd64 ] && nf_a=x64
	nf_ext=tar.gz
	[ "$PLAT_OS" = linux ] && command -v xz >/dev/null 2>&1 && nf_ext=tar.xz
	printf 'node-v%s-%s-%s.%s' "$NODE_VERSION" "$PLAT_OS" "$nf_a" "$nf_ext"
}
node_url() { printf 'https://nodejs.org/dist/v%s/%s' "$NODE_VERSION" "$(node_file)"; }
fetch() { # URL FILE (FILE "-" prints it)
	if command -v curl >/dev/null 2>&1; then
		if [ "$2" = - ]; then curl -fsSL "$1"; else curl -fsSL -o "$2" "$1"; fi
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$2" "$1"
	else
		return 1
	fi
}
# The SHA-256 the project publishes for the file: go.dev's JSON listing, Node's SHASUMS256.txt.
published_sha() {
	case $1 in
	go) fetch 'https://go.dev/dl/?mode=json&include=all' - 2>/dev/null |
		awk -v f="\"filename\": \"$(go_file)\"" 'index($0, f) { hit = 1 } hit && /"sha256"/ { gsub(/.*"sha256": *"|".*/, ""); print; exit }' ;;
	node) fetch "https://nodejs.org/dist/v$NODE_VERSION/SHASUMS256.txt" - 2>/dev/null |
		awk -v f="$(node_file)" '$2 == f { print $1; exit }' ;;
	esac
}
sha256_of() {
	if command -v shasum >/dev/null 2>&1; then shasum -a 256 "$1" | cut -d' ' -f1; else sha256sum "$1" | cut -d' ' -f1; fi
}

go_version() { go version 2>/dev/null | sed -n 's/.*go\([0-9][0-9]*\.[0-9][0-9.]*\).*/\1/p' | head -n 1; }
node_ok() {
	no_v=$1
	no_major=${no_v%%.*}
	case $no_major in '' | *[!0-9]*) return 1 ;; esac
	[ "$no_major" -ge 23 ] && return 0
	[ "$no_major" = 22 ] && { version_ge "$no_v" 22.12; return; }
	[ "$no_major" = 20 ] && { version_ge "$no_v" 20.19; return; }
	return 1
}
wails_ok() { [ -x "$1" ] && [ "$("$1" version 2>&1 | head -n 1 | tr -d '[:space:]')" = "$WAILS_VERSION" ]; }
clt_ok() { xcode-select -p >/dev/null 2>&1 && xcrun --find clang >/dev/null 2>&1; }
libmpv_ok() {
	for lm_p in $BREW_PREFIXES; do [ -e "$lm_p/lib/libmpv.dylib" ] && return 0; done
	return 1
}
# Finds Homebrew: on the PATH, or in its usual folders (then added to the PATH for this run).
find_brew() {
	command -v brew >/dev/null 2>&1 && return 0
	for fb_p in $BREW_PREFIXES; do
		if [ -x "$fb_p/bin/brew" ]; then
			PATH="$fb_p/bin:$PATH"
			export PATH
			return 0
		fi
	done
	return 1
}
brew_works() { find_brew && brew --version >/dev/null 2>&1; }
git_ok() {
	if [ "$OS" = Darwin ] && ! xcode-select -p >/dev/null 2>&1; then
		# /usr/bin/git without the command line tools only opens Apple's installer
		case $(command -v git 2>/dev/null) in /usr/bin/git | '') return 1 ;; esac
	fi
	command -v git >/dev/null 2>&1
}

# macOS: Apple's command line tools come first (git, the compilers, codesign): said before any question.
ensure_clt() {
	[ "$OS" = Darwin ] || return 0
	clt_ok && return 0
	heading "First: Apple's command line tools"
	say "This Mac doesn't have Apple's command line tools yet. Every Goob app needs them to be built"
	say "(they bring git, the compilers and code signing); Apple installs them with its own installer."
	if [ "$OPT_DRY" = 1 ]; then
		say "(Dry run: would run xcode-select --install and wait for it.)"
		return 0
	fi
	need_tty
	yesno "Open Apple's installer now?" y || die "Nothing was done. Run xcode-select --install yourself, then run this again."
	xcode-select --install >/dev/null 2>&1 || true
	while ! clt_ok; do
		say "A window from Apple has opened (it may be behind this one). Click Install there and wait until it"
		ask "says it is done. Then press Enter here (or type q to stop): "
		case $REPLY in q | Q) die "Stopped. Run this again once the command line tools are installed." ;; esac
		clt_ok || say "The command line tools aren't there yet."
	done
	DEPS_DONE_CLT=1
	say "The command line tools are installed."
}

# What the components in $1 need: NEEDS (tokens).
needs_of() {
	no_wails=0 no_go=0
	for no_k in $1; do
		case $no_k in music | link | messages) no_wails=1 no_go=1 ;; plugin) no_go=1 ;; esac
	done
	if [ "$OS" = Darwin ]; then NEEDS="clt"; else NEEDS="git"; fi
	[ "$no_go" = 1 ] && NEEDS="$NEEDS go"
	[ "$no_wails" = 1 ] && NEEDS="$NEEDS node wails"
	[ "$no_wails" = 1 ] && [ "$OS" != Darwin ] && NEEDS="$NEEDS cc pkgconfig gtk3 webkit"
	inset music "$1" && NEEDS="$NEEDS mpv"
	return 0
}
# Checks NEEDS: MISSING (tokens; go and node also when too old: GO_HAVE / NODE_HAVE then say which version is
# there), WAILS_DIR (a folder with a suitable wails3, if there is one).
check_needs() {
	MISSING="" WAILS_DIR="" GO_HAVE="" NODE_HAVE=""
	if [ "$OS" = Darwin ] && inset clt "$NEEDS"; then clt_ok || MISSING="$MISSING clt"; fi
	inset git "$NEEDS" && { command -v git >/dev/null 2>&1 || MISSING="$MISSING git"; }
	if inset go "$NEEDS"; then
		if command -v go >/dev/null 2>&1; then
			GO_HAVE=$(go_version)
			version_ge "${GO_HAVE:-0}" "$GO_NEED" || MISSING="$MISSING go"
		else
			MISSING="$MISSING go"
		fi
	fi
	if inset node "$NEEDS"; then
		if command -v node >/dev/null 2>&1 && command -v npm >/dev/null 2>&1; then
			NODE_HAVE=$(node -p 'process.versions.node' 2>/dev/null || echo 0)
			node_ok "$NODE_HAVE" || MISSING="$MISSING node"
		else
			MISSING="$MISSING node"
		fi
	fi
	if inset wails "$NEEDS"; then
		if command -v wails3 >/dev/null 2>&1 && wails_ok "$(command -v wails3)"; then
			WAILS_DIR=$(dirname "$(command -v wails3)")
		elif command -v go >/dev/null 2>&1; then
			cn_gp=$(go env GOPATH 2>/dev/null | cut -d: -f1)
			if [ -n "$cn_gp" ] && wails_ok "$cn_gp/bin/wails3"; then WAILS_DIR="$cn_gp/bin"; fi
		fi
		[ -n "$WAILS_DIR" ] || MISSING="$MISSING wails"
	fi
	if [ "$OS" = Darwin ]; then
		inset mpv "$NEEDS" && { libmpv_ok || MISSING="$MISSING mpv"; }
	else
		inset cc "$NEEDS" && { command -v gcc >/dev/null 2>&1 || command -v cc >/dev/null 2>&1 || command -v clang >/dev/null 2>&1 || MISSING="$MISSING cc"; }
		if command -v pkg-config >/dev/null 2>&1; then
			inset gtk3 "$NEEDS" && { pkg-config --exists gtk+-3.0 || MISSING="$MISSING gtk3"; }
			inset webkit "$NEEDS" && { pkg-config --exists webkit2gtk-4.1 || MISSING="$MISSING webkit"; }
			inset mpv "$NEEDS" && { pkg-config --exists mpv || MISSING="$MISSING mpv"; }
		else
			inset pkgconfig "$NEEDS" && MISSING="$MISSING pkgconfig"
			for cn_t in gtk3 webkit mpv; do inset "$cn_t" "$NEEDS" && MISSING="$MISSING $cn_t"; done
		fi
	fi
	MISSING=${MISSING# }
	return 0
}
need_text() {
	case $1 in
	clt) say "Apple's command line tools" ;;
	brew) say "Homebrew (for mpv's library)" ;;
	git) say "git" ;;
	go) say "Go $GO_NEED or newer" ;;
	node) say "Node.js 20.19 or 22.12 or newer, with npm" ;;
	mpv) say "mpv's library (for GoobMusic)" ;;
	wails) say "the Wails command line $WAILS_VERSION" ;;
	cc) say "a C compiler" ;;
	pkgconfig) say "pkg-config" ;;
	gtk3) say "the GTK 3 development files" ;;
	webkit) say "the WebKitGTK 4.1 development files" ;;
	esac
}

# Linux: the package manager, and the packages for each need.
PM=""
detect_pm() {
	for dp in pacman apt-get dnf zypper; do
		if command -v "$dp" >/dev/null 2>&1; then PM=$dp; return 0; fi
	done
	PM=""
}
pkgs_for() {
	case $PM:$1 in
	*:git) say git ;;
	pacman:go) say go ;; apt-get:go) say golang-go ;; dnf:go) say golang ;; zypper:go) say go ;;
	zypper:node) say "nodejs-default npm-default" ;; *:node) say "nodejs npm" ;;
	pacman:cc) say base-devel ;; apt-get:cc) say build-essential ;; *:cc) say gcc ;;
	pacman:pkgconfig) say pkgconf ;; dnf:pkgconfig) say pkgconf-pkg-config ;; *:pkgconfig) say pkg-config ;;
	pacman:gtk3) say gtk3 ;; apt-get:gtk3) say libgtk-3-dev ;; *:gtk3) say gtk3-devel ;;
	pacman:webkit) say webkit2gtk-4.1 ;; apt-get:webkit) say libwebkit2gtk-4.1-dev ;; dnf:webkit) say webkit2gtk4.1-devel ;; zypper:webkit) say webkit2gtk3-devel ;;
	pacman:mpv) say mpv ;; apt-get:mpv) say libmpv-dev ;; dnf:mpv) say mpv-libs-devel ;; zypper:mpv) say mpv-devel ;;
	esac
}
pkg_installed() {
	case $PM in
	pacman) pacman -Qq "$1" >/dev/null 2>&1 || pacman -Qg "$1" >/dev/null 2>&1 ;;
	apt-get) [ "$(dpkg-query -W -f='${Status}' "$1" 2>/dev/null)" = "install ok installed" ] ;;
	dnf | zypper) rpm -q "$1" >/dev/null 2>&1 ;;
	*) return 1 ;;
	esac
}
pm_install_cmd() {
	case $PM in
	pacman) printf 'sudo pacman -S --needed' ;;
	apt-get) printf 'sudo apt-get install --no-upgrade' ;;
	dnf) printf 'sudo dnf install' ;;
	zypper) printf 'sudo zypper install' ;;
	esac
}
pm_remove_cmd() {
	case $PM in
	pacman) printf 'sudo pacman -Rs' ;;
	apt-get) printf 'sudo apt-get remove --autoremove' ;;
	dnf) printf 'sudo dnf remove' ;;
	zypper) printf 'sudo zypper remove --clean-deps' ;;
	esac
}

# Leaves GoobMusic out of this run (TODO), with the reason.
drop_music() {
	TODO=$(delset music "$TODO")
	result music skipped "$1"
	SKIPPED="$SKIPPED music"
}

DEPS_DONE_BREW="" DEPS_DONE_HOMEBREW=0 DEPS_DONE_CLT=0 DEPS_DONE_PKGS=""
TOOLS_DL="" # go and/or node, downloaded into the work folder for this run
# Works out what is missing, shows it, and (after one yes, when something is installed on the system) installs it.
# Go and Node.js are downloaded into the temporary folder by default (official builds, checksums verified);
# installing them system-wide is an option. GoobMusic is left out when libmpv can't be had; nothing else blocks it.
handle_needs() {
	needs_of "$TODO"
	check_needs
	PLAN_HOMEBREW=0 PLAN_FORMULAE="" PLAN_PKGS="" TOOLS_DL="" hn_sys_tools=""
	[ "$OS" = Linux ] && detect_pm

	# mpv's library for GoobMusic.
	if inset mpv "$MISSING"; then
		if [ "$OS" = Darwin ]; then
			if brew_works; then
				PLAN_FORMULAE="mpv"
			else
				say ""
				say "GoobMusic plays through mpv's library (libmpv), which has no official standalone build; GoobMusic's"
				say "build finds it only in Homebrew's folders, and Homebrew isn't installed on this Mac."
				[ -e /opt/local/lib/libmpv.dylib ] && say "(MacPorts' mpv is there, but GoobMusic's build doesn't look in /opt/local, so it can't be used.)"
				if [ "$OPT_YES" != 1 ] && can_ask && yesno "Run Homebrew's own installer now (it asks its own questions and your password)?" n; then
					PLAN_HOMEBREW=1 PLAN_FORMULAE="mpv"
				else
					drop_music "it needs mpv's library, and this Mac has no supported way to get it without Homebrew (https://brew.sh)."
					say "GoobMusic is left out; the other apps go on."
				fi
			fi
		elif [ -z "$PM" ]; then
			drop_music "it needs mpv's library (libmpv), and no package manager this script knows was found."
			say "GoobMusic is left out: it needs mpv's library and no known package manager was found."
		fi
		[ -n "$TODO" ] || return 0
		needs_of "$TODO"
		check_needs
	fi

	# Go and Node.js: yours when new enough; otherwise downloaded for this run, or (if you choose) installed.
	for hn_t in go node; do inset "$hn_t" "$MISSING" && TOOLS_DL="$TOOLS_DL $hn_t"; done
	TOOLS_DL=${TOOLS_DL# }
	if [ -n "$TOOLS_DL" ]; then
		hn_mgr=""
		if [ "$OS" = Darwin ]; then brew_works && hn_mgr=Homebrew; elif [ -n "$PM" ]; then hn_mgr="your package manager ($PM)"; fi
		# Only what is missing can be installed: a version that is there but too old is never upgraded.
		hn_can=""
		for hn_t in $TOOLS_DL; do
			case $hn_t in go) [ -z "$GO_HAVE" ] && hn_can="$hn_can go" ;; node) [ -z "$NODE_HAVE" ] && hn_can="$hn_can node" ;; esac
		done
		hn_can=${hn_can# }
		if [ -n "$hn_mgr" ] && [ -n "$hn_can" ]; then
			if [ "$OPT_SYSTEM_TOOLS" = 1 ]; then
				hn_sys_tools=$hn_can
			elif [ "$OPT_YES" != 1 ] && can_ask; then
				heading "Go and Node.js"
				[ -n "$GO_HAVE" ] && inset go "$TOOLS_DL" && say "Your Go ($GO_HAVE) is older than the apps need; it is left as it is."
				[ -n "$NODE_HAVE" ] && inset node "$TOOLS_DL" && say "Your Node.js ($NODE_HAVE) is older than the apps need; it is left as it is."
				say "  1) Download them for this run only, and delete them at the end (nothing stays behind)"
				say "  2) Install $(printf '%s' "$hn_can" | sed 's/go/Go/; s/node/Node.js/; s/ / and /') with $hn_mgr (they stay on this computer)"
				while :; do
					ask "Which? [1] "
					case ${REPLY:-1} in 1) break ;; 2) hn_sys_tools=$hn_can; break ;; esac
					say "Please type 1 or 2."
				done
			fi
		elif [ "$OPT_SYSTEM_TOOLS" = 1 ]; then
			say "(--system-tools: nothing to install them with, or yours are only too old; they are downloaded instead.)"
		fi
		for hn_t in $hn_sys_tools; do TOOLS_DL=$(delset "$hn_t" "$TOOLS_DL"); done
		if [ -n "$TOOLS_DL" ] && [ -z "$PLAT_ARCH" ]; then
			die "There is no official Go or Node.js build for this processor ($(uname -m)). Install Go $GO_NEED+ and Node.js 22.12+ yourself, then run this again."
		fi
	fi

	# What goes onto the system.
	if [ "$OS" = Darwin ]; then
		for hn_t in $hn_sys_tools; do PLAN_FORMULAE="$PLAN_FORMULAE $hn_t"; done
		PLAN_FORMULAE=${PLAN_FORMULAE# }
	else
		for hn_t in $MISSING; do
			case $hn_t in wails) continue ;; go | node) inset "$hn_t" "$hn_sys_tools" || continue ;; esac
			for hn_p in $(pkgs_for "$hn_t"); do
				inset "$hn_p" "$PLAN_PKGS" && continue
				pkg_installed "$hn_p" && continue
				PLAN_PKGS="$PLAN_PKGS $hn_p"
			done
		done
		PLAN_PKGS=${PLAN_PKGS# }
		if [ -n "$PLAN_PKGS" ] && [ -z "$PM" ]; then
			heading "Missing"
			for hn_t in $MISSING; do inset "$hn_t" "wails go node" || say "  - $(need_text "$hn_t")"; done
			die "No package manager this script knows (pacman, apt, dnf, zypper) was found. Install the above with yours, then run this again."
		fi
	fi

	# Show it.
	if [ -z "$MISSING" ]; then
		say "Everything the build needs is here."
		return 0
	fi
	heading "What the build still needs"
	for hn_t in $MISSING; do
		case $hn_t in
		go) if inset go "$TOOLS_DL"; then say "  - Go $GO_VERSION: downloaded from go.dev into the temporary folder, checked, deleted at the end"
			else say "  - Go: installed with $hn_mgr"; fi ;;
		node) if inset node "$TOOLS_DL"; then say "  - Node.js $NODE_VERSION: downloaded from nodejs.org into the temporary folder, checked, deleted at the end"
			else say "  - Node.js: installed with $hn_mgr"; fi ;;
		wails) say "  - the Wails command line $WAILS_VERSION: built in the temporary folder, deleted at the end" ;;
		*) say "  - $(need_text "$hn_t")" ;;
		esac
	done
	[ "$PLAN_HOMEBREW" = 1 ] && say "  - $(need_text brew)"
	hn_plan=""
	[ "$PLAN_HOMEBREW" = 1 ] && hn_plan="${hn_plan}  Homebrew's own installer: /bin/bash -c \"\$(curl -fsSL $HOMEBREW_INSTALLER)\"
"
	[ -n "$PLAN_FORMULAE" ] && hn_plan="${hn_plan}  HOMEBREW_NO_INSTALL_UPGRADE=1 HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK=1 brew install $PLAN_FORMULAE
"
	[ -n "$PLAN_PKGS" ] && hn_plan="${hn_plan}  $(pm_install_cmd) $PLAN_PKGS
"
	if [ "$PM" = dnf ] && inset mpv-libs-devel "$PLAN_PKGS"; then
		hn_plan="${hn_plan}  (mpv-libs-devel comes from RPM Fusion, which must be enabled: https://rpmfusion.org)
"
	fi
	if [ -z "$hn_plan" ]; then
		[ "$OPT_DRY" = 1 ] && say "(Dry run: nothing is downloaded.)"
		return 0
	fi
	say ""
	say "To install on this computer, this will run:"
	printf '%s' "$hn_plan"
	if [ "$OPT_DRY" = 1 ]; then
		say "(Dry run: nothing is installed.)"
		return 0
	fi
	need_tty # the installers ask for your password
	yesno "Install them now?" y || die "Nothing was installed. Install those yourself and run this again, or choose fewer apps."
	if [ "$OS" = Darwin ]; then do_mac; else do_linux; fi

	# Check again. Go or Node.js that still aren't there are downloaded; no libmpv leaves GoobMusic out.
	needs_of "$TODO"
	check_needs
	for hn_t in go node; do inset "$hn_t" "$MISSING" && ! inset "$hn_t" "$TOOLS_DL" && TOOLS_DL="$TOOLS_DL $hn_t"; done
	TOOLS_DL=${TOOLS_DL# }
	if inset mpv "$MISSING"; then
		drop_music "mpv's library couldn't be installed."
		say "GoobMusic is left out: mpv's library couldn't be installed. The other apps go on."
	fi
	hn_left=$(delset mpv "$(delset wails "$(delset go "$(delset node "$MISSING")")")")
	[ -z "$hn_left" ] || die "Still missing after installing: $(for t in $hn_left; do printf '%s; ' "$(need_text "$t")"; done)stopping here."
	return 0
}
do_mac() {
	if [ "$PLAN_HOMEBREW" = 1 ]; then
		say "Starting Homebrew's installer; follow it, including the \"Next steps\" it shows at the end."
		if /bin/bash -c "$(curl -fsSL "$HOMEBREW_INSTALLER")" </dev/tty && brew_works; then
			DEPS_DONE_HOMEBREW=1
		else
			say "Homebrew couldn't be installed, so GoobMusic is left out; the other apps go on."
			return 0
		fi
	fi
	dm_list=""
	for dm_f in $PLAN_FORMULAE; do
		if brew list --formula --versions "$dm_f" >/dev/null 2>&1; then
			say "Homebrew already has $dm_f; not touching it."
		else
			dm_list="$dm_list $dm_f"
		fi
	done
	dm_list=${dm_list# }
	[ -n "$dm_list" ] || return 0
	say "Running: brew install $dm_list"
	# shellcheck disable=SC2086 # one word per formula
	if HOMEBREW_NO_INSTALL_UPGRADE=1 HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK=1 brew install $dm_list </dev/tty; then
		DEPS_DONE_BREW=$dm_list
	else
		say "brew install didn't finish (see above); carrying on with what is there."
		for dm_f in $dm_list; do brew list --formula --versions "$dm_f" >/dev/null 2>&1 && DEPS_DONE_BREW="$DEPS_DONE_BREW $dm_f"; done
		DEPS_DONE_BREW=${DEPS_DONE_BREW# }
	fi
}
do_linux() {
	[ -n "$PLAN_PKGS" ] || return 0
	say "Running: $(pm_install_cmd) $PLAN_PKGS"
	# shellcheck disable=SC2046,SC2086 # the command and the packages are separate words
	if ! $(pm_install_cmd) $PLAN_PKGS </dev/tty; then
		[ "$PM" = apt-get ] && say "If packages weren't found, run sudo apt-get update and then this again."
		die "Installing the packages failed (see above)."
	fi
	DEPS_DONE_PKGS=$PLAN_PKGS
}

# Downloads Go or Node.js ($1) into the work folder, checks it against the published SHA-256, unpacks it there and
# puts it first on the PATH. Its log is logs/toolchains.log.
fetch_toolchain() {
	ft_t=$1
	ft_log="$WORK/logs/toolchains.log"
	if [ "$ft_t" = go ]; then ft_name="Go $GO_VERSION" ft_url=$(go_url) ft_file=$(go_file)
	else ft_name="Node.js $NODE_VERSION" ft_url=$(node_url) ft_file=$(node_file); fi
	say "$ft_name: downloading the official build..."
	mkdir -p "$WORK/tools"
	ft_sha=$(published_sha "$ft_t")
	printf '%s\n  url: %s\n  published sha256: %s\n' "$ft_name" "$ft_url" "${ft_sha:-(not found)}" >>"$ft_log"
	if [ -z "$ft_sha" ]; then say "${RED}$ft_name: its published checksum couldn't be fetched${RESET}; not used."; return 1; fi
	if ! fetch "$ft_url" "$WORK/tools/$ft_file" 2>>"$ft_log"; then say "${RED}$ft_name: the download failed${RESET}."; return 1; fi
	ft_got=$(sha256_of "$WORK/tools/$ft_file")
	printf '  downloaded sha256: %s\n' "$ft_got" >>"$ft_log"
	if [ "$ft_got" != "$ft_sha" ]; then
		say "${RED}$ft_name: the download doesn't match its published checksum${RESET}; not used."
		rm -f "$WORK/tools/$ft_file"
		return 1
	fi
	case $ft_file in *.tar.xz) ft_x=-xJf ;; *) ft_x=-xzf ;; esac
	if [ "$ft_t" = go ]; then
		tar -C "$WORK/tools" "$ft_x" "$WORK/tools/$ft_file" 2>>"$ft_log" || { say "${RED}$ft_name: couldn't be unpacked${RESET}."; return 1; }
		PATH="$WORK/tools/go/bin:$PATH"
		unset GOROOT # a GOROOT of yours would point this Go at your own
	else
		mkdir -p "$WORK/tools/node"
		tar -C "$WORK/tools/node" --strip-components 1 "$ft_x" "$WORK/tools/$ft_file" 2>>"$ft_log" || { say "${RED}$ft_name: couldn't be unpacked${RESET}."; return 1; }
		PATH="$WORK/tools/node/bin:$PATH"
	fi
	export PATH
	rm -f "$WORK/tools/$ft_file"
	say "$ft_name: checksum verified, ready (only for this run)."
	printf '  checksum verified; unpacked in %s\n' "$WORK/tools" >>"$ft_log"
}

# ---- the work folder, and cleaning up -----------------------------------------------------------------------------
WORK="" KEEP_LOGS=0 INTERRUPTED=0 WAILS_DIR="" MISSING="" SKIPPED=""
make_work() {
	if [ "$OS" = Darwin ]; then mw_parent=${TMPDIR:-/tmp}; else mw_parent=${XDG_CACHE_HOME:-$HOME/.cache}; fi
	mkdir -p "$mw_parent"
	WORK=$(mktemp -d "${mw_parent%/}/goob-setup.XXXXXX")
	mkdir -p "$WORK/src" "$WORK/go/bin" "$WORK/cache" "$WORK/tmp" "$WORK/logs"
	# Every cache the builds write goes in here, so the user's own Go, npm and compiler caches stay untouched.
	GOPATH="$WORK/go" GOMODCACHE="$WORK/go/pkg/mod" GOCACHE="$WORK/cache/go-build" GOFLAGS=-modcacherw GOBIN=""
	npm_config_cache="$WORK/cache/npm" npm_config_update_notifier=false npm_config_fund=false npm_config_audit=false
	CLANG_MODULE_CACHE_PATH="$WORK/cache/clang-modules" XDG_CACHE_HOME="$WORK/cache/xdg" TMPDIR="$WORK/tmp"
	GOTOOLCHAIN=local # build with the Go found here, never one Go would fetch by itself
	export GOTOOLCHAIN GOPATH GOMODCACHE GOCACHE GOFLAGS GOBIN npm_config_cache npm_config_update_notifier npm_config_fund \
		npm_config_audit CLANG_MODULE_CACHE_PATH XDG_CACHE_HOME TMPDIR
	PATH="$WORK/go/bin:$PATH"
	[ -n "$WAILS_DIR" ] && PATH="$WAILS_DIR:$PATH"
	export PATH
}
cleanup() {
	[ -n "$WORK" ] && [ -d "$WORK" ] || return 0
	chmod -R u+w "$WORK" 2>/dev/null || true # Go's module cache is read-only
	if [ "$KEEP_LOGS" = 1 ] && [ "$INTERRUPTED" = 0 ]; then
		for cu_e in "$WORK"/* "$WORK"/.[!.]*; do
			[ -e "$cu_e" ] || continue
			[ "$cu_e" = "$WORK/logs" ] || rm -rf "$cu_e"
		done
		say ""
		say "The build logs are kept in $(pretty "$WORK/logs") (delete that folder when you are done)."
		say "Everything else this script made is deleted."
	else
		rm -rf "$WORK"
		[ "$INTERRUPTED" = 1 ] && say "Deleted the temporary folder."
	fi
	WORK=""
}
on_exit() {
	oe_status=$?
	trap - EXIT
	cleanup
	exit "$oe_status"
}
on_signal() {
	trap '' INT TERM HUP
	INTERRUPTED=1
	say ""
	say "Stopped. Cleaning up..."
	exit 130
}

# ---- building -----------------------------------------------------------------------------------------------------
REMOTE_kit="" # remote HEADs, filled by fetch_remotes
# The repositories to ask about for the components in $1 (the plugin is GoobLink's).
remote_keys() {
	rk_out="kit"
	for rk_k in $1; do
		[ "$rk_k" = plugin ] && rk_k=link
		inset "$rk_k" "$rk_out" || rk_out="$rk_out $rk_k"
	done
	printf '%s' "$rk_out"
}
fetch_remotes() {
	for fr_r in $(remote_keys "$1"); do
		fr_h=$(git ls-remote "$GOOB_BASE/$(repo_of "$fr_r").git" HEAD 2>/dev/null | awk 'NR == 1 { print $1 }') || fr_h=""
		setv "REMOTE_$fr_r" "$fr_h"
	done
}
# Why app $1 should be built again (empty: it is up to date). Needs REMOTE_* and the state.
change_reason() {
	cr_c=$(getv "STC_$1")
	[ -n "$cr_c" ] || { printf 'not installed'; return; }
	cr_r=$(getv "REMOTE_$1")
	[ "$1" = plugin ] && cr_r=$(getv REMOTE_link)
	[ -n "$cr_r" ] || { printf ''; return; } # unreachable: nothing to compare with
	is_present "$1" "$(getv "STL_$1")" || { printf 'missing from %s' "$(pretty "$(app_path "$1" "$(getv "STL_$1")")")"; return; }
	[ "$cr_c" = "$cr_r" ] || { printf 'new version (%s → %s)' "$(short "$cr_c")" "$(short "$cr_r")"; return; }
	if uses_kit "$1" && [ -n "$REMOTE_kit" ] && [ "$(getv "STK_$1")" != "$REMOTE_kit" ]; then
		printf 'GoobKit changed (%s → %s)' "$(short "$(getv "STK_$1")")" "$(short "$REMOTE_kit")"
		return
	fi
	printf ''
}

# Runs app $1's own install script (in its clone, in a subshell): $2 = where.
run_install() {
	ri_k=$1 ri_loc=$2
	set --
	case $ri_loc in default) ;; system) set -- --system ;; *) set -- --prefix "$ri_loc" ;; esac
	unset GOOBMUSIC_SIGN_ID GOOBMESSAGES_SIGN_ID GOOBLINK_SIGN_ID GOOBBAR_SIGN_ID
	if [ "$ri_k" != bar ]; then
		printf 'setup.sh: go is %s (%s)\n' "$(command -v go)" "$(go version 2>/dev/null)"
		[ "$ri_k" = plugin ] || printf 'setup.sh: node is %s (%s), wails3 is %s\n' "$(command -v node)" "$(node --version 2>/dev/null)" "$(command -v wails3 || echo 'not found yet')"
	fi
	case $ri_k in
	bar)
		if [ "$SIGN" = adhoc ]; then exec ./scripts/install.sh --adhoc "$@"; fi
		exec ./scripts/install.sh --sign-id "$SIGN" "$@"
		;;
	plugin)
		GOOBLINK_SIGN_ID=$SIGN
		export GOOBLINK_SIGN_ID
		exec ./scripts/bar-plugin-macos.sh --install
		;;
	*)
		case $SIGN in adhoc | none) ;; *) export "$(sign_var_of "$ri_k")=$SIGN" ;; esac
		exec ./scripts/install.sh --yes "$@"
		;;
	esac
}
install_cmd_text() { # for --dry-run
	ic_loc=$2
	case $ic_loc in default) ic_where="" ;; system) ic_where=" --system" ;; *) ic_where=" --prefix $(q "$ic_loc")" ;; esac
	case $1 in
	bar) if [ "$SIGN" = adhoc ]; then printf 'scripts/install.sh --adhoc%s' "$ic_where"; else printf 'scripts/install.sh --sign-id <identity>%s' "$ic_where"; fi ;;
	plugin) printf 'GOOBLINK_SIGN_ID=<identity> scripts/bar-plugin-macos.sh --install' ;;
	*) case $SIGN in adhoc | none) ic_env="" ;; *) ic_env="$(sign_var_of "$1")=<identity> " ;; esac
		printf '%sscripts/install.sh --yes%s' "$ic_env" "$ic_where" ;;
	esac
}

# Status of each component in this run: RES_<key> = installed|failed|running|uptodate|skipped, MSG_<key> = details.
FAILED=0
result() {
	setv "RES_$1" "$2"
	setv "MSG_$1" "$3"
}
elapsed() {
	el_s=$(($(date +%s) - $1))
	if [ "$el_s" -ge 60 ]; then printf '%dm %02ds' $((el_s / 60)) $((el_s % 60)); else printf '%ds' "$el_s"; fi
}
# Runs "$@" with its output in log $1 (after it); on failure shows the last lines.
logged() {
	lg_log=$1
	shift
	if "$@" >"$lg_log" 2>&1 </dev/null; then return 0; fi
	return 1
}
show_tail() {
	say "    Last lines of the log ($(pretty "$1")):"
	tail -n 15 "$1" | sed 's/^/    | /'
}

build_one() {
	bo_k=$1
	bo_name=$(name_of "$bo_k")
	bo_loc=$(getv "LOC_$bo_k")
	bo_log="$WORK/logs/$bo_k.log"
	bo_dir="$WORK/src/$(dir_of "$bo_k")"
	if is_running "$(exe_path "$bo_k" "$bo_loc")"; then
		if [ "$bo_k" = plugin ]; then result plugin running "GoobBar is running it: quit GoobBar and run this again."
		else result "$bo_k" running "it is running: quit $bo_name and run this again."; fi
		say "$bo_name: not installed, $(getv "MSG_$bo_k")"
		FAILED=1
		return 0
	fi
	if [ ! -d "$bo_dir" ]; then
		result "$bo_k" failed "its source couldn't be downloaded."
		say "${RED}$bo_name: failed${RESET}, $(getv "MSG_$bo_k")"
		FAILED=1
		return 0
	fi
	say "$bo_name: building and installing (a few minutes)..."
	bo_start=$(date +%s)
	if (cd "$bo_dir" && run_install "$bo_k" "$bo_loc") >"$bo_log" 2>&1 </dev/null; then
		bo_path=$(app_path "$bo_k" "$bo_loc")
		result "$bo_k" installed "$bo_path"
		setv "STC_$bo_k" "$(git -C "$bo_dir" rev-parse HEAD)"
		setv "STK_$bo_k" "$KIT_COMMIT"
		setv "STS_$bo_k" "$SIGN"
		if [ "$bo_k" = plugin ]; then setv "STL_$bo_k" "$bo_path"; else setv "STL_$bo_k" "$bo_loc"; fi
		LAST_SIGN=$SIGN
		write_state
		say "${GREEN}$bo_name: installed${RESET} in $(pretty "$(dirname "$bo_path")") ($(elapsed "$bo_start"))"
	elif grep -q -e 'is running from' -e 'was started while it built' -e 'Quit it first' "$bo_log" 2>/dev/null; then
		result "$bo_k" running "it is running: quit $bo_name and run this again."
		say "$bo_name: not installed, $(getv "MSG_$bo_k")"
		FAILED=1
	else
		result "$bo_k" failed "see the log: $(pretty "$bo_log")"
		say "${RED}$bo_name: failed${RESET} after $(elapsed "$bo_start")."
		show_tail "$bo_log"
		KEEP_LOGS=1
		FAILED=1
	fi
}

# ---- the end of a run ---------------------------------------------------------------------------------------------
open_text() {
	case $1 in
	music) ot_where="Settings > General > Open at login" ;;
	messages) ot_where="Settings > General > Open at login" ;;
	link) ot_where="Settings > General > Start at login" ;;
	bar) ot_where="the \"g\" in the menu bar > Settings > General > Open at Login" ;;
	esac
	if [ "$1" = plugin ]; then
		say "  GoobLink's Touch Bar plugin: GoobBar picks it up the next time it starts."
	elif [ "$OS" = Darwin ]; then
		say "  $(name_of "$1"): open it from Finder, or: open $(q "$(app_path "$1" "$(getv "LOC_$1")")")"
		say "      To start it with your Mac: $ot_where."
	else
		say "  $(name_of "$1"): from your applications menu, or run $(q "$(app_path "$1" "$(getv "LOC_$1")")")"
		say "      To start it when you log in: $ot_where."
	fi
}
limits_text() {
	heading "Good to know"
	if [ "$OS" = Darwin ]; then
		say "- These builds aren't notarised by Apple. They run on this Mac, where they were built; don't copy them to another Mac."
	else
		say "- The apps' Linux install path has not been run by their author yet (GoobLink on Linux has never been run with its window)."
	fi
	say "- Windows: no script; each app's README (\"Install\") describes the manual, untested steps."
	if inset link "$1"; then
		say "- GoobLink's phone app isn't installed by this script: see $PHONE_APP_DOCS"
	fi
	say "- Nothing was opened for you. Run this again any time to update; --uninstall removes the apps."
}
deps_text() {
	[ -n "$DEPS_DONE_BREW$DEPS_DONE_PKGS" ] || [ "$DEPS_DONE_CLT$DEPS_DONE_HOMEBREW" != 00 ] || return 0
	heading "Installed for the build (still there; remove them yourself if you don't need them):"
	if [ "$DEPS_DONE_CLT" = 1 ]; then
		say "  the Xcode command line tools.     To remove: sudo rm -rf /Library/Developer/CommandLineTools"
	fi
	if [ -n "$DEPS_DONE_BREW" ]; then
		say "  Homebrew packages: $DEPS_DONE_BREW.   To remove: brew uninstall $DEPS_DONE_BREW && brew autoremove"
	fi
	if [ "$DEPS_DONE_HOMEBREW" = 1 ]; then
		say "  Homebrew itself.                  To remove: /bin/bash -c \"\$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/uninstall.sh)\""
	fi
	if [ -n "$DEPS_DONE_PKGS" ]; then
		say "  packages: $DEPS_DONE_PKGS"
		say "  To remove: $(pm_remove_cmd) $DEPS_DONE_PKGS"
	fi
}
summary() {
	heading "Summary"
	sm_ok=""
	for sm_k in $1; do
		sm_name=$(name_of "$sm_k")
		case $(getv "RES_$sm_k") in
		installed) say "  $sm_name: installed ($(pretty "$(getv "MSG_$sm_k")"))"; sm_ok="$sm_ok $sm_k" ;;
		uptodate) say "  $sm_name: already up to date" ;;
		running) say "  $sm_name: not installed, $(getv "MSG_$sm_k")" ;;
		failed) say "  ${RED}$sm_name: failed${RESET}, $(getv "MSG_$sm_k")" ;;
		skipped) say "  $sm_name: left out, $(getv "MSG_$sm_k")" ;;
		esac
	done
	if [ -n "$sm_ok" ]; then
		heading "Opening the apps"
		for sm_k in $sm_ok; do open_text "$sm_k"; done
	fi
	[ "$OPT_DRY" = 1 ] || deps_text
	limits_text "$1"
	if [ "$OPT_DRY" != 1 ] && [ -f "$STATE_FILE" ]; then say "- What was installed is remembered in $(pretty "$STATE_FILE")."; fi
}

# ---- uninstall ----------------------------------------------------------------------------------------------------
do_uninstall() {
	ui_installed=$(installed_keys)
	if [ -n "$OPT_APPS" ]; then
		ui_sel=$OPT_APPS
	elif [ -z "$ui_installed" ]; then
		say "This script hasn't installed any Goob app here (no $(pretty "$STATE_FILE"))."
		say "To remove one installed some other way, name it: --uninstall --apps music (with the --prefix or --system it was installed with)."
		exit 0
	elif [ "$OPT_YES" = 1 ]; then
		ui_sel=$ui_installed
	else
		heading "Which apps should be removed?"
		say "Only the apps go; their settings and data stay (each app says where they are)."
		checklist "$ui_installed" "$ui_installed"
		ui_sel=$(ordered "$PICKED")
		[ -n "$ui_sel" ] || { say "Nothing chosen; nothing removed."; exit 0; }
		yesno "Remove $(names "$ui_sel")?" n || { say "Nothing removed."; exit 0; }
	fi
	# The plugin first: it belongs to GoobBar's folder and talks to GoobLink.
	ui_sel=$(ordered "$ui_sel")
	case " $ui_sel " in *" plugin "*) ui_sel="plugin $(delset plugin "$ui_sel")" ;; esac
	ui_repos=""
	for ui_k in $ui_sel; do [ "$ui_k" = plugin ] || ui_repos="$ui_repos $ui_k"; done
	if [ "$OPT_DRY" = 1 ]; then
		heading "Dry run: what --uninstall would do"
		for ui_k in $ui_sel; do
			ui_loc=$(loc_for "$ui_k")
			if [ "$ui_k" = plugin ]; then say "  remove $(pretty "$(plugin_path)")"; continue; fi
			say "  clone $GOOB_BASE/$(repo_of "$ui_k").git into a temporary folder, then run its"
			say "    $(install_cmd_text_uninstall "$ui_k" "$ui_loc")   (removes $(pretty "$(app_path "$ui_k" "$ui_loc")"))"
		done
		say "  update $(pretty "$STATE_FILE"), and delete the temporary folder"
		exit 0
	fi
	[ -z "$ui_repos" ] || git_ok || die "git is needed to remove the apps (macOS: xcode-select --install)."
	make_work
	ui_fail=0
	for ui_k in $ui_sel; do
		ui_name=$(name_of "$ui_k")
		ui_loc=$(loc_for "$ui_k")
		heading "$ui_name"
		if [ "$ui_k" = plugin ]; then
			ui_p=$(getv STL_plugin)
			[ -n "$ui_p" ] || ui_p=$(plugin_path)
			if is_running "$ui_p/"; then
				say "Not removed: GoobBar is running it. Quit GoobBar and run this again."
				ui_fail=1
				continue
			fi
			if [ -d "$ui_p" ]; then rm -rf "$ui_p"; say "removed $(pretty "$ui_p")"; else say "It was already gone."; fi
			setv STC_plugin ""
			write_state
			continue
		fi
		ui_dir="$WORK/src/$(dir_of "$ui_k")"
		if ! git clone --quiet --depth 1 "$GOOB_BASE/$(repo_of "$ui_k").git" "$ui_dir" >"$WORK/logs/clone-$ui_k.log" 2>&1; then
			say "Couldn't download $ui_name's scripts:"
			sed 's/^/    /' "$WORK/logs/clone-$ui_k.log"
			ui_fail=1
			continue
		fi
		set --
		case $ui_loc in default) ;; system) set -- --system ;; *) set -- --prefix "$ui_loc" ;; esac
		if (cd "$ui_dir" && ./scripts/install.sh --uninstall "$@") </dev/null; then
			setv "STC_$ui_k" ""
			write_state
		else
			say "$ui_name was not removed (see above; if it is running, quit it and run this again)."
			ui_fail=1
		fi
	done
	say ""
	say "Programs installed for building them (Go, Node.js, ...) were left alone."
	[ "$ui_fail" = 0 ] || exit 1
}
install_cmd_text_uninstall() {
	case $2 in default) iu_w="" ;; system) iu_w=" --system" ;; *) iu_w=" --prefix $(q "$2")" ;; esac
	printf 'scripts/install.sh --uninstall%s' "$iu_w"
}

# ---- choosing -----------------------------------------------------------------------------------------------------
# checklist OFFERED PRESELECTED: toggle by number, Enter to continue. The result is in PICKED.
checklist() {
	PICKED=$2
	while :; do
		say ""
		cl_i=0
		for cl_k in $1; do
			cl_i=$((cl_i + 1))
			if inset "$cl_k" "$PICKED"; then cl_m=x; else cl_m=" "; fi
			say "  $cl_i [$cl_m] $(name_of "$cl_k")"
			say "        $(desc_of "$cl_k")"
		done
		ask "Type a number to switch it on or off, or press Enter to continue: "
		[ -n "$REPLY" ] && [ -n "$(printf '%s' "$REPLY" | tr -d ' ')" ] || break
		case $REPLY in q | Q) die "Stopped; nothing was done." ;; esac
		for cl_n in $REPLY; do
			cl_hit=""
			case $cl_n in *[!0-9]*) ;; *)
				cl_i=0
				for cl_k in $1; do cl_i=$((cl_i + 1)); [ "$cl_i" = "$cl_n" ] && cl_hit=$cl_k; done ;;
			esac
			if [ -z "$cl_hit" ]; then say "\"$cl_n\" isn't one of the numbers."; continue; fi
			if inset "$cl_hit" "$PICKED"; then PICKED=$(delset "$cl_hit" "$PICKED"); else PICKED="$PICKED $cl_hit"; fi
		done
	done
	PICKED=$(ordered "$PICKED")
}

# ---- main ---------------------------------------------------------------------------------------------------------
main() {
	parse_args "$@"
	OS=$(uname -s)
	case $OS in
	Darwin | Linux) ;;
	*) die "This script is for macOS and Linux. On Windows, see each app's README, \"Install\"." ;;
	esac
	[ "$(id -u)" != 0 ] || die "Don't run this as root or with sudo: it installs the apps for you, and asks for your password itself when it needs it."
	if [ "$OS" != Darwin ]; then
		[ "$OPT_SYSTEM" = 0 ] || die "--system is for macOS; on Linux use --prefix."
		if [ -n "$OPT_SIGN" ] || [ "$OPT_ADHOC" = 1 ]; then die "--sign-id and --adhoc are for macOS; Linux apps aren't signed."; fi
	fi
	trap on_exit EXIT
	trap on_signal INT TERM HUP
	# Homebrew's tools, when Homebrew is in its usual folder but not on the PATH of this shell.
	if [ "$OS" = Darwin ]; then find_brew || true; fi
	detect_platform
	ensure_clt
	load_state
	[ "$OPT_DRY" = 1 ] && say "Dry run: questions are asked, but nothing is installed, downloaded, built, written or deleted."

	if [ "$OPT_UNINSTALL" = 1 ]; then
		do_uninstall
		exit 0
	fi

	work_out_offered
	[ -n "$OFFERED" ] || die "$HIDDEN_WHY Nothing can be installed here."
	SEL="" REUSE_SIGN=0 INSTALLED=$(installed_keys)

	# A later run: show what is installed and whether it changed.
	if [ -z "$OPT_APPS" ] && [ -n "$INSTALLED" ]; then
		git_ok || die "git is needed to check for updates (macOS: xcode-select --install)."
		heading "Installed by this script"
		fetch_remotes "$INSTALLED"
		CHANGED=""
		for mk in $INSTALLED; do
			mreason=$(change_reason "$mk")
			if [ -n "$mreason" ]; then CHANGED="$CHANGED $mk"; mstate=$mreason
			elif [ -z "$(getv "REMOTE_$mk")$( [ "$mk" = plugin ] && getv REMOTE_link)" ]; then mstate="couldn't check (repository not reachable)"
			else mstate="up to date"; fi
			printf '  %-28s %s, %s\n' "$(name_of "$mk")" "$(where_text "$(getv "STL_$mk")")" "$mstate"
		done
		CHANGED=${CHANGED# }
		if [ -n "$CHANGED" ]; then m1="Update what changed: $(names "$CHANGED")"; else m1="Nothing to update: stop here"; fi
		if [ "$OPT_YES" = 1 ] || ! can_ask; then
			REPLY=1
			[ "$OPT_YES" = 1 ] || [ -z "$CHANGED" ] || need_tty
		else
			say ""
			say "  1) $m1"
			say "  2) Choose apps again (add apps, or build again)"
			say "  3) Remove apps"
			say "  4) Quit"
			while :; do
				ask "What now? [1] "
				case ${REPLY:-1} in 1 | 2 | 3 | 4) REPLY=${REPLY:-1}; break ;; esac
				say "Please type 1, 2, 3 or 4."
			done
		fi
		case $REPLY in
		1)
			if [ -z "$CHANGED" ]; then say ""; say "Everything is up to date."; exit 0; fi
			SEL=$CHANGED REUSE_SIGN=1 ;;
		2) ;;
		3) do_uninstall; exit 0 ;;
		4) exit 0 ;;
		esac
	fi

	# Which components.
	if [ -n "$OPT_APPS" ]; then
		SEL=$OPT_APPS
		for mk in $SEL; do
			if ! inset "$mk" "$OFFERED"; then
				die "$(name_of "$mk") can't be installed here. $HIDDEN_WHY"
			fi
		done
	elif [ -z "$SEL" ]; then
		if [ -n "$INSTALLED" ]; then mdefault=$INSTALLED; else mdefault=$OFFERED; fi
		if [ "$OPT_YES" = 1 ]; then
			SEL=$mdefault
		else
			need_tty
			heading "Which Goob apps do you want?"
			[ -n "$HIDDEN_WHY" ] && say "($HIDDEN_WHY)"
			[ -n "$INSTALLED" ] && say "(Switching off an installed app doesn't remove it: use \"Remove apps\" or --uninstall for that.)"
			checklist "$OFFERED" "$mdefault"
			SEL=$PICKED
			[ -n "$SEL" ] || { say "Nothing chosen; nothing done."; exit 0; }
		fi
	fi
	SEL=$(ordered "$SEL")

	# How to sign them (macOS), and whether the plugin can come along.
	choose_signing "$SEL" "$REUSE_SIGN"
	SKIPPED=""
	if inset plugin "$SEL"; then
		mwhy=""
		if [ "$SIGN" = adhoc ] || [ "$SIGN" = none ]; then mwhy="it needs a signing identity."
		else
			for mk in bar link; do
				if ! inset "$mk" "$SEL" && { [ -z "$(getv "STC_$mk")" ] || [ "$(getv "STS_$mk")" != "$SIGN" ]; }; then
					mwhy="it needs GoobBar and GoobLink, signed with the same identity."
				fi
			done
		fi
		if [ -n "$mwhy" ]; then
			SEL=$(delset plugin "$SEL")
			result plugin skipped "$mwhy"
			SKIPPED=plugin
			say "GoobLink's Touch Bar plugin is left out: $mwhy"
		fi
	fi
	[ -n "$SEL" ] || die "Nothing left to install."

	# What actually needs building: everything chosen, minus what is installed, current and unchanged.
	TODO=""
	for mk in $SEL; do setv "LOC_$mk" "$(loc_for "$mk")"; done
	if [ "$OPT_REBUILD" = 0 ] && [ -n "$INSTALLED" ]; then
		mcheck=""
		for mk in $SEL; do [ -n "$(getv "STC_$mk")" ] && mcheck="$mcheck $mk"; done
		if [ -n "$mcheck" ]; then
			git_ok || die "git is needed (macOS: xcode-select --install)."
			[ -n "$REMOTE_kit" ] || fetch_remotes "$mcheck"
		fi
	fi
	for mk in $SEL; do
		if [ "$OPT_REBUILD" = 0 ] && [ -n "$(getv "STC_$mk")" ] && [ -z "$(change_reason "$mk")" ] &&
			[ "$(getv "STS_$mk")" = "$SIGN" ] && { [ "$mk" = plugin ] || [ "$(getv "STL_$mk")" = "$(getv "LOC_$mk")" ]; }; then
			result "$mk" uptodate ""
		else
			TODO="$TODO $mk"
		fi
	done
	TODO=$(ordered "$TODO")
	if [ -z "$TODO" ]; then
		say ""
		say "Everything you chose is up to date: $(names "$SEL"). (--rebuild builds it again anyway.)"
		exit 0
	fi

	heading "Getting ready"
	handle_needs
	if [ -z "$TODO" ]; then
		summary "$(ordered "$SEL $SKIPPED")"
		exit 1
	fi

	if [ "$OPT_DRY" = 1 ]; then
		dry_run_plan
		summary "$(ordered "$SEL $SKIPPED")"
		exit 0
	fi

	# Build.
	make_work
	heading "Building"
	say "Working in $(pretty "$WORK") (deleted at the end)."
	KIT_COMMIT=""
	mrepos="kit"
	for mk in $TODO; do inset "$(repo_of "$mk")" "$mrepos" || mrepos="$mrepos $mk"; done
	for mr in $mrepos; do
		mdir="$WORK/src/$(dir_of "$mr")"
		[ -d "$mdir" ] && continue
		if ! git clone --quiet --depth 1 "$GOOB_BASE/$(repo_of "$mr").git" "$mdir" >"$WORK/logs/clone-$mr.log" 2>&1; then
			rm -rf "$mdir"
			say "${RED}Couldn't download $(repo_of "$mr")${RESET}:"
			sed 's/^/    /' "$WORK/logs/clone-$mr.log"
			KEEP_LOGS=1
			[ "$mr" = kit ] && die "GoobKit is needed by every app; stopping."
		fi
	done
	KIT_COMMIT=$(git -C "$WORK/src/GoobKit" rev-parse HEAD)

	mwails_apps=""
	for mk in $TODO; do case $mk in music | link | messages) mwails_apps="$mwails_apps $mk" ;; esac; done
	# Go and Node.js for this run only, when yours are missing or too old.
	for mt in $TOOLS_DL; do
		fetch_toolchain "$mt" && continue
		KEEP_LOGS=1 FAILED=1
		if [ "$mt" = go ]; then mlost=$TODO; else mlost=$mwails_apps; fi
		for mk in $mlost; do
			[ "$mk" = bar ] && continue
			result "$mk" failed "Go or Node.js couldn't be downloaded (log: $(pretty "$WORK/logs/toolchains.log"))."
			TODO=$(delset "$mk" "$TODO")
			mwails_apps=$(delset "$mk" "$mwails_apps")
		done
	done
	if [ -n "$mwails_apps" ] && inset wails "$MISSING"; then
		say "The Wails command line: building it for this run (a minute or two)..."
		if [ "$OS" = Linux ]; then set -- -tags gtk3; else set --; fi
		mstart=$(date +%s)
		if GOBIN="$WORK/go/bin" logged "$WORK/logs/wails.log" go install "$@" "github.com/wailsapp/wails/v3/cmd/wails3@$WAILS_VERSION"; then
			say "The Wails command line: ready ($(elapsed "$mstart"))."
		else
			say "${RED}The Wails command line couldn't be built${RESET}, so$(names "$mwails_apps" | sed 's/^/ /') can't be either."
			show_tail "$WORK/logs/wails.log"
			KEEP_LOGS=1 FAILED=1
			for mk in $mwails_apps; do result "$mk" failed "the Wails command line couldn't be built (log: $(pretty "$WORK/logs/wails.log"))."; done
			TODO=$(for mk in $TODO; do inset "$mk" "$mwails_apps" || printf '%s ' "$mk"; done)
			mwails_apps=""
		fi
	fi
	if [ -n "$mwails_apps" ]; then
		say "GoobKit: getting its packages..."
		if ! (cd "$WORK/src/GoobKit" && logged "$WORK/logs/goobkit.log" npm ci --no-audit --no-fund); then
			say "${RED}GoobKit's packages couldn't be installed${RESET}."
			show_tail "$WORK/logs/goobkit.log"
			KEEP_LOGS=1 FAILED=1
			for mk in $mwails_apps; do result "$mk" failed "GoobKit's packages couldn't be installed (log: $(pretty "$WORK/logs/goobkit.log"))."; done
			TODO=$(for mk in $TODO; do inset "$mk" "$mwails_apps" || printf '%s ' "$mk"; done)
		fi
	fi
	for mk in $TODO; do
		if [ "$mk" = plugin ]; then
			# The plugin is only worth installing when GoobBar and GoobLink are in place.
			for mdep in bar link; do
				case $(getv "RES_$mdep") in failed | running)
					result plugin skipped "$(name_of "$mdep") wasn't installed in this run."
					continue 2 ;;
				esac
			done
		fi
		build_one "$mk"
	done

	summary "$(ordered "$SEL $SKIPPED")"
	[ "$FAILED" = 0 ] || exit 1
}

dry_run_plan() {
	heading "Dry run: what would be done"
	if [ "$OS" = Darwin ]; then dr_parent=${TMPDIR:-/tmp}; else dr_parent=${XDG_CACHE_HOME:-$HOME/.cache}; fi
	dr_w="${dr_parent%/}/goob-setup.XXXXXX"
	say "Create a temporary folder: $(pretty "$dr_w"), with:"
	say "  src/ the sources, cloned with git clone --depth 1:"
	dr_repos="kit"
	for dr_k in $TODO; do inset "$(repo_of "$dr_k")" "$dr_repos" || dr_repos="$dr_repos $dr_k"; done
	for dr_r in $dr_repos; do say "       $GOOB_BASE/$(repo_of "$dr_r").git -> src/$(dir_of "$dr_r")"; done
	say "  go/, cache/, tmp/ private caches for the build: GOPATH, GOMODCACHE, GOCACHE (with -modcacherw), npm's"
	say "       cache, the compiler's module cache (CLANG_MODULE_CACHE_PATH), XDG_CACHE_HOME and TMPDIR"
	say "  logs/ one build log per app"
	for dr_t in $TOOLS_DL; do
		if [ "$dr_t" = go ]; then dr_url=$(go_url) dr_from="go.dev's JSON listing"; else dr_url=$(node_url) dr_from="nodejs.org's SHASUMS256.txt"; fi
		dr_sha=$(published_sha "$dr_t")
		say "Download into tools/ (for $PLAT_OS-$PLAT_ARCH): $dr_url"
		say "    and check it against the SHA-256 published in $dr_from: ${dr_sha:-(not found just now)}"
	done
	if inset wails "$MISSING"; then
		say "Build the Wails command line into go/bin: go install$([ "$OS" = Linux ] && printf ' -tags gtk3') github.com/wailsapp/wails/v3/cmd/wails3@$WAILS_VERSION"
	elif [ -n "$WAILS_DIR" ]; then
		say "Use the Wails command line in $(pretty "$WAILS_DIR")."
	fi
	for dr_k in $TODO; do case $dr_k in music | link | messages) say "In src/GoobKit: npm ci --no-audit --no-fund"; break ;; esac; done
	for dr_k in $TODO; do
		dr_loc=$(getv "LOC_$dr_k")
		say "In src/$(dir_of "$dr_k"): $(install_cmd_text "$dr_k" "$dr_loc")"
		say "    -> installs $(pretty "$(app_path "$dr_k" "$dr_loc")") (unless it is running: then it is left alone)"
	done
	for dr_k in $SEL; do [ "$(getv "RES_$dr_k")" = uptodate ] && say "Leave $(name_of "$dr_k") alone: up to date."; done
	say "Write $(pretty "$STATE_FILE") (what was installed where, from which commits; signing: $(sign_text "$SIGN"))"
	say "Delete the temporary folder (keeping only logs/ if a build failed)."
	if [ "$OS" = Darwin ] && [ "$SIGN" != adhoc ] && [ "$SIGN" != none ]; then say "Signing with: $(sign_text "$SIGN")"; fi
}

main "$@"
