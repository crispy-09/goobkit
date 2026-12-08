# Media source contract

**Protocol 1.** GoobBar implements the consumer side (its host, in Swift) and a test source, built against an earlier text of this document and run on macOS only (see "What has been tried"). GoobKit's shared helper libraries aren't written yet: the Go one comes with GoobMusic, the first source, and this document is what it implements.

A **media source** is anything that plays music and can say what is playing: GoobMusic, the Spotify source, the "whatever else plays" source (the system's Now Playing). A **consumer** shows it and controls it: GoobBar, GoobLink. Every source speaks the same protocol, so each player is taught to the ecosystem once and every consumer accepts every source.

## In one paragraph

A source listens on a local socket in the user's Goob runtime folder and puts a small descriptor file next to it. A consumer finds sources by reading that folder, connects, checks that the other end belongs to the same user (and, on macOS, is one of the Goob apps it knows, signed by the same developer team as itself, or with the same certificate when the apps are signed with one of the user's own), says hello with the protocol versions it speaks, and subscribes. From then on the source pushes the state whenever it changes and answers commands. Messages are JSON, one per line.

## Finding a source

### The runtime folder

All sources put their socket, descriptor and lock file in one folder, owned by the user and reachable only by them:

| System | Folder |
| --- | --- |
| macOS | `run/` inside the App Group container `<TeamID>.dev.goob`: `/Users/<user>/Library/Group Containers/<TeamID>.dev.goob/run/`. Apps signed with a certificate that has no Team ID: `/Users/<user>/Library/Application Support/Goob/run/` |
| Linux | `$XDG_RUNTIME_DIR/goob/` (usually `/run/user/<uid>/goob/`); if `XDG_RUNTIME_DIR` is unset, `/tmp/goob-<uid>/` |
| Windows | `%LOCALAPPDATA%\Goob\run\` (usually `C:\Users\<user>\AppData\Local\Goob\run\`) |

**Who creates it:** whichever Goob app, source or consumer, needs it first. Each one, on start, makes the folder if it is missing (with the permissions below; a "file exists" error from a race with another app is fine) and then checks it: a folder found with another owner, wider permissions, or as a symbolic link isn't used, and the app says in its settings that the Goob runtime folder isn't usable. Nobody ever deletes the folder.

#### macOS

The folder sits in the App Group container of the Goob apps' developer team, because that is the one place every Goob app can reach, sandboxed or not.

- **The container is created by the system, not by `mkdir`.** Making `~/Library/Group Containers/<TeamID>.dev.goob` with `mkdir` fails with `EPERM`, entitlement or not. An app gets the container's path from `NSFileManager`'s `containerURLForSecurityApplicationGroupIdentifier:` with the group `<TeamID>.dev.goob`; that call creates the container if it doesn't exist yet. The app then makes `run/` inside it with an ordinary `mkdir`, mode `0700`, and checks it (owner is the user, `mode & 0o077 == 0`, not a symbolic link). An app always uses the path that call returns and never builds it by hand.
- **From Swift:** `FileManager.default.containerURL(forSecurityApplicationGroupIdentifier:)`.
- **From Go:** there is no such call outside Foundation, so the helper makes it through cgo (Wails builds on macOS use cgo already). Not tried yet:

  ```go
  /*
  #cgo CFLAGS: -x objective-c
  #cgo LDFLAGS: -framework Foundation
  #import <Foundation/Foundation.h>
  #include <stdlib.h>
  static char *goobGroupContainer(const char *group) {
    @autoreleasepool {
      NSURL *u = [[NSFileManager defaultManager]
        containerURLForSecurityApplicationGroupIdentifier:[NSString stringWithUTF8String:group]];
      return u ? strdup(u.fileSystemRepresentation) : NULL;
    }
  }
  */
  import "C"
  ```

  The Team ID that goes into the group name is read from the app's own signature (check 2, below), also through cgo (`SecCodeCopySelf`, `SecCodeCopySigningInformation`).
- **Signing and entitlement.** Every Goob program that uses the folder (app, helper or command-line tool) is signed with a certificate of the Goob team and carries the entitlement `com.apple.security.application-groups = [<TeamID>.dev.goob]`. A group prefixed with the program's own Team ID needs no provisioning profile. Tried: programs signed with an **Apple Development** certificate, hardened runtime, not sandboxed, no profile, run normally and use the folder (macOS 27.2.1; command-line tools too). Not tried: a **Developer ID** build (release packaging, below). The Wails template signs ad hoc by default, which isn't enough: a Wails app's macOS build has to sign with the team's identity and an entitlements file holding the group, the way GoobBar's `build.sh` does with `codesign --entitlements`. Whether `wails3 tool sign` passes an entitlements file hasn't been checked.
- **Signed with a certificate without a Team ID** (one the user made in Keychain Access, see check 2): there is no team to name a group with, and an App Group entitlement isn't given to such a build, so it doesn't use a container. All such apps use `~/Library/Application Support/Goob/run/` instead (the home folder from the user database, as `NSHomeDirectory()` gives it and Go's `os/user` reads it, not `$HOME`; beside the suite theme's `Goob/config/`). The app makes `Goob/` and then `run/` with `mkdir` mode `0700`, one level at a time, and checks every level with `lstat`: a folder, not a symbolic link, owned by the user; `run/` also with `mode & 0o077 == 0`. Anything else and the folder isn't used, as above. Tried with GoobBar's host, test source and probes, and GoobKit's helper. The path is 12 bytes shorter than the container's, so the length limit below still holds.
- **Without a certificate or (team-signed) without the entitlement** an app doesn't take part. An ad hoc build has no Team ID, so it can't name the group, has no folder, and connects to nothing (this matches check 2, which refuses it anyway). A team-signed app that lacks the entitlement is a build mistake; what macOS does then isn't relied on (recent versions ask the user before an app opens another app's group container).
- **Sandboxed apps.** No Goob app is sandboxed, and none is planned. A sandboxed app could still reach the folder through the same entitlement, and would also need `com.apple.security.network.client` and `network.server` for Unix sockets. Not tried.

#### Linux

`XDG_RUNTIME_DIR` is made by the login manager (systemd-logind on most desktops), owned by the user, mode `0700`. The first Goob app makes `goob/` inside it with `mkdir` mode `0700`. If `XDG_RUNTIME_DIR` is unset it uses `/tmp/goob-<uid>/`, made the same way; because `/tmp` is shared, the check (with `lstat`: not a symbolic link, owned by the user's uid, `mode & 0o077 == 0`) matters most here, and a folder someone else made first leaves the Goob apps without a folder rather than using it. No signing or entitlement is involved. **Tried** with `go/mediasource` (a release build serving, a release consumer connecting) under a scratch `XDG_RUNTIME_DIR`; the `/tmp` fallback not tried. Sandboxed packages (Flatpak, Snap) don't see the host's runtime folder by default; see "Release packaging".

#### Windows

The folder's parent is the known folder `FOLDERID_LocalAppData`, found with `SHGetKnownFolderPath` (Go: `windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)`) rather than from the environment variable. The first Goob app creates `Goob\` and `Goob\run\` with a protected DACL that grants full control to the user's own SID and nobody else (SDDL `D:P(A;OICI;FA;;;<user SID>)`), passed to `CreateDirectory` at creation. The check: the folder's owner is the user's SID, and its DACL is protected and has no entry for any other SID. No signing is involved. **Not tried.** An app packaged as MSIX has its writes to `AppData` redirected into a private copy, so it wouldn't share the folder; see "Release packaging".

### File names and the path limit

A Unix socket's path has to fit in `sun_path`, which is short, so the files are named by a short **key** rather than by the source id: the first 12 hexadecimal digits (lowercase) of the SHA-256 of the source id's UTF-8 bytes. For `dev.goob.music` the key is `91e8eccd5bd6`. A source has three files in the folder:

| File | What |
| --- | --- |
| `<key>.lock` | Held locked while the source runs (below). |
| `<key>.sock` | The socket. |
| `<key>.json` | The descriptor, which carries the full source id. Written through `<key>.tmp`. |

With the key, the path's length depends only on where the folder is:

| System | `sun_path` (with the terminating zero) | Path | Limit that follows |
| --- | --- | --- | --- |
| macOS | 104 bytes | home folder + 67 bytes | home folder at most 36 bytes: a user name of at most 29 bytes in `/Users/<user>` |
| Linux | 108 bytes | runtime folder + 23 bytes | `XDG_RUNTIME_DIR` at most 84 bytes (`/run/user/<uid>` is at most 20) |
| Windows | 108 bytes (`UNIX_PATH_MAX` in `afunix.h`) | `%LOCALAPPDATA%` + 27 bytes | `%LOCALAPPDATA%` at most 80 bytes: a user name of at most 57 bytes in `C:\Users\<user>\AppData\Local` |

A program whose socket path would be too long doesn't serve (or, for a consumer, can't connect), and says so in its own settings. On Windows a user name that isn't plain ASCII is passed as UTF-8 bytes by Go; whether Windows reads it back the same way hasn't been tried.

**Collisions.** Two different ids with the same key are very unlikely (48 bits, a handful of sources), and they can't harm each other: the lock is per key, so the second one finds it held, reads `<key>.json`, sees another id there, and reports "this source's id clashes with <other id>" instead of serving. Its author then changes the id.

**Source ids.** Reverse-DNS, 1 to 128 bytes of `A–Z a–z 0–9 . -`, stable across launches, unique per source. One app that offers two sources uses two ids. What a source id may be on macOS is tied to the program's signature (check 3, below).

### Descriptor

Each source writes `<key>.json` (mode `0600`; at most 64 KiB), replacing it atomically (write `<key>.tmp`, then rename):

```json
{
  "contract": "goob.media-source",
  "protocols": [1],
  "id": "dev.goob.music",
  "name": "GoobMusic",
  "kind": "library",
  "socket": "91e8eccd5bd6.sock",
  "pid": 4242
}
```

- `contract`: always `goob.media-source`. Files in the folder with anything else are ignored.
- `protocols`: every protocol version the source speaks (see "Versions").
- `id`: the source id. Its key must be the descriptor's file name.
- `name`: shown to the user in pickers ("Show music from: GoobMusic"); at most 100 bytes. A consumer may show it before any check has run (in a "needs updating" or "was updated while it was running" line), so until a connection has passed the checks it is only a label that a file in the folder claims, and is shown as plain text and nothing more.
- `kind`: `library` (plays its own library: GoobMusic), `streaming` (a streaming service: Spotify), `system` (whatever else plays on the computer). Consumers may group or order by it; it grants nothing. An unknown kind is shown without a group.
- `socket`: the socket's file name in the folder, always `<key>.sock`.
- `pid`: for the user's information only (shown when a connection is refused). It is not a liveness check: process ids are reused.

A consumer **ignores** a descriptor that isn't valid JSON, is larger than 64 KiB, has another `contract`, has an `id` that isn't a valid source id or whose key isn't the file's name, or has a `socket` other than `<key>.sock`. It **lists but doesn't connect to** one whose `protocols` share no version with its own (shown as needing an update, see "Versions"), and one whose id isn't known to it is ignored in this phase (see "Third-party sources"). An id is **known** when it equals an identifier on the consumer's source list or begins with one followed by a dot: the same rule check 3 applies, so an app on the list can offer a second source (`dev.goob.music.radio`) without every consumer being rebuilt.

Consumers watch the folder (FSEvents / inotify / ReadDirectoryChangesW, or a rescan every few seconds) and connect to new descriptors. There is no central registry and no daemon: a source is available exactly while its descriptor is there and its socket answers. A descriptor whose socket refuses the connection is skipped until the descriptor changes or the next rescan.

### Starting, quitting and stale files

Only a source touches its own files; **consumers never delete anything** in the folder. This avoids the race where a consumer sees a dead source's files, and deletes them just as the source restarts and writes new ones.

1. On start a source opens `<key>.lock` (creating it, mode `0600`) and takes an exclusive, non-blocking lock on it (`flock` on macOS and Linux, `LockFileEx` on Windows), held for as long as it runs. The system drops the lock when the process ends, crash included.
2. If the lock is held, another copy of the source is running (or another id with the same key, above): this one doesn't serve. An app with a single-instance rule hands over to the first copy anyway.
3. With the lock, whatever socket and descriptor are left over under its key are its own, from an earlier run: it deletes them, binds a new socket, and only then writes the descriptor (atomically). A consumer therefore never sees a descriptor whose socket isn't listening yet.
4. On quit it deletes the descriptor first, then the socket, then releases the lock. After a crash the leftovers stay until the source next starts; consumers simply can't connect to them meanwhile.

### Transport

- macOS and Linux: Unix domain socket, stream type, mode `0600`.
- Windows: also an AF_UNIX socket (Windows 10 1803 and later; Go's `net` package supports it), so the same Go code serves all three systems. Not tried.
- One source serves any number of consumers at once, and may refuse new connections beyond a cap of its own, no lower than 16. A consumer keeps one connection per source it uses and reconnects with back-off (1 s, 2 s, 5 s, then every 10 s) while the descriptor exists.

## Trust

A source takes commands ("pause", "play this queue"), so only the user's own Goob apps may connect. Checks 1 and 2 run on every connection, on both sides, before a single message is read; failing either closes the connection without a reply. Check 3 runs on the consumer side at `welcome`. Check 4 is the user's choice, not a check.

### 1. Same user

The folder is reachable only by the user and the socket is `0600`, so other users can't reach it. In addition each side reads who is at the other end of the socket and closes the connection unless it is its own user:

- **macOS:** `getpeereid` (or `LOCAL_PEERCRED`). Tried.
- **Linux:** `SO_PEERCRED`. Tried (`go/mediasource` tests and a release build on Arch).
- **Windows:** the `SIO_AF_UNIX_GETPEERPID` ioctl (`WSAIoctl`, defined in the Windows SDK's `afunix.h` as `_WSAIOR(IOC_VENDOR, 256)`) gives the peer's process id; `OpenProcess` and `GetTokenInformation(TokenUser)` then give its user SID, which must equal the side's own. GLib and the zbus D-Bus library use the same ioctl. Two caveats: Microsoft's documentation doesn't describe it (it is known from the SDK header and those projects), and a process id can be reused between the ioctl and `OpenProcess`, so the process handle is opened at once and the check is made against that handle. Not tried.

### 2. Which app, on macOS

The same model as GoobLink's private channel today (`PrivateChannel.swift` in GoobLink, LyricsBar and Goob Message):

- **Each app reads how it is signed from its own signature** (`SecCodeCopySelf`, then the signing information with `kSecCSSigningInformation`). Nothing is configured: the signature the apps carry *is* the ecosystem's identity. There are three cases, and the first that applies decides:
  1. **A Team ID** (`kSecCodeInfoTeamIdentifier`, ten capitals and digits: Apple Development, Developer ID): **team mode**. Peers must be signed by the same team, through Apple's chain.
  2. **No Team ID, but a certificate** (`kSecCodeInfoCertificates` is not empty): **own-certificate mode**, for people who build the apps themselves without an Apple developer account and sign them with a code-signing certificate they made (Keychain Access › Certificate Assistant › Create a Certificate…, Self-Signed Root, Code Signing). Peers must be signed with exactly the same leaf certificate, so only programs signed with that certificate's private key are admitted: the same property a team gives, without an Apple-issued identity behind it.
  3. **Neither** (ad hoc: unsigned, or signed with `-`): **trusts nobody**. It has nothing to hold others to, so it connects to no source and accepts no consumer. Its settings say so in one line ("This copy isn't signed by a developer, so it can't check other Goob apps and won't connect to them"). There is no switch to relax this.

  A program in team mode never accepts a peer in own-certificate mode or the other way round: the two requirements below can't both be met. A development build signed with an Apple Development certificate of the team passes this check on the developer's own Mac (tried); so do builds signed with one self-signed certificate (tried, below).
- **The other end must be one of the identifiers on an allowlist**, signed the same way. Each side gets the peer's audit token (`getsockopt(SOL_LOCAL, LOCAL_PEERTOKEN)`, which names that exact process, unlike a process id), builds a `SecCode` from it, and checks it (`SecCodeCheckValidity`, default flags: the running process against its file on disk) against, for each allowed identifier, in team mode:

  ```
  anchor apple generic and identifier "<identifier>" and certificate leaf[subject.OU] = "<own Team ID>"
  ```

  and in own-certificate mode:

  ```
  identifier "<identifier>" and certificate leaf = H"<SHA-1 of the own leaf certificate>"
  ```

  The hash is the SHA-1 of the DER bytes of the program's own leaf certificate (`kSecCodeInfoCertificates[0]`, `SecCertificateCopyData`), in lowercase hexadecimal; it is the form codesign itself writes into such a program's designated requirement. It names no anchor and needs none: the certificate is pinned itself, and a signature only verifies with its private key. A certificate made by someone else, even under the same name, has another hash.

  The identifier is the program's signing identifier (for an app bundle, its `CFBundleIdentifier`). The lists are compiled into the apps and kept in the helper libraries:

  | List | Held by | Identifiers |
  | --- | --- | --- |
  | Sources | consumers | `dev.goob.music` (GoobMusic); `dev.goob.testsource` in development builds only; the Spotify and system sources' identifiers are fixed when those are written |
  | Consumers | sources | `dev.goob.bar` (GoobBar's host), `dev.goob.link` (GoobLink), `dev.gooblink.mac` (the earlier GoobLink for the Mac, while it is still in use) |

  The consumer is the program that holds the connection. In GoobBar that is the host, which carries what sources say to its media plugin; the plugin (`dev.goob.bar.media`) never connects to a source.
- **Both directions.** A consumer checks the source it connected to (something could have put its own socket in a source's place), and a source checks each consumer as soon as it accepts the connection, before reading a single message (so before `hello`).

**After an update, restart.** macOS checks a running process against its program's file on disk. When the **code** in that file changes while the program runs (an update installed in place, or a development rebuild), the running process no longer matches it and every peer refuses it (seen with the test source after a rebuild). What counts is the code's hash: a file replaced by an identical build, or signed again the same way, still matches and is accepted; changed code, signing options or entitlements don't. So:

- A Goob app that installs an update of itself relaunches straight away; a developer restarts what they rebuilt.
- A side whose check 2 fails, but whose peer's file on disk is signed with an identifier on its allowlist and its own Team ID (or, in own-certificate mode, its own leaf certificate) (read with `SecCodeCopyStaticCode` and `SecCodeCopySigningInformation`), still refuses the connection, and reports it as "<Name> was updated while it was running; quit and reopen it" rather than as an unknown program. A consumer has the source's name from its descriptor; a source refuses before `hello`, so it has no name for the consumer and uses the name it keeps beside each identifier on its allowlist.

On Linux and Windows there is no equivalent of check 2 that works for unsigned personal builds, so check 1 is the defence there, unsigned builds connect normally, and a source id is taken at its word (see "What this does not protect against").

### 3. The source id fits the program

Check 2 proves the peer is one of the Goob apps; this check ties the source id the user switches on to the app that serves it. A consumer, on `welcome`:

- closes the connection unless `welcome.source.id` equals the descriptor's `id` (every system);
- on macOS, closes it unless that id **equals the source's signing identifier or begins with it followed by a dot**. GoobMusic, signed as `dev.goob.music`, may serve `dev.goob.music` and `dev.goob.music.<anything>`, and nothing else. The test source, signed as `dev.goob.testsource`, may serve only that id and ids below it.

A refused source is shown as "doesn't match its signature" next to its descriptor's name.

### 4. The user turns each source on

A switch per source in each consumer's settings ("Sources: GoobMusic, Spotify, Other apps"), keyed by source id. A consumer lists every source it knows that it finds, but shows one and sends it commands only while its switch is on.

**First run, and sources added later:** the sources on a consumer's compiled list start **switched on**; the user can switch each off. A consumer stores only the choices the user made, so an id with no stored choice counts as on. A first-party source that arrives later (installed after the consumer, or added to its list by an update) is therefore on from the start, like the rest. Third-party sources start off (see "Third-party sources").

### Development builds: the test source

`dev.goob.testsource` is reserved for a development test source (GoobBar's `GoobTestSource` is one). Its signing identifier and its source id are both `dev.goob.testsource`. A consumer adds it to its source list in development builds only, through a build flag (GoobBar: `GOOB_TEST_SOURCE`, which `build.sh` sets unless `RELEASE=1`), and never in a release. Like any first-party source it starts switched on in the builds that know it. Its `kind` is whatever the data it plays pretends to be.

### What this does not protect against

- A program running as the same user on **Windows or Linux** can pretend to be any source, including one the user has switched on (it only has to write a descriptor first). That is the same boundary every desktop app on those systems lives with. The worst it can do is show wrong song details or ignore commands: consumers never run anything a source sends, and never treat its text as markup.
- On **macOS**, any of the Goob team's apps on the allowlist can serve the ids check 3 gives it; it can't take over another app's ids.
- **Own-certificate mode** rests on the certificate's private key, which lives in the user's login keychain. Any program the user runs that can use that key without being asked (codesign, once the user chose "Always Allow" for it, can be run by any of the user's programs) can sign itself as a Goob app and be admitted. The same is true of an Apple Development key kept in the same keychain; what own-certificate mode lacks is only an Apple-issued identity behind the certificate, so nobody but the user vouches for it. Keeping the key behind a prompt ("Allow" rather than "Always Allow", or a separate keychain that is locked when not building) narrows this. Library validation (hardened runtime) compares Team IDs, so a program in this mode that loads its own libraries (GoobMusic's libmpv) has to turn it off with `com.apple.security.cs.disable-library-validation`; such a program then loads any library put into its bundle, which is tampering with its files (next point).
- Something already able to tamper with the Goob apps themselves (their files or running processes) is past any check they make.

## Messages

UTF-8 JSON, one object per line (`\n`-terminated), at most 1 MiB per line. Every message has a `type`. A **request** also has an `id` chosen by the sender (a string or number, unique on that connection); its answer is a **reply** with `re` set to that id. Messages without an `id` are **events**: nothing answers them. Consumers send requests; sources send replies and events.

### Broken input

| Case | What the receiver does |
| --- | --- |
| A line longer than 1 MiB | Closes the connection, without reading the rest of the line. There is no way to find the next message reliably. |
| A line that isn't valid JSON, or isn't an object, or has no `type` | Closes the connection. A peer that sends one is broken, and guessing would hide it. |
| Valid JSON with a missing or wrongly typed field | Replies `invalid` if the message has an `id`; ignores it if it doesn't. The connection stays open. Except `hello`, next row. |
| A `hello` without a usable `protocols` list or `consumer` | The source replies `invalid` and closes the connection. |
| Any other message before `hello` has been answered | The source replies `protocol` (with `re` if the message had an `id`) and closes the connection. A source sends nothing before `welcome`. |
| No `hello` within 5 seconds of connecting | The source closes the connection. |
| A second `hello` | `protocol` error; the connection stays open with what was agreed first. |
| A reply whose `re` matches nothing waiting | Ignored (it is usually a late reply, below). |

### Waiting for replies

A source answers every request within 5 seconds, except `getArtwork` (10 s) and `playItems` (15 s), which may have to fetch or search. A source that can't finish in that time replies `busy` and doesn't carry the command out later.

A consumer that hasn't had a reply after the time above plus one second (so 6 s, 11 s, 16 s) treats the request as failed and ignores the reply if it still comes. After three such timeouts in a row it closes the connection and reconnects with the usual back-off. A consumer sends `ping` only after 30 s without any message from the source; a `ping` that times out closes the connection at once.

### Versions

The **protocol version** is a whole number, starting at 1. Within a version, only these changes are made, and every party is written to survive them:

- new fields in any message or in the descriptor: ignored by whoever doesn't know them;
- new request types: answered `unsupported` by a source that doesn't know them;
- new event types, topics, capabilities, error codes and `kind`s: an unknown event is ignored, an unknown topic in `subscribe` gets `unsupported`, an unknown capability is ignored, an unknown error code is treated like `internal`, an unknown `kind` is shown without a group.

Anything else (a field changing meaning or type, a new value of `playback` or `repeat`, a required field, a changed rule) needs a new version.

**Negotiation.** The source lists every version it speaks in its descriptor's `protocols`, and the consumer lists every version it speaks in `hello`'s `protocols`. Both are non-empty lists of distinct positive whole numbers.

- The **source chooses** the highest version in both lists and names it in `welcome.protocol`; from then on both use it. A consumer closes the connection if `welcome.protocol` isn't in its own list.
- **No overlap:** a consumer that sees no shared version in a descriptor doesn't connect. It lists the source as needing an update and says which side: if the source's highest version is above the consumer's, "<consumer> needs updating to use <source>", otherwise "<source> needs updating". If the descriptor was out of date and a source finds no shared version in `hello`, it replies `{"type": "error", "re": 1, "code": "protocol", "message": "…", "supported": [1]}` (`supported`: its own list) and closes the connection; the consumer shows the same message and doesn't reconnect until the descriptor changes.
- A Goob app keeps speaking an older version until every Goob app on the other side that it supports has moved on.

### Opening

Consumer, first message on the connection:

```json
{"type": "hello", "id": 1, "protocols": [1], "consumer": {"id": "dev.goob.bar", "name": "GoobBar"}}
```

- `protocols`: see "Versions".
- `consumer.id`: the consumer's identifier, in the source id format. On macOS it is the consumer's signing identifier (`dev.goob.bar`, `dev.goob.link`); on Linux and Windows the same string by convention.
- `consumer.name`: shown to the user (at most 100 bytes): a source may list who is connected ("Shown in: GoobBar, GoobLink").

**What a source may rely on.** On macOS, check 2 has already told the source which allowlisted program is at the other end. A source replies `denied` and closes the connection if `consumer.id` isn't that identifier, so on macOS `consumer.id` is verified. On Linux and Windows it is the consumer's own claim, good for display and logs only. Either way a source treats every accepted consumer the same: the identity never changes what a consumer may do.

**Telling consumers apart.** Each connection is one consumer. A source keeps everything per connection (agreed version, topics, replies owed, the backlog of unsent messages) and needs no id to do so. Two connections with the same `consumer.id` (a consumer that restarted before its old connection was noticed as gone) are two consumers; a source neither merges nor refuses them. A consumer that carries a source to others (GoobBar's host to its plugins, GoobLink to the phone) is one consumer, and the commands it relays are its own.

Source replies:

```json
{"type": "welcome", "re": 1, "protocol": 1,
 "source": {"id": "dev.goob.music", "name": "GoobMusic", "kind": "library"},
 "capabilities": ["play", "pause", "next", "previous", "seek", "queue", "lyrics", "artwork", "playItems", "shuffle", "repeat", "volume"]}
