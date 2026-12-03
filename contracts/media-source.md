# Media source contract

**Version 1. Written down; no helper library implements it yet.** The Go and Swift helpers come when GoobBar or GoobMusic first needs them, and this document is what they implement.

A **media source** is anything that plays music and can say what is playing: GoobMusic, the Spotify source, the "whatever else plays" source (the system's Now Playing). A **consumer** shows it and controls it: GoobBar's media plugin, GoobLink. Every source speaks the same protocol, so each player is taught to the ecosystem once and every consumer accepts every source.

## In one paragraph

A source listens on a local socket in the user's Goob runtime folder and puts a small descriptor file next to it. A consumer finds sources by reading that folder, connects, checks that the other end belongs to the same user (and, on macOS, is one of the Goob apps it knows, signed by the same developer team as itself), says hello, and subscribes. From then on the source pushes the state whenever it changes and answers commands. Messages are JSON, one per line.

## Finding a source

### The runtime folder

All sources put their socket and descriptor in one folder, owned by the user and readable only by them (mode `0700`):

| System | Folder |
| --- | --- |
| macOS | `~/Library/Group Containers/<TeamID>.dev.goob/run/`: the App Group container of the Goob apps' developer team |
| Linux | `$XDG_RUNTIME_DIR/goob/` (usually `/run/user/<uid>/goob/`); if unset, `/tmp/goob-<uid>/` |
| Windows | `%LOCALAPPDATA%\Goob\run\` |

A process that creates the folder sets its mode; a process that finds it with any other owner or wider permissions doesn't use it. Unix socket paths are limited to 104 bytes on macOS, 108 on Linux and 108 on Windows (`UNIX_PATH_MAX` in `afunix.h`; the path is passed as bytes, so a long or non-ASCII user name in `%LOCALAPPDATA%` uses more of it), so socket file names stay short (the source id plus `.sock`); a source whose path would be too long doesn't start its socket and says so in its own settings.

**Sandboxed apps (macOS).** A sandboxed app can't reach another app's `$TMPDIR` or any folder outside its container, but it can reach an App Group container its entitlements name. That is why the macOS folder is the team's group container and not `$TMPDIR`: every Goob app, sandboxed or not, carries the `com.apple.security.application-groups` entitlement for `<TeamID>.dev.goob`, and all of them meet in the same folder. (Developer ID apps may use a group prefixed with their own Team ID without a provisioning profile.) Without the entitlement, recent macOS asks the user before an app opens another app's group container, so a Goob app that lacks it is a build mistake. A sandboxed app also needs `com.apple.security.network.client` and `network.server` for Unix sockets. Not tried yet: no Goob app is sandboxed today.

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
- `pid`: for the user's information only (shown when a connection is refused). It is not a liveness check: process ids are reused.

Consumers watch the folder (FSEvents / inotify / ReadDirectoryChangesW, or a rescan every few seconds) and connect to new descriptors. There is no central registry and no daemon: a source is available exactly while its descriptor is there and its socket answers. A descriptor whose socket refuses the connection is skipped until the descriptor changes or the next rescan.

### Starting, quitting and stale files

Only a source touches its own files; **consumers never delete anything** in the folder. This avoids the race where a consumer sees a dead source's files, and deletes them just as the source restarts and writes new ones.

1. On start a source opens `<source-id>.lock` and takes an exclusive, non-blocking lock on it (`flock` on macOS and Linux, `LockFileEx` on Windows), held for as long as it runs. The system drops the lock when the process ends, crash included.
2. If the lock is held, another copy of the source is running: this one doesn't serve (an app with a single-instance rule hands over to the first copy anyway).
3. With the lock, whatever socket and descriptor are left over are its own, from an earlier run: it deletes them, binds a new socket, and only then writes the descriptor (atomically). A consumer therefore never sees a descriptor whose socket isn't listening yet.
4. On quit it deletes the descriptor first, then the socket, then releases the lock. After a crash the leftovers stay until the source next starts; consumers simply can't connect to them meanwhile.

### Transport

- macOS and Linux: Unix domain socket, stream type, mode `0600`.
- Windows: also an AF_UNIX socket (supported since Windows 10 1803 and by Go's `net` package), so all three systems run the same code. Its folder carries an owner-only ACL.
- One source serves any number of consumers at once. A consumer keeps one connection per source it uses and reconnects with back-off (1 s, 2 s, 5 s, then every 10 s) while the descriptor exists.

## Trust

A source takes commands ("pause", "play this queue"), so only the user's own Goob apps may connect. Every check below runs on every connection, on both sides, before a single message is read; failing any one closes the connection without a reply.

### 1. Same user

The folder is `0700` (owner-only ACL on Windows) and the socket `0600`, so other users can't reach it. In addition each side reads who is at the other end of the socket and closes the connection unless it is its own user:

- **macOS:** `getpeereid` (or `LOCAL_PEERCRED`).
- **Linux:** `SO_PEERCRED`.
- **Windows:** the `SIO_AF_UNIX_GETPEERPID` ioctl (`WSAIoctl`, defined in the Windows SDK's `afunix.h` as `_WSAIOR(IOC_VENDOR, 256)`) gives the peer's process id; `OpenProcess` and `GetTokenInformation(TokenUser)` then give its user SID, which must equal the side's own. GLib and the zbus D-Bus library use the same ioctl. Two caveats: Microsoft's documentation doesn't describe it (it is known from the SDK header and those projects), and a process id can be reused between the ioctl and `OpenProcess`, so the process handle is opened at once and the check is made against that handle. **Not tried yet on Windows.**

### 2. Which app, on macOS

The same model as GoobLink's private channel today (`PrivateChannel.swift` in GoobLink, LyricsBar and Goob Message):

- **Each app reads its own Team ID from its own signature** (`SecCodeCopySelf`, then the signing information). Nothing is configured: the Team ID the apps are signed with *is* the ecosystem's identity.
- **An app without a Team ID of its own trusts nobody.** An ad hoc build (development, or unsigned) has nothing to hold others to, so it connects to no source and accepts no consumer. Its settings say so in one line ("This copy isn't signed by a developer, so it can't check other Goob apps and won't connect to them"). There is no switch to relax this.
- **The other end must be one of the identifiers on an allowlist**, signed by the same team. Each side gets the peer's audit token (`getsockopt(SOL_LOCAL, LOCAL_PEERTOKEN)`, which names that exact process, unlike a process id), builds a `SecCode` from it, and checks it against, for each allowed identifier:

  ```
  anchor apple generic and identifier "<identifier>" and certificate leaf[subject.OU] = "<own Team ID>"
  ```

  A consumer's allowlist holds the identifiers of the sources it knows (GoobMusic, the Spotify source, the system source); a source's allowlist holds the consumers' (GoobBar, GoobLink). The lists are compiled into the apps and kept in the helper libraries.
- **Both directions.** A consumer checks the source it connected to (something could have put its own socket in a source's place), and a source checks each consumer as soon as it accepts the connection, before reading a single message (so before `hello`).

On Linux and Windows there is no equivalent that works for unsigned personal builds, so check 1 is the defence there (see "What this does not protect against").

### 3. The user turns each source on

This is a feature switch, not a trust check: a consumer lists every trusted source it finds, but shows one and sends it commands only once the user has switched it on, in the consumer's settings ("Sources: GoobMusic, Spotify, Other apps"). A source the consumer doesn't know at all (not on its allowlist) never gets this far.

### Third-party sources (not in version 1)

A source made by someone else isn't signed by the Goob team, so check 2 refuses it. When the ecosystem opens up, approval works like this, in each consumer:

1. The consumer lists a refused source under "Other sources", with what its signature says: its identifier, the developer's name and Team ID from the certificate, or "not signed by a developer".
2. The user approves it with a switch. The consumer records the source's **designated requirement** (`SecCodeCopyDesignatedRequirement`): for a developer-signed app that is "this identifier, this team", so updates keep working; for an ad hoc build it is the code's hash, so every rebuild has to be approved again.
3. From then on check 2 accepts the recorded requirement as well as the allowlist. Turning the switch off removes it.

A third-party source also has to reach the folder. A sandboxed one can't join another team's App Group, so a third-party source must not be sandboxed (or the ecosystem adds a second, open folder for them). That decision is left for when the first third-party source exists.

### What this does not protect against

- A program running as the same user on **Windows or Linux** can pretend to be a source the user has switched on. That is the same boundary every desktop app on those systems lives with. The worst it can do is show wrong song details or ignore commands: consumers never run anything a source sends, and never treat its text as markup.
- Something already able to tamper with the Goob apps themselves (their files or running processes) is past any check they make.

## Messages

UTF-8 JSON, one object per line (`\n`-terminated), at most 1 MiB per line. Every message has a `type`. A **request** also has an `id` chosen by the sender (a string or number, unique on that connection); its answer is a **reply** with `re` set to that id. Messages without an `id` are **events**: nothing answers them.

### Broken input

| Case | What the receiver does |
| --- | --- |
| A line longer than 1 MiB | Closes the connection, without reading the rest of the line. There is no way to find the next message reliably. |
| A line that isn't valid JSON, or isn't an object, or has no `type` | Closes the connection. A peer that sends one is broken, and guessing would hide it. |
| Valid JSON with a missing or wrongly typed field | Replies `invalid` if the message has an `id`; ignores it if it doesn't. The connection stays open. |
| Any message before `hello` has been answered | The source replies `protocol` (with `re` if the message had an `id`) and closes the connection. A source sends nothing before `welcome`. |
| A second `hello` | `protocol` error; the connection stays open with what was agreed first. |
| A reply whose `re` matches nothing waiting | Ignored (it is usually a late reply, below). |

### Waiting for replies

A source answers every request within 5 seconds, except `getArtwork` (10 s) and `playItems` (15 s), which may have to fetch or search. A source that can't finish in that time replies `busy` and doesn't carry the command out later.

A consumer that hasn't had a reply after the time above (plus one second) treats the request as failed and ignores the reply if it still comes. After three timeouts in a row, or no answer to `ping` within 5 s, it closes the connection and reconnects with the usual back-off. A consumer sends `ping` only after 30 s without any message from the source.

Rules for versions to come: fields may be added at any time and unknown fields are ignored. An unknown request type gets the `unsupported` error; an unknown event type is ignored. A change that would break this needs a new `protocol` number, and a source may then accept more than one.

### Opening

Consumer, first message on the connection:

```json
{"type": "hello", "id": 1, "protocols": [1], "consumer": {"id": "dev.goob.bar.media", "name": "GoobBar"}}
```

`protocols` lists every protocol version the consumer can speak. The source picks the highest one it also speaks and names it in `welcome`; from then on both use that version.

Source replies:

```json
{"type": "welcome", "re": 1, "protocol": 1,
 "source": {"id": "dev.goob.music", "name": "GoobMusic", "kind": "library"},
 "capabilities": ["play", "pause", "next", "previous", "seek", "queue", "lyrics", "artwork", "playItems", "shuffle", "repeat"]}
```

If it speaks none of them: `{"type": "error", "re": 1, "code": "protocol", "message": "…", "supported": [1]}`, then it closes the connection.

Then the consumer subscribes to what it wants pushed:

```json
{"type": "subscribe", "id": 2, "topics": ["state", "queue", "lyrics"]}
```

The source replies `{"type": "ok", "re": 2}` and immediately sends the current value of each topic, then a new event each time one changes. `state` is always available; the other topics only when the matching capability is listed (asking for one that isn't gets `unsupported`, and nothing changes).

A later `subscribe` **replaces** the set of topics; it doesn't add to it. Topics newly in the set get their current value at once; topics left out stop. `"topics": []` stops all pushes, and a consumer can still use requests.

### Capabilities

| Capability | Means |
| --- | --- |
| `play`, `pause`, `next`, `previous` | The command works now and in general. A source that can't skip right now (start of the queue) says so with `state.can`, below. |
| `seek` | Seeking within the track. |
| `queue` | The `queue` topic, `getQueue` and `playQueueItem`. |
| `lyrics` | The `lyrics` topic. |
| `artwork` | The `getArtwork` request. |
| `playItems` | "Play these tracks, starting here": what hand-over needs. |
| `shuffle`, `repeat`, `volume` | The setting can be read in `state` and changed by command. |
| `rate` | The playback rate can be changed with `setRate`. (`state.rate` is always there.) |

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
- `rate` is always present (1 for normal speed, also while paused). `shuffle`, `repeat` (`off`, `all`, `one`) and `volume` (0 to 1) appear only with their capability.
- `can`: what the buttons may do right now. A consumer disables buttons from this, not from guesses.
- `lastActive`: when playback last started or the user last acted on this source. A consumer that shows "whatever is playing" follows the source with the newest `lastActive` that is `playing`.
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

- `items` uses the same track shape as `state.track`.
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

Every command gets `{"type": "ok", "re": …}` or an error reply. `ok` means the source has carried the command out (the player has been told). **There is no guarantee about the order of `ok` and the `state` event the command causes**: either may arrive first, and some commands change nothing (pausing what is paused). A consumer shows the result from `state`, not from `ok`; it may show a pressed button meanwhile. Errors look like `{"type": "error", "re": 7, "code": "unsupported", "message": "Seeking isn't possible in this stream"}`, with `code` one of `unsupported`, `invalid`, `notFound`, `stale`, `denied`, `busy`, `protocol`, `internal`. `message` is a short sentence a consumer may show the user.

| Request | Fields | Notes |
| --- | --- | --- |
| `play` | | |
| `pause` | | |
| `togglePlay` | | Play when paused, pause when playing. |
| `next`, `previous` | | `previous` restarts the track when more than 3 s in, as players do. |
| `seek` | `position` (s) | Clamped to the track. |
| `getState` | | Reply: a full `state` message with `re` set. |
| `getQueue` | `offset`, `limit` (at most 200) | Reply: a `queue` message with `re` set, holding that slice of the whole queue (fewer items at the end). |
| `playQueueItem` | `index`, `itemId`, `revision` | Plays the item at `index` in the whole queue. `itemId` must be the item's id there and `revision` the queue revision the consumer saw; if the queue has changed so that `index` no longer holds `itemId`, the source replies `stale` and does nothing, and the consumer refreshes. |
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

The new source finds each item in its own catalogue: by `id` if the id is its own (same server), else by `external` ids, else by title, artist, album and duration. It skips what it can't find.

- **If the start item is found**, playback starts there at `position`.
- **If it isn't**, playback starts at the beginning of the next item after it that was found. If none after it was found, at the nearest found item before it. `position` is then ignored: it belonged to a different song.
- The reply is `ok` with `{"found": 37, "missing": 3, "started": 0}`: `started` is the index, in the request's `items`, of the item that began playing. A consumer that sees `started` ≠ `start` may tell the user ("Couldn't find this song; playing the next one").
- If nothing could be matched: `notFound`, and nothing changes.

The consumer then pauses the old source. The order matters: the music never stops on one side before it has started on the other.

## What each party must do

**A source:**
- creates the folder and files with the permissions above, holds its lock file while it runs, and removes its descriptor and socket on quit;
- runs the trust checks when it accepts a connection, before reading anything;
- sends `state` on every change that matters, coalesced to at most 10 per second, and never ticks the position (a drifting source may resync every 5 to 10 s);
- never sends a `positionAt` in the future, and never sends 0 for a position it doesn't know;
- keeps text within the length caps;
- answers every request it has a capability for, and `unsupported` to the rest;
- never blocks its player on a slow consumer: one that falls more than 64 messages behind is disconnected.

**A consumer:**
- shows only sources the user has switched on, and runs the trust checks;
- never deletes files in the runtime folder;
- computes the position itself, from the last `state`, with the clamping rules, and follows the sound with `outputLatency`;
- treats every text field as plain text, and cuts lengths over the caps before showing them;
- disables controls from `state.can` and the capabilities;
- reconnects quietly; while a source is gone it shows nothing, not an error.

## Open points

- **Signing:** check 2 and the macOS folder need the apps signed with a Developer ID under one team. Until they are, ad hoc builds connect to nothing, exactly as GoobLink's private channel does today. Developing a source therefore means signing development builds with that team's development certificate.
- **The source and consumer allowlists:** the identifiers are fixed when each app is created (GoobMusic, GoobBar, GoobLink, the Spotify and system sources).
- **Windows peer check:** the `SIO_AF_UNIX_GETPEERPID` route above is written from the SDK header and other projects' code; it hasn't been run.
- **Phone side:** GoobLink carries a source's state to the phone over its own link. That link isn't this socket, so how GoobLink maps these messages onto it is part of GoobLink's plan.
- **Several consumers commanding one source** (the Touch Bar and the phone both pressing pause) need no locking: commands are applied in the order they arrive, and every consumer sees the resulting `state`.
