package mediasource

import (
	"math"
	"time"
)

// Sound levels (contract section "Sound levels"): the source computes them only while LevelsWanted, publishes them
// with PublishLevels, and the library does the rest: only subscribers, at most 30 a second, dropped rather than
// queued behind anything, never counted towards the 64-message rule, a final all-zero message when sound stops.

// soundLocked says whether the published state is playing sound.
func (s *Source) soundLocked() bool { return s.haveState && s.state.Playback == Playing }

// LevelsWanted says whether sending levels is worth the work: the source has the `levels` capability, a consumer
// is subscribed to the topic and the published state is playing.
func (s *Source) LevelsWanted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.caps[CapLevels] && s.levelsListening && s.soundLocked() && !s.closed
}

// PublishLevels sends one levels message to the consumers subscribed to `levels`. at is when this sound reaches
// the output (Unix ms; 0 means now); bands holds LevelsMin to LevelsMax values from low to high frequency, each
// clamped to 0–1 here, and the count must be the same every time. It returns whether the message went out: false
// when nobody listens, nothing is playing, the last one was under 1/30 s ago, or bands isn't acceptable. Cheap to
// call and safe from any goroutine; a source can also skip the call when LevelsWanted is false.
func (s *Source) PublishLevels(at int64, bands []float64) bool {
	if len(bands) < LevelsMin || len(bands) > LevelsMax {
		s.levelsProblem("levels need 8 to 64 bands")
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.caps[CapLevels] || !s.levelsListening || !s.soundLocked() {
		return false
	}
	if s.levelsBands != 0 && s.levelsBands != len(bands) {
		s.levelsProblemLocked("the band count of levels changed")
		return false
	}
	if now := time.Now(); now.Sub(s.levelsLast) < levelInterval-levelSlack {
		return false
	}
	if at <= 0 {
		at = NowMs()
	}
	out := make([]float64, len(bands))
	for i, b := range bands {
		out[i] = clamp01(b)
	}
	s.levelsBands = len(bands)
	s.levelsLive = true
	s.sendLevelsLocked(at, out)
	return true
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Min(1, math.Max(0, v))
}

func (s *Source) levelsProblem(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.levelsProblemLocked(msg)
}

func (s *Source) levelsProblemLocked(msg string) {
	if !s.levelsBad {
		s.levelsBad = true
		s.cfg.Logf("%s; those messages are dropped", msg)
	}
}

func (s *Source) sendLevelsLocked(at int64, bands []float64) {
	// levelsLast is the slot this message fills, not the instant it left: a message up to levelSlack early takes the
	// next slot, so a source ticking at 30 a second with ordinary timer jitter loses nothing and the average stays
	// at 30 a second or under.
	now := time.Now()
	if slot := s.levelsLast.Add(levelInterval); slot.After(now) && slot.Sub(now) <= levelSlack {
		s.levelsLast = slot
	} else {
		s.levelsLast = now
	}
	line := encode(map[string]any{"type": "levels", "at": at, "bands": bands})
	for c := range s.conns {
		if c.subscribed("levels") {
			c.sendDroppable(line)
		}
	}
}

// levelsStopLocked sends the final all-zero message after sound stopped, if levels went out since the last one. It
// waits out the 30-a-second spacing when it has to.
func (s *Source) levelsStopLocked() {
	if !s.levelsLive || s.levelsBands == 0 {
		return
	}
	s.levelsLive = false
	zero := func() {
		s.sendLevelsLocked(NowMs(), make([]float64, s.levelsBands))
	}
	wait := levelInterval - time.Since(s.levelsLast)
	if wait <= 0 {
		zero()
		return
	}
	if s.levelsTimer != nil {
		s.levelsTimer.Stop()
	}
	s.levelsTimer = time.AfterFunc(wait, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.closed && !s.soundLocked() && !s.levelsLive {
			zero()
		}
	})
}

// levelsListenersLocked notes whether anyone is subscribed to `levels` and tells Config.LevelsListening when that
// changed.
func (s *Source) levelsListenersLocked() {
	any := false
	for c := range s.conns {
		if c.subscribed("levels") {
			any = true
			break
		}
	}
	if any == s.levelsListening {
		return
	}
	s.levelsListening = any
	if s.cfg.LevelsListening == nil {
		return
	}
	go func() {
		s.lvNotifyMu.Lock() // one call at a time, each with the value as it is then
		defer s.lvNotifyMu.Unlock()
		s.mu.Lock()
		cur := s.levelsListening
		s.mu.Unlock()
		if cur != s.levelsCalled {
			s.levelsCalled = cur
			s.cfg.LevelsListening(cur)
		}
	}()
}