```

The consumer then runs check 3 on `source.id`, and subscribes to what it wants pushed:

```json
{"type": "subscribe", "id": 2, "topics": ["state", "queue", "lyrics"]}
```

The source replies `{"type": "ok", "re": 2}` and immediately sends the current value of each topic, then a new event each time one changes. `state` is always available; the other topics only when the matching capability is listed (asking for one that isn't gets `unsupported`, and nothing changes).

A later `subscribe` **replaces** the set of topics; it doesn't add to it. Topics newly in the set get their current value at once; topics left out stop. `"topics": []` stops all pushes, and a consumer can still use requests.

### Capabilities

| Capability | Means |
| --- | --- |
| `play`, `pause`, `next`, `previous` | The command works in general. A source that can't do it right now (`previous` at the start of the queue) says so with `state.can`, below. |
| `seek` | Seeking within the track. |
| `queue` | The `queue` topic, `getQueue` and `playQueueItem`. |
| `lyrics` | The `lyrics` topic. |
| `artwork` | The `getArtwork` request. |
| `playItems` | "Play these tracks, starting here, from this position": what hand-over needs. |
| `shuffle`, `repeat`, `volume` | The setting can be read in `state` and changed by command. |
| `rate` | The playback rate can be changed with `setRate`. (`state.rate` is always there.) |
| `like` | The track's liked state can be read (`state.track.liked`, a bool; left out when unknown) and changed with `setLiked`. |
| `queueEdit` | The queue can be changed: `moveQueueItem`, `removeQueueItem`, `clearQueue`. Needs `queue`. |
| `levels` | The `levels` topic: sound levels for visualisers, below. |
| `show` | The source has a window of its own and brings it to the front when asked (`show`), or hides it when asked to toggle and it is already in front. |
| `devices` | The source shows the other devices consumers offer (`devices`) and may ask a consumer to move music between itself and one of them (`move`), below. |

Without any capability: the `state` topic, `subscribe`, `getState` and `ping`.

### Events from the source

**`state`**: sent whole, never as a patch, at most every 100 ms (a source coalesces faster changes). It is not sent every second during playback: the consumer computes the position (below).

```json
{"type": "state",
 "playback": "playing",
 "track": {
   "id": "tr-1f3a",
   "title": "Song Title",
   "artist": "Artist Name",
   "album": "Album Title",
   "albumArtist": "Artist Name",
   "duration": 214.6,
   "trackNumber": 3,
   "discNumber": 1,
   "year": 2019,
   "artwork": {"id": "al-77c0", "mime": "image/jpeg"},
   "external": {"isrc": "XX0000000000", "musicbrainz": "…"}
 },
 "position": 83.2,
 "positionAt": 1764712345123,
 "positionCoarse": false,
 "outputLatency": 0.0,
 "rate": 1.0,
 "shuffle": false,
 "repeat": "off",
 "volume": 0.8,
 "can": {"play": true, "pause": true, "next": true, "previous": true, "seek": true},
 "lastActive": 1764712345123}
