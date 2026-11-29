package godailylog

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type dailyWriter struct {
	mu          sync.Mutex
	file        *os.File
	date        string
	currentPath string
	dir         string
	prefix      string
	compress    bool
	onError     func(error)
	now         func() time.Time
	closed      bool
	errors      []error
}

func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.flushReports(true)
	if w.closed {
		return 0, os.ErrClosed
	}
	now := w.now()
	today := now.Format(dateLayout)
	if today != w.date {
		if err := w.rotate(now); err != nil {
			return 0, err
		}
		if w.compress {
			w.cleanup(w.currentPath)
		}
	}
	n, err := w.file.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	if err != nil {
		w.report(fmt.Errorf("write log file %s: %w", w.currentPath, err))
	}
	return n, err
}

func (w *dailyWriter) Close() error {
	w.mu.Lock()
	defer w.flushReports(false)
	if w.closed {
		return nil
	}
	w.closed = true
	return w.file.Close()
}

// rotate is called only during initialization or while holding w.mu.
func (w *dailyWriter) rotate(now time.Time) error {
	date := now.Format(dateLayout)
	path := filepath.Join(w.dir, w.prefix+date+".log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	if err != nil {
		openErr := fmt.Errorf("open log file: %w", err)
		w.report(openErr)
		return openErr
	}
	previous := w.file
	w.file = file
	w.date = date
	w.currentPath = path
	if previous != nil {
		if err := previous.Close(); err != nil {
			w.report(fmt.Errorf("close previous log file: %w", err))
		}
	}
	return nil
}

func (w *dailyWriter) report(err error) {
	w.errors = append(w.errors, err)
}

// flushReports releases w.mu before invoking application callbacks. Write must
// dispatch asynchronously because log.Logger also holds its own lock during Write.
func (w *dailyWriter) flushReports(async bool) {
	errs := w.errors
	w.errors = nil
	w.mu.Unlock()
	if w.onError != nil && len(errs) > 0 {
		notify := func() {
			for _, err := range errs {
				w.onError(err)
			}
		}
		if async {
			go notify()
		} else {
			notify()
		}
	}
}
