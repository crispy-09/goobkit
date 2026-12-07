package mediasource

import (
	"encoding/json"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Capabilities (welcome `capabilities`).
const (
	CapPlay      = "play"
	CapPause     = "pause"
	CapNext      = "next"
	CapPrevious  = "previous"
	CapSeek      = "seek"
	CapQueue     = "queue"
	CapLyrics    = "lyrics"
	CapArtwork   = "artwork"
	CapPlayItems = "playItems"
	CapShuffle   = "shuffle"
	CapRepeat    = "repeat"
	CapVolume    = "volume"
	CapRate      = "rate"
	CapLike      = "like"      // state.track.liked and setLiked
	CapQueueEdit = "queueEdit" // moveQueueItem, removeQueueItem, clearQueue (needs CapQueue too)
	CapLevels    = "levels"    // the `levels` topic
	CapShow      = "show"      // `show`: the source's own window comes to the front
	CapDevices   = "devices"   // the source shows the devices consumers offer, and may send them `move`
)

// Where a `move` event sends the music.
const (
	MoveToDevice = "device" // what this source plays goes to the device
	MoveToSource = "source" // what the device plays comes to this source
)

// Error codes.
const (
	CodeUnsupported = "unsupported"
	CodeInvalid     = "invalid"
	CodeNotFound    = "notFound"
	CodeStale       = "stale"
	CodeDenied      = "denied"
	CodeBusy        = "busy"
	CodeProtocol    = "protocol"
	CodeInternal    = "internal"
)

// Playback values.
const (
	Playing   = "playing"
	Paused    = "paused"
	Stopped   = "stopped"
	Buffering = "buffering"
)

// Limits from the contract.
const (
	MaxLine       = 1 << 20 // bytes per message line
	MaxDescriptor = 64 << 10
	// MaxConnections is how many connections a source keeps open at once; more are closed at once.
	MaxConnections = 16
	// HelloWithin: a connection that hasn't sent hello by then is closed.
	HelloWithin       = 5 * time.Second
	MaxBehind         = 64  // messages a consumer may fall behind before it is disconnected
	MaxQueueWindow    = 200 // items in a pushed queue window or a getQueue page
	WindowBefore      = 50  // items before `current` in the pushed window
	MaxLyricLines     = 1000
	MaxArtworkBytes   = 512 << 10
	MaxPlayItems      = 200
	MaxDevices        = 8                      // devices in one consumer's `devices` request
	StateInterval     = 100 * time.Millisecond // at most 10 states a second
	LevelsMin         = 8                      // bands in a levels message: 8 to 64
	LevelsMax         = 64
	LevelsPerSecond   = 30 // at most this many levels messages a second
	capID             = 128
	capText           = 300
	capName           = 100
	defaultReplyLimit = 5 * time.Second
)

// Error is a reply error. Handlers return one to choose the code; any other error becomes `internal`.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// Errorf makes an *Error.
func Errorf(code, message string) *Error { return &Error{Code: code, Message: message} }

// ArtworkRef names a track's artwork.
type ArtworkRef struct {
	ID   string `json:"id"`
	Mime string `json:"mime,omitempty"`
}

// Track is the contract's track shape (state.track, queue items).
type Track struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Artist      string            `json:"artist,omitempty"`
	Album       string            `json:"album,omitempty"`
	AlbumArtist string            `json:"albumArtist,omitempty"`
	Duration    *float64          `json:"duration"` // nil: a live stream
	TrackNumber int               `json:"trackNumber,omitempty"`
	DiscNumber  int               `json:"discNumber,omitempty"`
	Year        int               `json:"year,omitempty"`
	Artwork     *ArtworkRef       `json:"artwork,omitempty"`
	External    map[string]string `json:"external,omitempty"`
	// Liked is the `like` capability's state: nil when unknown (and always left out by a source without the
	// capability). Only state.track carries it meaningfully; queue items may.
	Liked *bool `json:"liked,omitempty"`
}