```

- `playback`: `playing`, `paused`, `stopped` (nothing loaded; `track` is `null`), or `buffering` (playing but waiting for data: the position doesn't move).
- **Position:** see "Position", below.
- `track.id` is the source's own id, meaningful only to that source. `external` holds ids that mean the same thing everywhere (ISRC, MusicBrainz recording id), each when known. A consumer uses them to find the song in another source during hand-over.
- `duration` can be `null` (live streams); the consumer then shows no seek bar.
- `artwork.id` is the source's own; a consumer caches artwork by source id and artwork id together.
- `rate` is always present (1 for normal speed, also while paused). `shuffle`, `repeat` (`off`, `all`, `one`) and `volume` (0 to 1) appear only with their capability.
- `can`: what the buttons may do right now. A consumer disables buttons from this, not from guesses.
- `lastActive`: when playback last started or the user last acted on this source (from the source's own window or through any consumer). A consumer that shows "whatever is playing" follows the source with the newest `lastActive` that is `playing`.
- Text fields are plain text. Consumers never interpret them as HTML or markup.
- **Length caps**, in UTF-8 bytes: ids (track, artwork, `external` values) 128; `title`, `artist`, `album`, `albumArtist` 300; a lyric line's `text` 300; `name` and `credit` 100. A source cuts longer text (at a character boundary) before sending, and replaces control characters with spaces, so JSON escaping at most doubles a field. With that, one track is under 4 KB as JSON and a 200-item `queue` window stays under 1 MiB. `lyrics` holds at most 1000 lines; a source whose `lyrics` message would still pass 1 MiB leaves `words` out. A receiver that gets longer text cuts it for display; it is not a protocol error.

### Position

Several consumers show lyrics, and some light up each word, so the position has to be right to a tenth of a second. These rules come from what LyricsBar's lyrics helper (`lyricsd.py`) learned following the system's Now Playing feed.

**Computing it.** While `playback` is `playing`, a consumer computes the position as

```
position + (now − positionAt) / 1000 × rate
```

and clamps the result to between 0 and `duration`. In any other state it is `position`, unmoving. `positionAt` is Unix time in milliseconds on the same computer, so both sides read the same clock.

**Audible position.** `outputLatency` (seconds, optional, default 0) is how long the sound takes from the player to the speaker: near 0 for built-in speakers, about 0.2 s for Bluetooth, around 2 s for AirPlay. `position` is where the player is; what the listener hears is `position − outputLatency × rate`. Consumers that follow the sound (lyrics, visualisers) use the audible position; a seek bar uses the player's. A source sends a new `state` when the latency changes (the output device changed). A source that can't measure it leaves it out, and the consumer may offer the user its own offset setting.

**Clamping rules.**

- A source never sends a `positionAt` later than its own clock. A consumer that receives one anyway (a source that anchors to a timestamp from elsewhere) uses its own `now` instead: a position in the future would race ahead.
- An old `positionAt` is normal. A source that knows its position exactly sends nothing while a song plays, so four minutes into a song its last `positionAt` is four minutes old, and the computed position is still right. A consumer never treats age alone as staleness.
- Staleness comes from the **consumer's own** events: after the computer wakes from sleep, after the system clock jumps, or after its connection was interrupted, it asks `getState` once (a reconnect gets the state anyway, with `subscribe`).
- A position outside 0 to `duration` is clamped. With `duration: null` only the lower bound applies.

**Coarse positions.** `positionCoarse: true` says the source's own information may be off by up to a second: typically the `system` source, which relays a feed whose timestamps have whole-second resolution. Consumers still show lines; one that lights up single words may turn that off for a coarse source.

**Resync.** A source that knows its position exactly sends `state` only when it jumps (seek, new track, pause, resume, rate change), never to tick. A source whose information drifts (a coarse source, or one relaying another player) may also resend `state` every 5 to 10 seconds while playing, when its estimate has moved more than 0.1 s from what consumers would compute. A consumer applies the new value; for a change under 0.3 s it may ease into it over a second rather than jump, so a highlighted word doesn't flicker back.

**`getState`.** A consumer can ask for the current state at any time (on a seek bar drag, after waking from sleep, or when it suspects drift). The reply is a full `state` message with `re` set.

**What sources relaying another player must handle.** These are the lessons from `lyricsd.py`:

- **Timestamps with whole-second resolution** run up to a second late. An update that arrives within 1.5 s of its timestamp is anchored at its arrival time instead; an older one at its timestamp plus 0.5 s. Either way the source sets `positionCoarse`.
- **Anchors in the future** (a timestamp ahead of the clock) are moved back to now.
- **An update that leaves the position out** (browsers do, on pause, resume or a title change) means "unknown", not 0:00. For the same track the source carries on from the last known position, and never sends 0 as a stand-in.
- **Seeks the feed doesn't report:** a seek learned another way (the player says so directly) is applied only if it is newer than the position the source already has, and only within 3 s of it happening, so an old message can't drag the position back.
- **Feed updates from before a seek:** after a seek has been applied, the feed often still delivers updates sent before it. For 1.5 s after the seek, an update for the same track, while playing, whose position differs by more than 2 s from where the seek puts it now is from before the seek and is dropped.
- **The player's own clock beats a relayed feed**, especially around track changes and crossfades, where the system feed lags. A source with both uses the player's while it is fresh: one that is meant to be rewritten every 10 s while playing counts as gone after 20 s.

**`queue`**:

```json
{"type": "queue", "revision": 41, "total": 120, "offset": 0, "current": 2,
 "items": [{"id": "tr-0a11", "title": "…", "artist": "…", "duration": 201.0}, "…"]}
