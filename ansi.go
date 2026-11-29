package godailylog

import (
	"io"
	"regexp"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)

type ansiWriter struct{ dst io.Writer }

func (w *ansiWriter) Write(p []byte) (int, error) {
	clean := ansiPattern.ReplaceAll(p, nil)
	n, err := w.dst.Write(clean)
	if err != nil {
		return 0, err
	}
	if n != len(clean) {
		return 0, io.ErrShortWrite
	}
	return len(p), nil
}
