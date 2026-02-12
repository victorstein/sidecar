package beadsmonitor

import (
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

const watchDebounce = 200 * time.Millisecond

// Watcher monitors the .beads/ directory for changes.
type Watcher struct {
	watcher *fsnotify.Watcher
	events  chan struct{}
	done    chan struct{}
	once    sync.Once
}

// NewWatcher creates a watcher on the .beads/ directory inside workDir.
func NewWatcher(workDir string) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	beadsDir := filepath.Join(workDir, ".beads")
	if err := fw.Add(beadsDir); err != nil {
		fw.Close()
		return nil, err
	}

	w := &Watcher{
		watcher: fw,
		events:  make(chan struct{}, 1),
		done:    make(chan struct{}),
	}

	go w.loop()
	return w, nil
}

// Events returns a channel that fires when .beads/ changes.
// Events are debounced — at most one event per watchDebounce period.
func (w *Watcher) Events() <-chan struct{} {
	return w.events
}

// Stop stops the watcher.
func (w *Watcher) Stop() {
	w.once.Do(func() {
		close(w.done)
		w.watcher.Close()
	})
}

func (w *Watcher) loop() {
	var timer *time.Timer
	for {
		select {
		case <-w.done:
			if timer != nil {
				timer.Stop()
			}
			return

		case _, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			// Debounce: reset timer on each event
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(watchDebounce, func() {
				select {
				case w.events <- struct{}{}:
				default:
					// Drop if channel already has a pending event
				}
			})

		case _, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			// Ignore watcher errors silently
		}
	}
}