```

- `items` uses the same track shape as `state.track`. The same track may appear more than once.
- The queue is in the order the source **will play it**: with shuffle on, the shuffled order. What is up next is the items after `current`. A source that can't tell what it will play next doesn't offer the `queue` capability.
- `total`: how many items the whole queue has.
- `offset`: the index, in the whole queue, of `items[0]`.
- `current`: the index **in the whole queue** of the item playing (not an index into `items`), or `null` when nothing in the queue is playing. The item is at `items[current − offset]`.
- **The pushed event is a window**: at most 200 items, starting up to 50 before `current` (from 0 when nothing plays). A source with a shorter queue sends it whole, with `offset: 0`.
- `revision` increases on every change to the queue's items or order (not on a change of `current` alone). A consumer drops an event or reply with a lower revision than one it already has.

To see the rest, a consumer pages with `getQueue`; to jump, it uses `playQueueItem` (both below).

**`lyrics`**: for the current track, sent when the track changes (with `lines: []` if there are none) and when lyrics arrive late.

```json
{"type": "lyrics", "trackId": "tr-1f3a", "synced": true,
 "lines": [
   {"t": 12.4, "end": 15.1, "text": "First line here",
    "words": [{"t": 12.4, "text": "First "}, {"t": 12.9, "text": "line "}, {"t": 13.3, "end": 14.6, "text": "here"}]},
   {"t": 15.9, "text": "Second line"}
 ],
 "credit": "Provider name"}
