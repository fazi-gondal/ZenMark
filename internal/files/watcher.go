// Package files — external file change detection.
package files

import (
	"os"
	"sync"
	"time"
)

// Watcher polls a set of paths and reports when mtime changes.
// Phase 2 uses polling so we stay dependency-free (no fsnotify required).
type Watcher struct {
	mu       sync.Mutex
	interval time.Duration
	entries  map[string]time.Time
	onChange func(path string)
	stop     chan struct{}
	running  bool
}

// NewWatcher creates a poller. Call Start after setting OnChange.
func NewWatcher(interval time.Duration) *Watcher {
	if interval < time.Second {
		interval = 2 * time.Second
	}
	return &Watcher{
		interval: interval,
		entries:  make(map[string]time.Time),
		stop:     make(chan struct{}),
	}
}

// OnChange sets the callback invoked on the poller goroutine when a file changes.
func (w *Watcher) OnChange(fn func(path string)) {
	w.mu.Lock()
	w.onChange = fn
	w.mu.Unlock()
}

// Watch adds or refreshes a path's baseline mtime.
func (w *Watcher) Watch(path string) {
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	w.mu.Lock()
	w.entries[path] = info.ModTime()
	w.mu.Unlock()
}

// Unwatch stops watching a path.
func (w *Watcher) Unwatch(path string) {
	w.mu.Lock()
	delete(w.entries, path)
	w.mu.Unlock()
}

// Start begins polling. Safe to call once.
func (w *Watcher) Start() {
	w.mu.Lock()
	if w.running {
		w.mu.Unlock()
		return
	}
	w.running = true
	w.mu.Unlock()
	go w.loop()
}

// Stop ends polling.
func (w *Watcher) Stop() {
	w.mu.Lock()
	if !w.running {
		w.mu.Unlock()
		return
	}
	w.running = false
	w.mu.Unlock()
	select {
	case w.stop <- struct{}{}:
	default:
	}
}

func (w *Watcher) loop() {
	t := time.NewTicker(w.interval)
	defer t.Stop()
	for {
		select {
		case <-w.stop:
			return
		case <-t.C:
			w.poll()
		}
	}
}

func (w *Watcher) poll() {
	w.mu.Lock()
	paths := make([]string, 0, len(w.entries))
	for p := range w.entries {
		paths = append(paths, p)
	}
	cb := w.onChange
	w.mu.Unlock()
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		mt := info.ModTime()
		w.mu.Lock()
		prev, ok := w.entries[path]
		if ok && mt.After(prev) {
			w.entries[path] = mt
			w.mu.Unlock()
			if cb != nil {
				cb(path)
			}
			continue
		}
		if ok {
			w.entries[path] = mt
		}
		w.mu.Unlock()
	}
}
