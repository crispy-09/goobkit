#!/usr/bin/env bash
# Runs GoobKit's checks in one go: the npm tests (components' helpers, tokens, palettes), the Go tests of the two
# contract helpers (go/theme, go/mediasource, with the tags they need) and `go vet` / `go test` of the app template.
#
#   scripts/check.sh           all checks
#   scripts/check.sh --race    the Go tests with the race detector too
#   scripts/check.sh --help
#
# Needs Node 20 or newer with `npm install` already run at the repository root, and Go 1.26 or newer.
# It downloads nothing itself (Go may fetch modules pinned by go.sum into its module cache, as any go build does).
set -eu

usage() {
  sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//'
}

RACE=""
for arg in "$@"; do
  case "$arg" in
    --race) RACE="-race" ;;
    -h|--help) usage; exit 0 ;;
    *) echo "check.sh: unknown option: $arg (see --help)" >&2; exit 2 ;;
  esac
done

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

fail=0
step() { printf '\n== %s\n' "$1"; }
need() { command -v "$1" >/dev/null 2>&1 || { echo "check.sh: $1 is not installed ($2)" >&2; exit 1; }; }

need node "Node 20 or newer"
need npm "it comes with Node"
need go "Go 1.26 or newer"

node_major=$(node -p 'process.versions.node.split(".")[0]')
if [ "$node_major" -lt 20 ]; then
  echo "check.sh: Node $node_major found; GoobKit needs Node 20 or newer" >&2; exit 1
fi
if [ ! -d node_modules ]; then
  echo "check.sh: run 'npm install' at the repository root first (it installs ui, gallery and template/frontend)" >&2
  exit 1
fi

run() {
  # run <label> <dir> <command...>: keeps going after a failure, so one run shows every failing check
  label=$1; dir=$2; shift 2
  step "$label"
  if (cd "$dir" && "$@"); then echo "PASS  $label"; else echo "FAIL  $label"; fail=1; fi
}

run "npm test" . npm test
run "go/theme: go test" go/theme go test $RACE ./...
run "go/theme: go test -tags goobdev" go/theme go test $RACE -tags goobdev ./...
run "go/mediasource: go test -tags goobdev" go/mediasource go test $RACE -tags goobdev ./...

# The template embeds frontend/dist (//go:embed all:frontend/dist). A clone that hasn't built the frontend has no
# such folder, so an empty stand-in is made for vet and the tests, and removed again afterwards.
made_dist=0
if [ ! -d template/frontend/dist ]; then
  mkdir -p template/frontend/dist && : > template/frontend/dist/index.html && made_dist=1
fi
cleanup() { if [ "$made_dist" = 1 ]; then rm -rf "$ROOT/template/frontend/dist"; fi; }
trap cleanup EXIT

run "template: go vet" template go vet ./...
run "template: go test" template go test $RACE ./...

echo
if [ "$fail" = 0 ]; then echo "All checks passed."; else echo "Some checks failed (see FAIL above)."; fi
exit "$fail"