```

- Times are seconds from the start of the track, compared with the **audible** position (see "Position").
- With `synced: false` the `t`, `end` and `words` fields are absent and the lines are plain text in order.
- `t`: when the line starts. The consumer shows the last line whose `t` ≤ the position.
- `end` (optional): when the line stops being sung. The consumer blanks the line only when the gap between `end` and the next line's `t` (or the end of the track) is **more than 1.5 s** (an instrumental break); for a shorter gap the line stays until the next one, so the display doesn't flicker between lines. Without `end`, a line stays until the next one.
- `words` (optional): word timings, when the provider has them (automatic captions do; LyricsBar lights words today). Each word has `t`, `text` and an optional `end`. The words' `text`s **concatenated exactly** give the line's `text`, spaces included (so languages written without spaces work too). A consumer that finds they don't ignores `words` for that line. A word is lit from its `t`, and stays lit to the end of the line; `end` lets a consumer fade a word that has finished.
- A line with `words` has the same `t` as its first word.

### Requests from the consumer

Every command gets `{"type": "ok", "re": …}` or an error reply. `ok` means the source has carried the command out (the player has been told). **There is no guarantee about the order of `ok` and the `state` event the command causes**: either may arrive first, and some commands change nothing (pausing what is paused, `next` on the last item with repeat off) and are still answered `ok`: `unsupported` is only for a capability or request the source doesn't have, never for one that can't act right now. A consumer shows the result from `state`, not from `ok`; it may show a pressed button meanwhile. Errors look like `{"type": "error", "re": 7, "code": "unsupported", "message": "Seeking isn't possible in this stream"}`, with `code` one of `unsupported`, `invalid`, `notFound`, `stale`, `denied`, `busy`, `protocol`, `internal`. `message` is a short sentence a consumer may show the user.

| Request | Needs | Fields | Notes |
| --- | --- | --- | --- |
| `play` | `play` | | |
| `pause` | `pause` | | |
| `togglePlay` | `play`, `pause` | | Play when paused, pause when playing. |
| `next`, `previous` | `next`, `previous` | | `previous` restarts the track when more than 3 s in, as players do. |
| `seek` | `seek` | `position` (s) | Clamped to the track. |
| `getState` | | | Reply: a full `state` message with `re` set. |
| `getQueue` | `queue` | `offset`, `limit` (at most 200) | Reply: a `queue` message with `re` set, holding that slice of the whole queue (fewer items at the end). |
| `playQueueItem` | `queue` | `index`, `itemId` | Plays the item at `index` in the whole queue. `itemId` must be the id of the item the consumer saw there; if `index` no longer holds that id (the queue changed meanwhile), the source replies `stale` and does nothing, and the consumer refreshes. The id is the whole test: a queue that changed elsewhere but still has that item at that place is not stale. |
| `setShuffle` | `shuffle` | `on` (bool) | |
| `setRepeat` | `repeat` | `mode` (`off`, `all`, `one`) | |
| `setVolume` | `volume` | `volume` (0–1) | |
| `setRate` | `rate` | `rate` | |
| `setLiked` | `like` | `liked` (bool), `trackId` (optional) | Likes or unlikes the playing track. With `trackId`, the source replies `stale` and does nothing if that is no longer the playing track, so a tap that lands just after a track change can't like the wrong song. The new value arrives in `state`. |
| `moveQueueItem` | `queueEdit` | `index`, `itemId`, `to` | Moves the item at `index` so that it ends up at index `to` in the whole queue. `itemId` is checked as for `playQueueItem` (`stale` if it doesn't match). Moving the playing item keeps it playing. A `to` outside the queue is `invalid`. |
| `removeQueueItem` | `queueEdit` | `index`, `itemId` | Removes that item, with the same check. Removing the playing item moves on to the next, as `next` would. |
| `clearQueue` | `queueEdit` | | Removes everything after the playing item; what is playing carries on. |
| `show` | `show` | `toggle` (bool, optional) | Brings the source's own window to the front: opened if it was closed or hidden, taken out of the Dock if it was minimised, and its app made the active one. With `toggle: true`, a window that is already in front (shown, not minimised, and its app the active one) is hidden instead, as its close button would (the app keeps running); a button that opens and closes the window sends that. A source from before `toggle` ignores it and shows the window, so a consumer can always send it. A consumer sends `show` only when the user asked for it there (a Library button), never by itself. Playback doesn't change. |
| `playItems` | `playItems` | `items`, `start`, `position`, `paused`, `from` | Hand-over, below. |
| `getArtwork` | `artwork` | `artworkId`, `maxSize` (px, optional) | Reply: `{"type": "artwork", "re": …, "mime": "image/jpeg", "width": 600, "height": 600, "data": "<base64>"}`. At most 512 KB of image data; the source scales it down to fit. |
| `devices` | `devices` | `devices` | The other devices this consumer can move music to and from, replacing what it offered before; `[]` withdraws them. See "Other devices", below. |
| `ping` | | | Reply `ok`. For checking a connection that has been quiet. |

### Hand-over

Hand-over moves what is playing, with what is up next and the position, from one player to another so the music carries on. The player it leaves may be a source on this computer or something the consumer knows another way (GoobLink: the phone's player, over GoobLink's own link); the player it goes to is a source that offers `playItems`.

**Reading what plays** (from a source): the consumer takes the track and position from `state`, computing the position as of now, and the items after `current` from the queue (the pushed window, then `getQueue` for more). GoobLink, moving the computer's music to the phone, sends that across its own link and then pauses the source once the phone has started.

**Starting it** (on a source): the consumer sends

```json
{"type": "playItems", "id": 9,
 "items": [
   {"id": "tr-1f3a", "title": "Song Title", "artist": "Artist Name", "album": "Album Title", "duration": 214.6,
    "external": {"isrc": "XX0000000000"}},
   {"title": "Another Song", "artist": "Someone Else"},
   "…"
 ],
 "from": "dev.goob.music",
 "start": 0, "position": 83.2, "paused": false}
