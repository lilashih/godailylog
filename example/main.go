package main

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/lilashih/godailylog"
)

type contextKey string

const requestIDKey contextKey = "requestID"

func main() {
	directory, err := filepath.Abs("logs")
	if err != nil {
		log.Fatal(err)
	}

	app, err := newLogger(directory, "app-", nil, log.LstdFlags|log.Lshortfile)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	console, err := newLogger(directory, "console-", os.Stdout, log.LstdFlags)
	if err != nil {
		log.Fatal(err)
	}
	defer console.Close()

	app.Print("application started")
	app.Printf("log directory: %s", app.Dir())
	console.Print("console started")

	// app writes only to a file; console also writes to standard output.
	app.Debug("loading configuration")
	app.Info("application started", godailylog.Fields{"version": "1.0"})
	app.Warnf("%d jobs remain in the queue", 3)
	app.Error("example error", godailylog.Fields{"retryable": true})

	// Combine fields for one call with fields bound by With without changing app.
	orderLog := app.With(godailylog.Fields{"module": "orders"})
	orderLog.Infof("order %s created", "ORD-001")
	orderLog.Info("payment succeeded", godailylog.Fields{"orderId": "ORD-001", "amount": 599})
	app.Info("health check")

	// ContextExtractor adds requestId from the request context.
	ctx := context.WithValue(context.Background(), requestIDKey, "req-123")
	requestLog := app.WithContext(ctx)
	requestLog.Info("processing request")
	app.InfoContext(ctx, "request completed", godailylog.Fields{"status": 200})
	requestLog.WarnContext(nil, "using the bound context")

	// Parse the minimum level from a string; messages below WARN are ignored.
	filtered, err := godailylog.New(godailylog.Options{
		Dir:      directory,
		Prefix:   "filtered-",
		MinLevel: godailylog.ParseLevel("warn"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer filtered.Close()
	filtered.Info("this message is filtered out")
	filtered.Warn("this message is written")

	// Output returns write errors; methods such as Info do not.
	if err := app.Output(2, "info message written with Output"); err != nil {
		log.Printf("failed to write log: %v", err)
	}
}

func newLogger(directory, prefix string, console io.Writer, flags int) (*godailylog.Logger, error) {
	return godailylog.New(godailylog.Options{
		Dir:         directory,
		Prefix:      prefix,
		CompressOld: true,
		Console:     console,
		Flags:       flags,
		ContextExtractor: func(ctx context.Context) map[string]any {
			if id, ok := ctx.Value(requestIDKey).(string); ok && id != "" {
				return map[string]any{"requestId": id}
			}
			return nil
		},
		OnError: func(err error) {
			log.Printf("log cleanup failed: %v", err)
		},
	})
}
