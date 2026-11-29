// Package godailylog provides daily log rotation, compression of old logs, and standard logging output.
package godailylog

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

var safePrefix = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Fields is a set of structured key-value pairs appended to a log entry.
type Fields map[string]any

// ContextExtractor extracts structured fields from a context.Context.
type ContextExtractor func(ctx context.Context) map[string]any

// ContextLogger is an alias for Logger for backward compatibility.
type ContextLogger = Logger

// Options configures log output and behavior.
type Options struct {
	Dir              string           // Absolute path to the log directory.
	Prefix           string           // Prefix for log file names.
	CompressOld      bool             // Whether to compress old logs.
	Console          io.Writer        // Optional synchronous console output.
	Flags            int              // Flags passed to log.Logger, such as log.LstdFlags | log.Lshortfile.
	OnError          func(error)      // Error callback.
	MinLevel         Level            // Minimum level to write; defaults to LevelDebug.
	ContextExtractor ContextExtractor // Optional global context field extractor.
}

// Logger wraps the standard Go logger and a daily rotating writer.
type Logger struct {
	standard  *log.Logger
	writer    *dailyWriter
	dir       string
	minLevel  Level
	extractor ContextExtractor
	ctx       context.Context
	fields    Fields
}

// New creates a daily rotating logger; Dir must be an absolute path.
func New(options Options) (*Logger, error) {
	if !filepath.IsAbs(options.Dir) {
		return nil, errors.New("log directory must be an absolute path")
	}
	if !safePrefix.MatchString(options.Prefix) {
		return nil, errors.New("log prefix may contain only letters, digits, underscores, and hyphens")
	}
	dir := filepath.Clean(options.Dir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}
	writer := &dailyWriter{dir: dir, prefix: options.Prefix, compress: options.CompressOld, onError: options.OnError, now: time.Now}
	if err := writer.rotate(writer.now()); err != nil {
		return nil, err
	}
	if options.CompressOld {
		writer.mu.Lock()
		writer.cleanup(writer.currentPath)
		writer.flushReports(false)
	}
	output := io.Writer(&ansiWriter{dst: writer})
	if options.Console != nil {
		output = io.MultiWriter(output, options.Console)
	}

	logger := &Logger{
		standard:  log.New(output, "", options.Flags),
		writer:    writer,
		dir:       dir,
		minLevel:  options.MinLevel,
		extractor: options.ContextExtractor,
	}
	return logger, nil
}

// Dir returns the log directory.
func (l *Logger) Dir() string { return l.dir }

// Close closes the log file.
func (l *Logger) Close() error { return l.writer.Close() }

// WithContext returns a copy of Logger with the given context.
func (l *Logger) WithContext(ctx context.Context) *Logger {
	clone := *l
	clone.ctx = ctx
	return &clone
}

// With returns a concurrency-safe copy of Logger with additional structured fields.
func (l *Logger) With(fields Fields) *Logger {
	clone := *l
	if len(fields) == 0 {
		return &clone
	}
	merged := make(Fields, len(l.fields)+len(fields))
	for k, v := range l.fields {
		merged[k] = v
	}
	for k, v := range fields {
		merged[k] = v
	}
	clone.fields = merged
	return &clone
}

// Print writes a message at INFO level.
func (l *Logger) Print(v ...any) {
	_ = l.output(3, LevelInfo, nil, fmt.Sprint(v...))
}

// Printf writes a formatted message at INFO level.
func (l *Logger) Printf(format string, v ...any) {
	_ = l.output(3, LevelInfo, nil, fmt.Sprintf(format, v...))
}

// Println writes a line at INFO level.
func (l *Logger) Println(v ...any) {
	_ = l.output(3, LevelInfo, nil, strings.TrimSuffix(fmt.Sprintln(v...), "\n"))
}

// Fatal writes an ERROR message and exits with code 1.
func (l *Logger) Fatal(v ...any) {
	_ = l.output(3, LevelError, nil, fmt.Sprint(v...))
	os.Exit(1)
}