```

- `items`: 1 to 200 tracks in the order they should play, the one to start with included (usually first, with what was up next after it). Only `title` is required; `id`, `external`, `artist`, `album` and `duration` are given when known. Items from a phone player usually have only `title` and `artist`.
- `from` (optional): the source id the items' `id`s belong to. A source uses an item's `id` only when `from` is its own id; otherwise the ids mean nothing to it.
- `start`: the index in `items` of the item to start with.
- `position`: seconds into that item, **as of when the request is sent**. The consumer computes it from what it last knew of the old player, so time played since is included; if that is past the item's end, the consumer starts with the next item at 0 instead. The source does the same for its own delay: unless `paused` is set, it adds the time between receiving the request and starting the sound (times the rate), so the new player isn't behind the old one by however long the lookup took.
- `paused`: load it and stay paused, rather than play.

The source finds each item in its own catalogue: by `id` (when `from` allows), else by `external` ids, else by title, artist, album and duration (whichever are given). It skips what it can't find.

- **It replaces its queue** with the found items, in the given order, turns shuffle off (the order already is the play order) and leaves repeat as it was.
- **If the start item is found**, playback starts there at `position` (moved on as above), as soon as that item is found: the source doesn't wait for the rest of the list.
- **If it isn't**, playback starts at the beginning of the next item after it that was found; if none after it was found, at the nearest found item before it. `position` is then ignored: it belonged to a different song.
- **The reply** comes once that item is playing (or loaded, with `paused`): the player has opened it and sound is about to come out, not merely been told to load it. An item that turns out not to open counts as not found. Until the reply, `state.playback` is `buffering` at the requested position. The reply comes within the 15 s for `playItems`: `{"type": "ok", "re": 9, "found": 37, "missing": 2, "pending": 1, "started": 0}`. `started` is the index, in `items`, of the item that began. `pending` counts items the source is still looking up: it carries on and adds each one in its place as it is found (each change a new `queue` revision), and drops those it can't find. It stops adding the moment the queue is replaced by anything else (the user plays an album, another `playItems` arrives): late finds belong to the queue they were asked for. `found + missing + pending` is the number of items. A consumer that sees `started` ≠ `start` may tell the user ("Couldn't find this song; playing the next one").
- **If nothing could be matched** by then: `notFound`, and nothing changes. If the source hasn't found anything to start with after 15 s: `busy`, and it doesn't start later.

After `ok` the consumer pauses the old player. The order matters: the music never stops on one side before it has started on the other.

### Other devices

A consumer may reach music players beyond this computer: GoobLink reaches the phone it is linked to. With `devices`, such a consumer offers those devices to a source, so the source can offer the hand-over in its own window ("Play on the phone", "Play here what the phone plays") and ask the consumer to carry it out.

**Offering** (consumer → source, only when the welcome lists `devices`):

```json
{"type": "devices", "id": 12,
 "devices": [{"id": "phone", "name": "Phone", "kind": "phone", "reachable": true, "playing": true}]}
