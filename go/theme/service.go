package theme

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Options for NewService. The zero value is what an app wants: the shared folder, resolving on, this system's inputs.
type Options struct {
	// Dir replaces the shared config folder (Folder). Mostly for tests; apps leave it empty.
	Dir string
	// OnChange is called with the new State whenever it changes: from another app, from this one, or when a seed
	// has been resolved. A Wails app emits it to its windows.
	OnChange func(State)
	// NoResolve makes this app only read: it never finds or writes a seed for "wallpaper" or "system".
	NoResolve bool
	// Inputs replaces this system's accent colour and wallpaper (tests, tools).
	Inputs Inputs
	// Interval between checks of the inputs and of the file (default 2 s). File changes are seen at once through
	// file system events; the check is the safety net for a missed event.
	Interval time.Duration
}

// Service is bound to the frontend (Wails binds Get and Set). It watches the folder and, unless told not to,
// resolves the seed for "wallpaper" and "system".
type Service struct {
	store    *Store
	opts     Options
	mu       sync.Mutex
	last     State
	modTime  time.Time
	size     int64
	extMod   time.Time
	resolved struct{ from, seed string } // the last seed this app found, to skip finding it again
	system   string                      // the system's light or dark preference, where it is read (State.System)
	kick     chan struct{}
	stop     chan struct{}
	done     chan struct{}
	stopOnce sync.Once
}

// NewService reads the file and starts watching it (and resolving). It doesn't fail: with no usable folder, Get
// returns the defaults and Set reports the problem.
func NewService(o Options) *Service {
	if o.Interval <= 0 {
		o.Interval = 2 * time.Second
	}
	if o.Inputs == nil {
		o.Inputs = SystemInputs()
	}
	s := &Service{opts: o, kick: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{})}
	dir := o.Dir
	if dir == "" {
		dir, _ = Folder()
	}
	if dir != "" {
		s.store = &Store{Dir: dir}
		s.last = s.store.State()
		s.modTime, s.size, s.extMod = s.stamps()
	} else {
		s.last = stateOf(file{settings: Defaults(), status: StatusMissing}, nil)
	}
	s.system = s.readSystem()
	s.last.System = s.system
	go s.run()
	return s
}

// Get returns the current state.
func (s *Service) Get() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last
}

// Set changes the shared file (every Goob app follows). Fields left out stay as they are.
func (s *Service) Set(c Change) error {
	if s.store == nil {
		return errors.New("The shared settings folder isn't available")
	}
	var bad error
	_, err := s.store.Update(true, func(st *Settings) bool {
		if bad = c.apply(st); bad != nil {
			return false
		}
		return true
	})
	if bad != nil {
		return bad
	}
	if err != nil {
		return err
	}
	s.refresh()
	s.nudge()
	return nil
}

// Shutdown stops watching. The Service isn't used afterwards.
func Shutdown(s *Service) {
	s.stopOnce.Do(func() { close(s.stop) })
	<-s.done
}

func (s *Service) nudge() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func (s *Service) stamps() (mod time.Time, size int64, ext time.Time) {
	if st, err := os.Stat(s.store.path(FileName)); err == nil {
		mod, size = st.ModTime(), st.Size()
	}
	if st, err := os.Stat(s.store.path(ExternalName)); err == nil {
		ext = st.ModTime()
	}
	return
}

// refresh reads the file and tells OnChange when the state differs from the last one.
func (s *Service) refresh() {
	if s.store == nil {
		return
	}
	st := s.store.State()
	mod, size, ext := s.stamps()
	s.mu.Lock()
	s.modTime, s.size, s.extMod = mod, size, ext
	st.System = s.system
	changed := !reflect.DeepEqual(st, s.last)
	s.last = st
	s.mu.Unlock()
	if changed && s.opts.OnChange != nil {
		s.opts.OnChange(st)
	}
}

func (s *Service) run() {
	defer close(s.done)
	if s.store == nil {
		<-s.stop
		return
	}
	var events <-chan fsnotify.Event
	if err := ensureFolder(s.store.Dir); err == nil {
		if w, err := fsnotify.NewWatcher(); err == nil {
			if w.Add(s.store.Dir) == nil {
				events = w.Events
			}
			defer w.Close()
		}
	}
	tick := time.NewTicker(s.opts.Interval)
	defer tick.Stop()
	// File events come in bursts (a write is a create, a write and a rename); they are handled together.
	var settle <-chan time.Time
	s.maintain()
	for {
		select {
		case <-s.stop:
			return
		case e, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			if n := filepath.Base(e.Name); n == FileName || n == ExternalName {
				if settle == nil {
					settle = time.After(15 * time.Millisecond)
				}
			}
		case <-settle:
			settle = nil
			s.refresh()
			s.maintain()
		case <-s.kick:
			s.maintain()
		case <-tick.C:
			mod, size, ext := s.stamps()
			s.mu.Lock()
			same := mod.Equal(s.modTime) && size == s.size && ext.Equal(s.extMod)
			s.mu.Unlock()
			if !same {
				s.refresh()
			}
			s.maintain()
		}
	}
}

// maintain is what the service does on every change and tick: resolve the seed, then repair `derived`, and follow
// the system's light or dark preference where it is read.
func (s *Service) maintain() {
	s.resolve()
	s.repairDerived()
	s.followSystem()
}

// readSystem asks the inputs for the system's light or dark preference, if they can tell.
func (s *Service) readSystem() string {
	if a, ok := s.opts.Inputs.(AppearanceInput); ok {
		if v := a.Appearance(); v == AppearanceDark || v == AppearanceLight {
			return v
		}
	}
	return ""
}

// followSystem tells OnChange when the system's light or dark preference has changed.
func (s *Service) followSystem() {
	v := s.readSystem()
	s.mu.Lock()
	if v == s.system {
		s.mu.Unlock()
		return
	}
	s.system = v
	s.last.System = v
	st := s.last
	s.mu.Unlock()
	if s.opts.OnChange != nil {
		s.opts.OnChange(st)
	}
}

// repairDerived writes a missing or stale `derived` block when a seed is in force (under the lock, and only if it
// is still missing when the lock is held). Not for apps that only read (NoResolve).
func (s *Service) repairDerived() {
	if s.opts.NoResolve || s.store == nil || !s.store.derivedNeedsRepair() {
		return
	}
	if written, err := s.store.Update(false, func(*Settings) bool { return false }); err == nil && written {
		s.refresh()
	}
}

// resolve finds and writes the seed for "wallpaper" and "system" when its input has changed
// (contracts/theme.md, "Resolving the seed").
func (s *Service) resolve() {
	if s.opts.NoResolve || s.store == nil {
		return
	}
	cur, status := s.store.Load()
	if status == StatusBroken || status == StatusNewer {
		return
	}
	if cur.Source != SourceWallpaper && cur.Source != SourceSystem {
		return
	}
	from, find := resolveInput(s.opts.Inputs, cur.Source)
	if from == "" || cur.SeedFrom == from {
		return // up to date: found by this app or another one
	}
	seed := s.resolved.seed
	if s.resolved.from != from {
		seed = find()
		s.resolved.from, s.resolved.seed = from, seed
	}
	written, err := s.store.Update(false, func(st *Settings) bool {
		if st.Source != cur.Source || (st.SeedFrom == from && st.Seed == seed) {
			return false
		}
		st.Seed, st.SeedFrom = seed, from
		return true
	})
	if err == nil && written {
		s.refresh()
	}
}