// Can says what the buttons may do right now.
type Can struct {
	Play     bool `json:"play"`
	Pause    bool `json:"pause"`
	Next     bool `json:"next"`
	Previous bool `json:"previous"`
	Seek     bool `json:"seek"`
}

// State is the `state` event (and the getState reply). Position rules: Position is where the player was at
// PositionAt (Unix ms); the consumer runs the clock. Never send PositionAt in the future (Publish clamps it).
type State struct {
	Playback       string   `json:"playback"`
	Track          *Track   `json:"track"`
	Position       float64  `json:"position"`
	PositionAt     int64    `json:"positionAt"`
	PositionCoarse bool     `json:"positionCoarse"`
	OutputLatency  *float64 `json:"outputLatency,omitempty"`
	Rate           float64  `json:"rate"`
	Shuffle        *bool    `json:"shuffle,omitempty"`
	Repeat         string   `json:"repeat,omitempty"`
	Volume         *float64 `json:"volume,omitempty"`
	Can            Can      `json:"can"`
	LastActive     int64    `json:"lastActive"`
}

// Word is a timed word of a lyric line.
type Word struct {
	T    float64  `json:"t"`
	End  *float64 `json:"end,omitempty"`
	Text string   `json:"text"`
}

// LyricLine is one line. For unsynced lyrics only Text is sent.
type LyricLine struct {
	T     float64  `json:"t"`
	End   *float64 `json:"end,omitempty"`
	Text  string   `json:"text"`
	Words []Word   `json:"words,omitempty"`
}

// Lyrics is the `lyrics` event for the current track.
type Lyrics struct {
	TrackID string      `json:"trackId"`
	Synced  bool        `json:"synced"`
	Lines   []LyricLine `json:"lines"`
	Credit  string      `json:"credit,omitempty"`
}

// QueueSnapshot is the whole queue as the source will play it. Current is the index playing, or nil.
// Revision must grow on every change to the items or their order.
type QueueSnapshot struct {
	Revision int64
	Current  *int
	Items    []Track
}

// Artwork is a getArtwork reply's content.
type Artwork struct {
	Mime   string
	Width  int
	Height int
	Data   []byte // at most MaxArtworkBytes
}

// NowMs is the contract's clock: Unix time in milliseconds.
func NowMs() int64 { return time.Now().UnixMilli() }

// Cut shortens s to at most n UTF-8 bytes at a character boundary, makes it valid UTF-8 and replaces control
// characters with spaces (the contract's length caps).
func Cut(s string, n int) string {
	s = strings.ToValidUTF8(s, "�")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	if len(s) <= n {
		return s
	}
	i := n
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	return s[:i]
}

func finite(f float64) float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

func finitePtr(f *float64) *float64 {
	if f == nil {
		return nil
	}
	v := finite(*f)
	return &v
}

// clean returns a copy of t within the contract's caps.
func (t Track) clean() Track {
	c := t
	c.ID = Cut(t.ID, capID)
	c.Title = Cut(t.Title, capText)
	c.Artist = Cut(t.Artist, capText)
	c.Album = Cut(t.Album, capText)
	c.AlbumArtist = Cut(t.AlbumArtist, capText)
	if t.Duration != nil {
		d := math.Max(0, finite(*t.Duration))
		c.Duration = &d
	}
	if t.Artwork != nil {
		a := ArtworkRef{ID: Cut(t.Artwork.ID, capID), Mime: Cut(t.Artwork.Mime, capName)}
		c.Artwork = &a
	}
	if len(t.External) > 0 {
		c.External = make(map[string]string, len(t.External))
		for k, v := range t.External {
			c.External[Cut(k, capName)] = Cut(v, capID)
		}
	}
	return c
}