```

- `devices`: at most 8. Each has an `id` (the consumer's own name for it, 1 to 128 bytes, distinct in the list), a `name` to show (at most 100 bytes), `reachable` (music can be moved to or from it now: linked, and moving music is switched on in the consumer) and `playing` (it plays something now). `kind` (optional: `phone`, `computer`, …) chooses an icon and grants nothing. A missing `id`, `name` or `reachable`, a repeated `id` or more than 8 devices is `invalid`.
- The list replaces whatever this consumer offered before. A consumer sends it again whenever any of it changes, and `[]` when it has nothing to offer any more. Its devices go when its connection goes.
- The source replies `ok`; a source without the `devices` capability, or one from before it, replies `unsupported` (a consumer only sends it when the welcome lists `devices`, so that doesn't happen).

**Asking** (source → consumer, an event):

```json
{"type": "move", "device": "phone", "to": "device"}
```

- `to: "device"`: what this source plays goes to the device (the source keeps playing until the device plays it; the consumer then pauses the source, as in "Hand-over"). `to: "source"`: what the device plays comes to **this** source, with `playItems`, whichever source the consumer would choose by itself.
- A source sends `move` only when the user asked for it in the source's own window or menu, never by itself, and only on the connection of a consumer that offered that device. The consumer carries it out as if its own user had asked: its own switches apply, and it tells the user in its own way if it can't. Nothing answers the event; the result shows in `state`, and in the next `devices` (`playing`).
- A source shows a device's controls only while it is `reachable`, and each only when it makes sense: "to the device" while something plays here, "from the device" while the device is `playing`.

**Compatibility.** Within protocol 1: an older source answers `devices` with `unsupported` (and lists no `devices` capability, so it is never sent); an older consumer never offers devices, so it never receives `move` (and would ignore the unknown event anyway).

## What each party must do

**A source:**
- finds or creates the runtime folder as above (on macOS through the App Group container call), holds its lock file while it runs, and removes its descriptor and socket on quit;
- names its files by its key, and doesn't serve if the socket path would be too long;
- lists every protocol version it speaks in its descriptor, and chooses the highest shared one in `welcome`;
- runs checks 1 and 2 when it accepts a connection, before reading anything, and on macOS refuses a `hello` whose `consumer.id` isn't the identifier check 2 found;
- serves only source ids that fit its signing identifier;
- sends `state` on every change that matters, coalesced to at most 10 per second, and never ticks the position (a drifting source may resync every 5 to 10 s);
- never sends a `positionAt` in the future, and never sends 0 for a position it doesn't know;
- keeps text within the length caps;
- answers every request it has a capability for, and `unsupported` to the rest;
- closes a connection that hasn't sent `hello` within 5 seconds;
- never blocks its player on a slow consumer: one that falls more than 64 messages behind is disconnected;
- relaunches after updating itself in place;
- with `devices`, sends `move` only when its user asked, and only to the consumer that offered the device.

**A consumer:**
- never deletes files in the runtime folder;
- ignores descriptors that break the rules above, and doesn't connect to one with no shared protocol version;
- runs checks 1, 2 and 3, and reports a peer that was updated while running as needing a restart;
- shows only sources the user has switched on; first-party sources start on;
- computes the position itself, from the last `state`, with the clamping rules, and follows the sound with `outputLatency`;
- treats every text field as plain text, and cuts lengths over the caps before showing them;
- disables controls from `state.can` and the capabilities;
- reconnects quietly; while a source is gone it shows nothing, not an error;
- offers devices only to a source whose welcome lists `devices`, keeps that list current, and carries out a `move` as if its own user had asked.

## What has been tried

On macOS 27.2.1, by GoobBar's host (consumer), `GoobTestSource` (source) and a probe consumer, all Swift, signed with an Apple Development certificate, hardened runtime, not sandboxed (and, for own-certificate mode: the same host, test source and probe consumer signed with a throwaway self-signed code-signing certificate, hardened runtime, `--timestamp=none`, no entitlements, meeting in `Application Support/Goob/run/`; the test source and a Go stand-in source (`go/mediasource`) signed with a second self-signed certificate under the same identifier were refused both ways, and an ad hoc Go stand-in was refused by the host; a team-signed host never looks in that folder, and refused a first-party plugin signed with the self-signed certificate):

- the App Group container through `containerURL` (and `mkdir` of the container being refused), the folder checks, the lock, and the socket and descriptor under hashed names with `protocols` lists;
- a descriptor under another name, and one with no shared version, being left alone (the second listed as needing an update);
- a source quitting and coming back; checks 1 and 2 in both directions, including a same-team program posing as the test source; a peer changed on disk while running being refused with the restart message, both ways;
- `hello` refused for a missing `protocols` or `consumer` and for a `consumer.id` that isn't the checked identifier; a `protocol` refusal not retried until the descriptor changes; a `welcome` naming another id than the descriptor being refused;
- `subscribe`, the `state` and `lyrics` events with word timings, `play`, `pause`, `seek`, `next`, `previous`, `getArtwork`, `getState` after a clock jump, and a silent source dropped after a failed `ping`;
- on the source side only (asked by the probe, not used by a real consumer): the `queue` window, `getQueue` paging, `playQueueItem` with `stale`, and `playItems` with its reply.
- `show`: GoobBar's Library button asked GoobMusic (Go, `go/mediasource`), whose window came to the front from behind other windows; with `toggle: true` (on the real Touch Bar, through GoobBar's hooks), the first press brought GoobMusic's window to the front and the second, with it in front, hid the app; the test source answered `ok` and kept its pretend window shown or hidden.

- `devices` and `move`, in Go (`go/mediasource`): between the real phone and computer, GoobLink (`dev.goob.link`) offered the linked phone to the signed GoobMusic (reachable once the link was up), and to a signed stand-in source a `move` each way was carried out (to the source: `playItems` with the phone's queue about 230–370 ms after the `move`; to the device: the song and its queue sent to the phone). GoobMusic's own buttons were looked at, not pressed (no synthetic input), and are covered by tests. GoobBar's host, which never offers devices, stayed connected to GoobMusic throughout.

Not tried yet: anything in Go (including the cgo container call); a Developer ID build; anything on Windows, and on Linux anything beyond `go/mediasource` itself (no real Goob app has served or consumed there); the second half of check 3 (an id that doesn't fit the signing identifier: no allowed program serves another's id today); a key collision; a symbolic link in place of the folder; a consumer using the queue or hand-over for real; `shuffle`, `repeat`, `volume` and `rate`; two real consumers on one source at once.

### Sound levels

A visualiser should move with the real sound, and only the player has the samples: a consumer measuring the computer's sound output would need the system's audio recording permission and still wouldn't know whose sound it is. So a source with the `levels` capability sends them.

- A consumer subscribes to the topic `levels` like any other. The source sends levels **only while at least one consumer is subscribed to it and sound is playing**; "playing" means `state.playback` is `playing` (not `buffering`). When playback stops it sends one last message with every band at 0 and then nothing; that message can be dropped like any other (below), so a consumer also treats any `state` that isn't `playing` as silence.
- `{"type": "levels", "at": 1764712345123, "bands": [0.12, 0.4, …]}`. `at` is the time (Unix ms) at which that sound reaches the output, on the same footing as `positionAt`, so a consumer applies `outputLatency` the way it does for lyrics. `bands` holds 8 to 64 numbers from low to high frequency, each 0 to 1 on a scale the source chooses to look right (for instance −60 dB to 0 dB mapped to 0–1); the count stays the same for a connection.
- At most 30 messages a second. They are exempt from the 64-message back-pressure rule in one way: a source drops a `levels` message rather than queue it behind others, so levels never delay `state` and never get a consumer disconnected.
- Levels are for showing and nothing else: a consumer doesn't store them or pass them on beyond its own display, and they aren't part of `getState`.

## Later phases

These are settled as far as stated and deliberately left for the phase named.

### Third-party sources

Version 1 is first-party only: on every system a consumer ignores descriptors whose id isn't known to it (equal to, or below, an identifier on its compiled list; see "Descriptor"). When the ecosystem opens up, approval works like this, in each consumer:

1. On macOS, the consumer lists a refused source under "Other sources", with what its signature says: its identifier, the developer's name and Team ID from the certificate (only for a certificate issued through Apple; a self-signed certificate's name is the signer's own choice and is shown as such), or "not signed by a developer".
2. The user approves it with a switch, off at first. The consumer records the source's **designated requirement** (`SecCodeCopyDesignatedRequirement`): for a developer-signed app that is "this identifier, this team", so updates keep working; for an ad hoc build it is the code's hash, so every rebuild has to be approved again.
3. From then on check 2 accepts the recorded requirement as well as the allowlist, and check 3 holds the source to ids below its own signing identifier. Turning the switch off removes it.

Still to decide in that phase: how a third-party source reaches the folder on macOS (an app of another team can't carry the Goob team's App Group entitlement; a sandboxed one can't open the container at all, and recent macOS asks the user before an unsandboxed one does, so either the ecosystem accepts that prompt or adds a second folder for third parties), and what approval means on Linux and Windows, where there is no signature to record.

### Release packaging

The contract has only been run with development builds. When the apps are packaged for release:

- **macOS:** Developer ID signing and notarisation, with the App Group entitlement, has to be checked to behave as the development build does.
- **Windows:** an MSIX package redirects writes to `AppData` into the package's own copy, so an MSIX-packaged Goob app wouldn't share the runtime folder; the NSIS installer (the Wails template's default) doesn't do this. A Goob app packaged as MSIX would need the folder moved or the redirection turned off for it; decided if MSIX is ever chosen.
- **Linux:** Flatpak and Snap don't expose `$XDG_RUNTIME_DIR/goob/` to the app by default (Flatpak would need `--filesystem=xdg-run/goob:create`); AppImage, deb and rpm (the template's formats) run unconfined. Not tried.

## Open points

- **The Windows peer check:** the `SIO_AF_UNIX_GETPEERPID` route above is written from the SDK header and other projects' code; it hasn't been run.
- **Identifiers still to fix:** the Spotify and system sources' signing identifiers and source ids, when they are written.
- **Phone side:** GoobLink carries a source's state to the phone over its own link. That link isn't this socket, so how GoobLink maps these messages onto it is part of GoobLink's plan.
- **Several consumers commanding one source** (the Touch Bar and the phone both pressing pause) need no locking: commands are applied in the order they arrive, and every consumer sees the resulting `state`.
