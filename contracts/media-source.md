# Media source contract

**Version 1. Written down; no helper library implements it yet.** The Go and Swift helpers come when GoobBar or GoobMusic first needs them, and this document is what they implement.

A **media source** is anything that plays music and can say what is playing: GoobMusic, the Spotify source, the "whatever else plays" source (the system's Now Playing). A **consumer** shows it and controls it: GoobBar's media plugin, GoobLink. Every source speaks the same protocol, so each player is taught to the ecosystem once and every consumer accepts every source.

## In one paragraph

A source listens on a local socket in the user's Goob runtime folder and puts a small descriptor file next to it. A consumer finds sources by reading that folder, connects, checks that the other end belongs to the same user (and, on macOS, is signed by the ecosystem's identity), says hello, and subscribes. From then on the source pushes the state whenever it changes and answers commands. Messages are JSON, one per line.

## Finding a source

### The runtime folder

All sources put their socket and descriptor in one folder, owned by the user and readable only by them (mode `0700`):

| System | Folder |
| --- | --- |
| macOS | `$TMPDIR/goob/` (the per-user temporary folder, `/var/folders/…/T/goob/`) |
| Linux | `$XDG_RUNTIME_DIR/goob/` (usually `/run/user/<uid>/goob/`); if unset, `/tmp/goob-<uid>/` |
| Windows | `%LOCALAPPDATA%\Goob\run\` |

The folder is short on purpose: Unix socket paths are limited to about 100 bytes. A process that creates the folder sets its mode; a process that finds it with any other owner or wider permissions doesn't use it.

### Descriptor

Next to its socket each source writes `<source-id>.json` (mode `0600`), replacing it atomically (write to a temporary file, then rename):

```json
{
  "contract": "goob.media-source",
  "protocol": 1,
  "id": "dev.goob.music",
  "name": "GoobMusic",
  "kind": "library",
  "socket": "dev.goob.music.sock",
  "pid": 4242
}
```

- `id`: reverse-DNS, stable across launches, unique per source. One app that offers two sources uses two ids.
- `name`: shown to the user in pickers ("Show music from: GoobMusic").
- `kind`: `library` (plays its own library: GoobMusic), `streaming` (a streaming service: Spotify), `system` (whatever else plays on the computer). Consumers may group or order by it; it grants nothing.
- `socket`: file name of the socket, relative to the folder.
- `pid`: lets a consumer skip a descriptor whose process is gone. The source removes its descriptor and socket when it quits; a crashed source leaves them behind, and the next consumer that finds the process gone may delete both.

Consumers watch the folder (FSEvents / inotify / ReadDirectoryChangesW, or a rescan every few seconds) and connect to new descriptors. There is no central registry and no daemon: a source is available exactly while its descriptor is there and its socket answers.

### Transport

- macOS and Linux: Unix domain socket, stream type, mode `0600`.
- Windows: also an AF_UNIX socket (supported since Windows 10 1803 and by Go's `net` package), so all three systems run the same code. Its folder carries an owner-only ACL.
- One source serves any number of consumers at once. A consumer keeps one connection per source it uses and reconnects with back-off (1 s, 2 s, 5 s, then every 10 s) while the descriptor exists.

## Trust

A source takes commands ("pause", "play this queue"), so only the user's own Goob apps may connect. Every check below runs on every connection, on both sides; failing any one closes the connection without a reply.

1. **Same user, enforced by the system.** The folder is `0700` and the socket `0600`, so other users can't reach it. In addition, each side reads its peer's user from the socket (`LOCAL_PEERCRED` / `getpeereid` on macOS, `SO_PEERCRED` on Linux) and closes the connection if it isn't its own. Windows AF_UNIX sockets have no peer-credential call, so there the folder ACL is the check.
2. **Signed by the ecosystem, on macOS.** Each side gets its peer's audit token (`LOCAL_PEERTOKEN`), builds a `SecCode` from it and checks it against one designated requirement: the ecosystem's Team ID. This is the same idea as GoobLink's private channel today. Builds signed only ad hoc (development) can't satisfy it, so the check has one switch, off by default, labelled for development: "Allow unsigned Goob apps". Windows and Linux have no equivalent that works for unsigned personal builds. There, check 1 and check 3 are the defence.
3. **The user turns each source on.** A consumer that finds a new source lists it, but neither shows it nor sends it commands until the user switches it on. Each source gets its own switch in the consumer's settings ("Sources: GoobMusic, Spotify, Other apps"). Switching it on records the source's `id`. On macOS it also records the code identity the source presented, so an impostor using the same `id` and signed differently is refused.

What this does not protect against: a program running as the same user on Windows or Linux can pretend to be a source the user has switched on. That is the same boundary every desktop app on those systems lives with. The worst it can do is show wrong song details or ignore commands; consumers never run anything a source sends, and never treat its text as markup.

Sources treat consumers the same way: a source answers `hello` only after checks 1 and 2.

## Messages

UTF-8 JSON, one object per line (`\n`-terminated), at most 1 MiB per line. Every message has a `type`. A **request** also has an `id` chosen by the sender (a string or number, unique on that connection); its answer is a **reply** with `re` set to that id. Messages without an `id` are **events**: nothing answers them.

Rules for versions to come: fields may be added at any time and unknown fields are ignored. An unknown request type gets the `unsupported` error; an unknown event type is ignored. A change that would break this needs a new `protocol` number, and a source may then accept more than one.

### Opening

Consumer, first message on the connection:

```json
{"type": "hello", "id": 1, "protocol": 1, "consumer": {"id": "dev.goob.bar.media", "name": "GoobBar"}}
```

Source replies:

```json
{"type": "welcome", "re": 1, "protocol": 1,
 "source": {"id": "dev.goob.music", "name": "GoobMusic", "kind": "library"},
 "capabilities": ["play", "pause", "next", "previous", "seek", "queue", "lyrics", "artwork", "playItems", "shuffle", "repeat"]}