// Fatalf writes a formatted ERROR message and exits with code 1.
func (l *Logger) Fatalf(format string, v ...any) {
	_ = l.output(3, LevelError, nil, fmt.Sprintf(format, v...))
	os.Exit(1)
}

// Fatalln writes an ERROR line and exits with code 1.
func (l *Logger) Fatalln(v ...any) {
	_ = l.output(3, LevelError, nil, strings.TrimSuffix(fmt.Sprintln(v...), "\n"))
	os.Exit(1)
}

// Panic writes an ERROR message and panics.
func (l *Logger) Panic(v ...any) {
	msg := fmt.Sprint(v...)
	_ = l.output(3, LevelError, nil, msg)
	panic(msg)
}

// Panicf writes a formatted ERROR message and panics.
func (l *Logger) Panicf(format string, v ...any) {
	msg := fmt.Sprintf(format, v...)
	_ = l.output(3, LevelError, nil, msg)
	panic(msg)
}

// Panicln writes an ERROR line and panics.
func (l *Logger) Panicln(v ...any) {
	msg := strings.TrimSuffix(fmt.Sprintln(v...), "\n")
	_ = l.output(3, LevelError, nil, msg)
	panic(msg)
}

// Output is compatible with the standard logger's Output method.
func (l *Logger) Output(calldepth int, s string) error {
	return l.output(calldepth+1, LevelInfo, nil, s)
}

// Debug writes a DEBUG log entry with optional structured fields.
func (l *Logger) Debug(msg string, fields ...Fields) {
	_ = l.output(3, LevelDebug, nil, msg, fields...)
}

// Debugf writes a formatted DEBUG log entry.
func (l *Logger) Debugf(format string, v ...any) {
	_ = l.output(3, LevelDebug, nil, fmt.Sprintf(format, v...))
}

// DebugContext writes a DEBUG log entry with a context.
func (l *Logger) DebugContext(ctx context.Context, msg string, fields ...Fields) {
	_ = l.output(3, LevelDebug, ctx, msg, fields...)
}

// Info writes an INFO log entry with optional structured fields.
func (l *Logger) Info(msg string, fields ...Fields) {
	_ = l.output(3, LevelInfo, nil, msg, fields...)
}

// Infof writes a formatted INFO log entry.
func (l *Logger) Infof(format string, v ...any) {
	_ = l.output(3, LevelInfo, nil, fmt.Sprintf(format, v...))
}

// InfoContext writes an INFO log entry with a context.
func (l *Logger) InfoContext(ctx context.Context, msg string, fields ...Fields) {
	_ = l.output(3, LevelInfo, ctx, msg, fields...)
}

// Warn writes a WARN log entry with optional structured fields.
func (l *Logger) Warn(msg string, fields ...Fields) {
	_ = l.output(3, LevelWarn, nil, msg, fields...)
}

// Warnf writes a formatted WARN log entry.
func (l *Logger) Warnf(format string, v ...any) {
	_ = l.output(3, LevelWarn, nil, fmt.Sprintf(format, v...))
}

// WarnContext writes a WARN log entry with a context.
func (l *Logger) WarnContext(ctx context.Context, msg string, fields ...Fields) {
	_ = l.output(3, LevelWarn, ctx, msg, fields...)
}

// Error writes an ERROR log entry with optional structured fields.
func (l *Logger) Error(msg string, fields ...Fields) {
	_ = l.output(3, LevelError, nil, msg, fields...)
}

// Errorf writes a formatted ERROR log entry.
func (l *Logger) Errorf(format string, v ...any) {
	_ = l.output(3, LevelError, nil, fmt.Sprintf(format, v...))
}

// ErrorContext writes an ERROR log entry with a context.
func (l *Logger) ErrorContext(ctx context.Context, msg string, fields ...Fields) {
	_ = l.output(3, LevelError, ctx, msg, fields...)
}
