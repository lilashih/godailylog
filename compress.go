package godailylog

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (w *dailyWriter) cleanup(current string) {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		w.report(fmt.Errorf("read log directory: %w", err))
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !isLogFile(entry.Name(), w.prefix) {
			continue
		}
		date := strings.TrimSuffix(strings.TrimPrefix(entry.Name(), w.prefix), ".log")
		if date >= w.date {
			continue
		}
		path := filepath.Join(w.dir, entry.Name())
		if path == current {
			continue
		}
		if err := compressFile(path); err != nil {
			w.report(fmt.Errorf("compress log %s: %w", path, err))
		}
	}
}

func isLogFile(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".log") {
		return false
	}
	date := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".log")
	_, err := time.Parse(dateLayout, date)
	return err == nil
}

func compressFile(path string) (err error) {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	destination := path + ".gz"
	if _, err := os.Stat(destination); err == nil {
		return fmt.Errorf("compressed log already exists; original log preserved: %s", destination)
	} else if !os.IsNotExist(err) {
		return err
	}
	dst, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	success := false
	defer func() {
		_ = dst.Close()
		if !success {
			_ = os.Remove(destination)
		}
	}()
	gz := gzip.NewWriter(dst)
	gz.Name = filepath.Base(path)
	gz.ModTime = info.ModTime()
	if _, err = io.Copy(gz, src); err != nil {
		_ = gz.Close()
		return err
	}
	if err = gz.Close(); err != nil {
		return err
	}
	if err = dst.Close(); err != nil {
		return err
	}
	if err = src.Close(); err != nil {
		return err
	}
	if err = os.Chtimes(destination, info.ModTime(), info.ModTime()); err != nil {
		return err
	}
	if err = os.Remove(path); err != nil {
		return err
	}
	success = true
	return nil
}