```

If it can't speak the consumer's protocol: `{"type": "error", "re": 1, "code": "protocol", "message": "…", "supported": [1]}`, then it closes the connection.

Then the consumer subscribes to what it wants pushed:

```json
{"type": "subscribe", "id": 2, "topics": ["state", "queue", "lyrics"]}
```

The source replies `{"type": "ok", "re": 2}` and immediately sends the current value of each topic, then a new event each time one changes. `state` is always available; the other topics only when the matching capability is listed.

### Capabilities

| Capability | Means |
| --- | --- |
| `play`, `pause`, `next`, `previous` | The command works now and in general. A source that can't skip right now (start of the queue) says so with `state.can`, below. |
| `seek` | Seeking within the track. |
| `queue` | The `queue` topic. |
| `lyrics` | The `lyrics` topic. |
| `artwork` | The `getArtwork` request. |
| `playItems` | "Play these tracks, starting here": what hand-over needs. |
| `shuffle`, `repeat`, `volume`, `rate` | The setting can be read in `state` and changed by command. |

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
 "rate": 1.0,
 "shuffle": false,
 "repeat": "off",
 "volume": 0.8,
 "can": {"play": true, "pause": true, "next": true, "previous": true, "seek": true},
 "lastActive": 1764712345123}
```

- `playback`: `playing`, `paused`, `stopped` (nothing loaded; `track` is `null`), or `buffering` (playing but waiting for data: the position doesn't move).
- **Position:** while `playing`, the current position is `position + (now − positionAt) / 1000 × rate`, capped at `duration`. `positionAt` is Unix time in milliseconds on the same computer. A source sends a new `state` when the position jumps (seek, new track, pause), never to tick.
- `track.id` is the source's own id, meaningful only to that source. `external` holds ids that mean the same thing everywhere (ISRC, MusicBrainz recording id), each when known. A consumer uses them to find the song in another source during hand-over.
- `duration` can be `null` (live streams); the consumer then shows no seek bar.
- `repeat`: `off`, `all`, `one`. `volume` is 0 to 1. These fields appear only with their capability.
- `can`: what the buttons may do right now. A consumer disables buttons from this, not from guesses.
- `lastActive`: when playback last started or the user last acted on this source. A consumer that shows "whatever is playing" follows the source with the newest `lastActive` that is `playing`.
- Text fields are plain text. Consumers never interpret them as HTML or markup, and cut them for display, not in storage.

**`queue`**:

```json
{"type": "queue", "revision": 41, "current": 2,
 "items": [{"id": "tr-0a11", "title": "…", "artist": "…", "duration": 201.0}, "…"]}
```

`items` uses the same track shape as `state.track`. A source may send a window rather than the whole queue: at most 200 items, starting with up to 50 before `current`; `offset` then gives the index of the first item. `revision` increases on every change, so a consumer can drop a stale update.

**`lyrics`**: for the current track, sent when the track changes (with `lines: []` if there are none) and when lyrics arrive late.

```json
{"type": "lyrics", "trackId": "tr-1f3a", "synced": true,
 "lines": [{"t": 12.4, "text": "First line"}, {"t": 15.9, "text": "Second line"}],
 "credit": "Provider name"}
```

With `synced: false` the `t` fields are absent and the lines are plain text in order. Times are seconds from the start of the track. The consumer highlights the last line whose `t` ≤ the computed position.

### Requests from the consumer

Every command gets `{"type": "ok", "re": …}` or an error reply. Errors look like `{"type": "error", "re": 7, "code": "unsupported", "message": "Seeking isn't possible in this stream"}`, with `code` one of `unsupported`, `invalid`, `notFound`, `denied`, `busy`, `protocol`, `internal`. `message` is a short sentence a consumer may show the user.

| Request | Fields | Notes |
| --- | --- | --- |
| `play` | | |
| `pause` | | |
| `togglePlay` | | Play when paused, pause when playing. |
| `next`, `previous` | | `previous` restarts the track when more than 3 s in, as players do. |
| `seek` | `position` (s) | Clamped to the track. |
| `setShuffle` | `on` (bool) | |
| `setRepeat` | `mode` (`off`, `all`, `one`) | |
| `setVolume` | `volume` (0–1) | |
| `setRate` | `rate` | |
| `playItems` | `items`, `start`, `position`, `paused` | Hand-over, below. |
| `getArtwork` | `artworkId`, `maxSize` (px, optional) | Reply: `{"type": "artwork", "re": …, "mime": "image/jpeg", "width": 600, "height": 600, "data": "<base64>"}`. At most 512 KB of image data; the source scales it down to fit. Consumers cache by `artworkId`. |
| `ping` | | Reply `ok`. For checking a connection that has been quiet. |

### Hand-over

To move playback from one source to another (GoobLink: from the computer to the phone and back), the consumer reads the old source's `state` and `queue`, then asks the new source:

```json
{"type": "playItems", "id": 9,
 "items": [
   {"id": "tr-1f3a", "title": "Song Title", "artist": "Artist Name", "album": "Album Title", "duration": 214.6,
    "external": {"isrc": "XX0000000000"}},
   "…"
 ],
 "start": 0, "position": 83.2, "paused": false}
```

The new source finds each item in its own catalogue: by `id` if the id is its own (same server), else by `external` ids, else by title, artist, album and duration. It skips what it can't find. It replies `ok` with `{"found": 37, "missing": 3}`, or `notFound` if nothing could be matched. The consumer then pauses the old source. The order matters: the music never stops on one side before it has started on the other.

## What each party must do

**A source:**
- creates the folder and files with the permissions above, and removes its descriptor and socket on quit;
- runs the trust checks before answering `hello`;
- sends `state` on every change that matters, coalesced to at most 10 per second, and never ticks the position;
- answers every request it has a capability for, and `unsupported` to the rest;
- never blocks its player on a slow consumer: one that falls more than 64 messages behind is disconnected.

**A consumer:**
- shows only sources the user has switched on, and runs the trust checks;
- computes the position itself, from the last `state`;
- treats every text field as plain text, and caps lengths before showing them;
- disables controls from `state.can` and the capabilities;
- reconnects quietly; while a source is gone it shows nothing, not an error.

## Open points

- **The Team ID** used by check 2: it doesn't exist until the apps are signed. Until then the "Allow unsigned Goob apps" switch is the only way to run the check-2 path.
- **Phone side:** GoobLink carries a source's state to the phone over its own link. That link isn't this socket, so how GoobLink maps these messages onto it is part of GoobLink's plan.
- **Several consumers commanding one source** (the Touch Bar and the phone both pressing pause) need no locking: commands are applied in the order they arrive, and every consumer sees the resulting `state`.