// clean returns a copy of s within the caps, with a position inside the track and positionAt not after now.
func (s State) clean(now int64) State {
	c := s
	if c.Track != nil {
		t := c.Track.clean()
		c.Track = &t
	}
	switch c.Playback {
	case Playing, Paused, Stopped, Buffering:
	default:
		c.Playback = Stopped
	}
	if c.Playback == Stopped {
		c.Track = nil
	}
	c.Position = math.Max(0, finite(c.Position))
	if c.Track != nil && c.Track.Duration != nil && c.Position > *c.Track.Duration {
		c.Position = *c.Track.Duration
	}
	if c.PositionAt > now || c.PositionAt <= 0 {
		c.PositionAt = now
	}
	c.Rate = finite(c.Rate)
	if c.Rate == 0 {
		c.Rate = 1
	}
	c.OutputLatency = finitePtr(c.OutputLatency)
	c.Volume = finitePtr(c.Volume)
	if c.Volume != nil {
		v := math.Min(1, math.Max(0, *c.Volume))
		c.Volume = &v
	}
	if c.LastActive > now {
		c.LastActive = now
	}
	return c
}

// clean returns lyrics within the caps: at most 1000 lines, text cut to 300 bytes, words kept only where they
// still add up to the line's text; if the message would pass 1 MiB, words are left out altogether.
func (l Lyrics) clean() Lyrics {
	c := Lyrics{TrackID: Cut(l.TrackID, capID), Synced: l.Synced, Credit: Cut(l.Credit, capName)}
	lines := l.Lines
	if len(lines) > MaxLyricLines {
		lines = lines[:MaxLyricLines]
	}
	c.Lines = make([]LyricLine, 0, len(lines))
	for _, ln := range lines {
		o := LyricLine{Text: Cut(ln.Text, capText)}
		if l.Synced {
			o.T = math.Max(0, finite(ln.T))
			o.End = finitePtr(ln.End)
			if len(ln.Words) > 0 {
				var b strings.Builder
				words := make([]Word, len(ln.Words))
				for i, w := range ln.Words {
					words[i] = Word{T: math.Max(0, finite(w.T)), End: finitePtr(w.End), Text: Cut(w.Text, capText)}
					b.WriteString(words[i].Text)
				}
				if b.String() == o.Text {
					o.Words = words
					o.T = words[0].T // a line with words starts with its first word
				}
			}
		}
		c.Lines = append(c.Lines, o)
	}
	if data, err := json.Marshal(c.event()); err == nil && len(data) >= MaxLine {
		for i := range c.Lines {
			c.Lines[i].Words = nil
		}
	}
	return c
}

func (l Lyrics) event() map[string]any {
	lines := l.Lines
	if lines == nil {
		lines = []LyricLine{}
	}
	if !l.Synced {
		plain := make([]map[string]string, len(lines))
		for i, ln := range lines {
			plain[i] = map[string]string{"text": ln.Text}
		}
		m := map[string]any{"type": "lyrics", "trackId": l.TrackID, "synced": false, "lines": plain}
		if l.Credit != "" {
			m["credit"] = l.Credit
		}
		return m
	}
	m := map[string]any{"type": "lyrics", "trackId": l.TrackID, "synced": true, "lines": lines}
	if l.Credit != "" {
		m["credit"] = l.Credit
	}
	return m
}

// window returns the pushed queue window's offset and length: the whole queue up to 200 items, else 200 starting
// up to 50 before current (from 0 when nothing plays).
func window(total int, current *int) (offset, n int) {
	if total <= MaxQueueWindow {
		return 0, total
	}
	if current != nil {
		offset = *current - WindowBefore
	}
	offset = max(0, min(offset, total-MaxQueueWindow))
	return offset, MaxQueueWindow
}

// page builds a queue message for items[offset:offset+limit] of q.
func (q *QueueSnapshot) page(offset, limit int) map[string]any {
	total := len(q.Items)
	offset = max(0, min(offset, total))
	end := min(total, offset+max(0, min(limit, MaxQueueWindow)))
	items := q.Items[offset:end]
	if items == nil {
		items = []Track{}
	}
	var cur any
	if q.Current != nil && *q.Current >= 0 && *q.Current < total {
		cur = *q.Current
	}
	return map[string]any{"type": "queue", "revision": q.Revision, "total": total, "offset": offset,
		"current": cur, "items": items}
}

func (q *QueueSnapshot) windowEvent() map[string]any {
	off, n := window(len(q.Items), q.Current)
	return q.page(off, n)
}
