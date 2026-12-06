# mediasource (Go)

The Go helper for the media source contract (`../../contracts/media-source.md`, which is the authority). A self-contained module, `goobkit/mediasource`; its only dependency is `golang.org/x/sys`. Apps use it with a `replace` line pointing at this folder (GoobMusic: `replace goobkit/mediasource => ../GoobKit/go/mediasource`).

## What it does

- **Runtime folder** per system (`RuntimeFolder`): macOS the App Group container `<TeamID>.dev.goob/run` (from the program's own signature), Linux `$XDG_RUNTIME_DIR/goob` or `/tmp/goob-<uid>`, Windows `%LOCALAPPDATA%\Goob\run` with a protected DACL. Made if missing, checked (owner, permissions, not a link) and refused if wrong.
- **Files:** key (`Key`: first 12 hex of SHA-256 of the id), `<key>.lock` held while serving (`ErrRunning` if another copy holds it, `ErrIDClash` if another id has the key), socket path length checked against `sun_path`, descriptor written atomically after the socket is bound, descriptor and socket removed on `Close`.
- **Trust** (`SystemChecker`): check 1 same user (getpeereid / `SO_PEERCRED` / `SIO_AF_UNIX_GETPEERPID` + token SID), check 2 on macOS the peer's running code by audit token against `anchor apple generic and identifier "<id>" and certificate leaf[subject.OU] = "<own team>"` (cgo, Security framework), with "was updated while it was running" told apart; check 3 the welcome/hello id fits the signing identifier. A program without a Team ID trusts nobody (`ErrNotSigned`). `SameUserOnly` is check 1 alone, for tests and unsigned tools.
- **Source side** (`Serve(Config)`): hello/welcome with protocol choice and refusals (`invalid`, `denied`, `protocol`), subscribe with replace semantics, `ping`, `getState`, `getQueue` paging, `getArtwork` (at most 4 at once, ≤512 KB), commands passed to a `Handler` with the reply deadlines (5 s, artwork 10 s, `playItems` 15 s, then `busy`), `unsupported` for capabilities not declared, `stale` left to the handler. `PublishState` (cleaned, coalesced to ≤10 per second), `PublishQueue` (window of 200 items from up to 50 before the current one), `PublishLyrics` (≤1000 lines, word timings kept only when the words add up to the line). Limits: 1 MiB lines, a consumer more than 64 messages behind is disconnected, broken input closes the connection, unknown fields are ignored. `Consumers()` and `ConsumersChanged` for a "Shown in" list.
- **Consumer side** (`Dial`): reads the descriptor, connects, runs checks 1–3 (against the allowlist given, or the source's own id), says hello; `Request`, `Events`, `Done`.

## Checked

- `go test ./...` on macOS 27.2.1 (Apple M2): 24 tests, also under `-race -count=3`: keys, ids, cutting, the queue window, state and lyrics cleaning, files and lifecycle, id clash, path length, every hello refusal, broken input, subscribe, coalescing, queue paging, lyrics push, commands and deadlines (`busy`), unsupported capabilities, a slow consumer dropped at 64 behind, consumer list, folder checks, an ad hoc program trusting nobody, the requirement string. Tests run unsigned, so they use `SameUserOnly` and temporary folders.
- **Signed, for real (macOS):** GoobMusic (`dev.goob.music`) serving through this module, consumed by GoobBar's Swift host (`dev.goob.bar`) and by GoobMusic's Go test consumer (signed `dev.goob.bar`): all three checks passed on both sides, and an unsigned program was refused.
- **Linux and Windows: built, not run.** `GOOS=linux` and `GOOS=windows` builds pass; none of their folder, lock or peer-credential code has run. The Windows peer check (`SIO_AF_UNIX_GETPEERPID`, token user SID) and the DACL check are written from the documentation only.

## Quirks

- Tests need short socket paths, so they make their folders under `/tmp`, not `t.TempDir()` (macOS `sun_path` is 104 bytes).
- The macOS part is cgo with `-fobjc-arc`; building for macOS needs Xcode's command line tools.
