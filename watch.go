package main

import (
	"errors"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"time"
)

func itoa(n int) string { return strconv.Itoa(n) }

// Reasons there is no picture to read.
var (
	errNoGame     = errors.New("closed")     // DayZ is not open
	errBackground = errors.New("background") // DayZ is open behind another window
	errBlack      = errors.New("black")      // Windows returns an empty picture
)

// Watcher reads signs from the DayZ window while it is switched on.
// Pictures are only held in memory and dropped after each look.
type Watcher struct {
	grab  func() (*picture, error)
	mu    sync.Mutex
	on    bool
	state string
	fix   *Fix
	wake  chan struct{}
}

type WatchStatus struct {
	On    bool   `json:"on"`
	State string `json:"state"` // off, starting, watching, closed, background, black or an error
	Fix   *Fix   `json:"fix"`
}

func newWatcher(grab func() (*picture, error)) *Watcher {
	return &Watcher{grab: grab, state: "off", wake: make(chan struct{}, 1)}
}

func (w *Watcher) Status() WatchStatus {
	w.mu.Lock()
	defer w.mu.Unlock()
	return WatchStatus{w.on, w.state, w.fix}
}

func (w *Watcher) Set(on bool) {
	w.mu.Lock()
	if on != w.on {
		w.on, w.state = on, "off"
		if on {
			w.state = "starting"
		}
	}
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Watcher) set(state string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.on {
		w.state = state
	}
	return w.on
}

// Run looks about every two seconds, on one low-priority thread so the game comes first.
func (w *Watcher) Run() {
	runtime.LockOSThread()
	quietThread()
	var s *spotter
	for {
		if !w.Status().On {
			<-w.wake
			continue
		}
		if s == nil {
			var err error
			if s, err = newSpotter(); err != nil {
				w.set("Could not start the sign reader: " + err.Error())
				s = nil
				<-w.wake
				continue
			}
		}
		began := time.Now()
		p, err := w.grab()
		if err == nil {
			w.set("watching")
			var f *Fix
			if f, err = s.look(p, began); f != nil {
				w.mu.Lock()
				if w.on {
					w.fix = f
				}
				w.mu.Unlock()
			}
		}
		if err != nil {
			w.set(err.Error())
		}
		select {
		case <-w.wake:
		case <-time.After(max(2*time.Second-time.Since(began), 700*time.Millisecond)):
		}
	}
}

// spotter turns a run of frames into fixes.
type spotter struct {
	r       *reader
	a       *atlas
	pending *Fix // seen once, waiting for a second look
	last    *Fix
}

func newSpotter() (*spotter, error) {
	a, err := loadAtlas()
	if err != nil {
		return nil, err
	}
	r, err := newReader()
	return &spotter{r: r, a: a}, err
}

const maxReads = 10 // per frame

// read finds and reads the likely signs in one frame.
func (s *spotter) read(p *picture) (*Fix, error) {
	type job struct {
		n     int
		kind  string
		g     gray
		score int
	}
	p = brighten(p)
	var jobs []job
	for i, n := range findPanels(p) {
		for v, g := range straighten(p, n) {
			letters, specks := textLike(g)
			switch {
			case n.kind == "blue" && (specks <= 12 || letters >= 6 && specks <= 15*letters):
				jobs = append(jobs, job{i, n.kind, g, 100 - 50*v + letters}) // the first cleaned version usually reads best
			case n.kind != "blue" && letters >= 3 && specks <= 8*letters && specks < 60:
				jobs = append(jobs, job{i, n.kind, g, 4*letters - specks})
			}
		}
	}
	slices.SortStableFunc(jobs, func(a, b job) int { return b.score - a.score })
	var kinds []string
	var text [][]string
	for _, j := range jobs[:min(len(jobs), maxReads)] {
		l, err := s.r.lines(j.g)
		if err != nil {
			return nil, errors.New("The sign reader had a problem: " + err.Error())
		}
		kinds, text = append(kinds, j.kind), append(text, l)
	}
	return s.a.locate(kinds, text), nil
}

// look returns a fix when it is new, or seen again after half a minute.
func (s *spotter) look(p *picture, now time.Time) (*Fix, error) {
	f, err := s.read(p)
	if f == nil || err != nil {
		return nil, err
	}
	f.At = now.UnixMilli()
	same := func(o *Fix, within time.Duration) bool {
		return o != nil && o.X == f.X && o.Z == f.Z && o.Sign == f.Sign && f.At-o.At < within.Milliseconds()
	}
	if !f.sure && !same(s.pending, 15*time.Second) && !same(s.last, 10*time.Minute) {
		s.pending = f
		return nil, nil
	}
	s.pending = nil
	if same(s.last, 30*time.Second) {
		return nil, nil
	}
	s.last = f
	return f, nil
}
