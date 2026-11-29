# godailylog

`godailylog` is a logging package implemented with the Go standard library. It supports daily log rotation, Gzip compression, simultaneous console output, level filtering, and Context and JSON fields.


## ▍Installation
```sh
go get github.com/lilashih/godailylog
```


## ▍Quick Start

The following example writes logs to `logs/app-YYYY-MM-DD.log` and enables compression of old files:
```go
package main

import (
	"log"
	"path/filepath"

	"github.com/lilashih/godailylog"
)

func main() {
	// Get the absolute path of the log directory.
	dir, err := filepath.Abs("logs")
	if err != nil {
		log.Fatalf("failed to get path: %v", err)
	}

	// Initialize the logger.
	logger, err := godailylog.New(godailylog.Options{
		Dir:         dir,
		Prefix:      "app-",
		CompressOld: true,                           // Automatically compress old logs.
		Flags:       log.LstdFlags | log.Lshortfile, // Include date, time, file, and line number.
		OnError: func(err error) {
			log.Printf("[godailylog error] %v", err)
		},
	})
	if err != nil {
		log.Fatalf("failed to initialize Logger: %v", err)
	}
	defer logger.Close()

	// Write logs at different levels.
	logger.Info("application started successfully")
	logger.Infof("log directory: %s", logger.Dir())
	logger.Warn("this is a warning message")
}
```

After running, logs are written to `logs/app-YYYY-MM-DD.log`. This example does not set `Console`, so no logs appear in the console:

```text
2026/11/27 12:00:00 main.go:<line number>: INFO: application started successfully
2026/11/27 12:00:00 main.go:<line number>: INFO: log directory: <absolute path to logs>
2026/11/27 12:00:00 main.go:<line number>: WARN: this is a warning message
```


## ▍Configuration Options (Options)

`godailylog.New` accepts an `Options` struct for initialization:

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :---: | :--- |
| `Dir` | `string` | None | **Yes** | **Absolute path** to the log directory. If it does not exist, the package attempts to create it with `0755` permissions; actual permissions are still affected by system settings. |
| `Prefix` | `string` | None | **Yes** | Filename prefix. Only letters, digits, underscores, and hyphens are allowed (regex: `^[A-Za-z0-9_-]+$`). |
| `CompressOld` | `bool` | `false` | No | If `true`, compresses `.log` files with the same prefix and an earlier date into `.log.gz` when the logger is created and on the first write after a date change. |
| `Console` | `io.Writer` | `nil` | No | Additional output destination (such as `os.Stdout` for console output). If `nil`, logs are written only to the file. |
| `Flags` | `int` | `0` | No | Go standard library `log.Logger` flags, such as `log.LstdFlags` or `log.Lshortfile`. With `0`, no date or source location is added. |
| `MinLevel` | `Level` | `LevelDebug` | No | Minimum level to write. Logs below this level are filtered out. |
| `ContextExtractor`| `ContextExtractor` | `nil` | No | Callback that extracts structured fields from a `context.Context`. |
| `OnError` | `func(error)` | `nil` | No | Error notification callback for file write, rotation, or compression failures. |


## ▍Log Levels

`godailylog` provides four levels. Each level supports plain writes, formatted writes, and Web request tracing with Context:

| Level | Level constant | Plain write | Formatted write (`f`) | Web request tracing (Context) |
| :--- | :--- | :--- | :--- | :--- |
| **DEBUG** | `godailylog.LevelDebug` | `logger.Debug(msg, fields...)` | `logger.Debugf(fmt, args...)` | `logger.DebugContext(ctx, msg, fields...)` |
| **INFO** | `godailylog.LevelInfo` | `logger.Info(msg, fields...)` | `logger.Infof(fmt, args...)` | `logger.InfoContext(ctx, msg, fields...)` |
| **WARN** | `godailylog.LevelWarn` | `logger.Warn(msg, fields...)` | `logger.Warnf(fmt, args...)` | `logger.WarnContext(ctx, msg, fields...)` |
| **ERROR** | `godailylog.LevelError` | `logger.Error(msg, fields...)` | `logger.Errorf(fmt, args...)` | `logger.ErrorContext(ctx, msg, fields...)` |

**Method guide**:
- **Plain write**: Call `logger.Info("message")` directly. To attach structured JSON fields, pass `godailylog.Fields{...}` as the second argument.
- **Formatted write**: Call `logger.Infof("user %s", name)`. To include structured fields, chain `With`, for example `logger.With(fields).Infof(...)`.
- **Web request tracing**: In `Gin`, `Echo`, or native `net/http`, pass the request context to a `*Context` method so `ContextExtractor` can automatically add tracing information such as a Request ID.
- **Common standard library methods are also supported**: `Print`, `Printf`, and `Println` (written at `INFO` level); `Fatal`, `Fatalf`, and `Fatalln` (terminate the program with `os.Exit(1)`); and `Panic`, `Panicf`, and `Panicln`.


### Setting and Dynamically Parsing Levels

Use `MinLevel` to set the minimum log level and filter out messages below it. Use `ParseLevel` to parse a string into a log level, making it convenient to load from an environment variable or configuration file:
- `ParseLevel` is case-insensitive and trims surrounding whitespace. If the value is not recognized, it returns `LevelInfo` by default.
- `MinLevel` is set only when the logger is created. Loggers derived with `With` and `WithContext` retain the original setting and do not change the minimum log level.

```go
// Supports debug, info, warn/warning, and error (case-insensitive).
minLevel := godailylog.ParseLevel("warn")

logger, err := godailylog.New(godailylog.Options{
	Dir:      dir,
	Prefix:   "app-",
	MinLevel: minLevel,
})
if err != nil {
	log.Fatal(err)
}
defer logger.Close()

logger.Debug("this message is filtered out")
logger.Info("this message is also filtered out")
logger.Warn("this message is written!")
```

Only the following line is added to the log; the `DEBUG` and `INFO` messages are filtered out:

```text
WARN: this message is written!
```


## ▍Structured JSON Format

`godailylog` supports structured logs. When fields are provided, the package serializes them to JSON and appends them to the end of the log message:

```text
2026/11/26 12:00:00 INFO: user logged in successfully {"ip":"192.168.1.1","userId":1001}
```

### 1. Attach Fields to a Single Write

Pass `godailylog.Fields` as the second argument to plain methods such as `Info`, `Debug`, `Warn`, and `Error`:

```go
logger.Info("order processed", godailylog.Fields{
	"orderId": "ORD-20261126-001",
	"amount":  599,
	"success": true,
})

logger.Info("next log entry")
```

Log contents:
```text
INFO: order processed {"amount":599,"orderId":"ORD-20261126-001","success":true}
INFO: next log entry
```

For formatted strings (`Infof`, `Debugf`, etc.), chain a call to `With`:
```go
logger.With(godailylog.Fields{"amount": 599}).Infof("order %s charged successfully", orderId)
```

Log contents:
```text
INFO: order ORD-20261126-001 charged successfully {"amount":599}
```

### 2. Bind Fixed Fields with With

If all logs for a module, service, or scheduled job need the same fields (such as `module` and `workerId`), use `logger.With(fields)`.

`With` returns a **new Logger instance with the specified fields bound to it**. The original logger remains unaffected:

```go
// Create a separate logger with a fixed module field.
orderLogger := logger.With(godailylog.Fields{"module": "order-service"})
orderLogger.Info("order created")
orderLogger.Warn("insufficient order inventory")

// The original logger remains unaffected.
logger.Info("system health check")

// Fixed fields from With can also be combined with fields for one write.
orderLogger.InfoContext(nil, "payment callback succeeded", godailylog.Fields{"tradeNo": "TX-12345"})
```

Log contents:
```text
INFO: order created {"module":"order-service"}
WARN: insufficient order inventory {"module":"order-service"}
INFO: system health check
INFO: payment callback succeeded {"module":"order-service","tradeNo":"TX-12345"}
```

**Notes**:
- **Field scope**: These fields appear only in logs written through the new logger returned by `With`.
- **Shared writer**: The derived logger and original logger share the underlying file writer and closed state. Calling `Close()` on either closes the underlying file.
- **Immutable copy**: `With` copies the map itself. Subsequent changes to the passed map do not affect an existing logger. If field values are pointers or mutable reference types, the caller must manage concurrency safety.


## ▍Context and Web Framework Integration (ContextExtractor)

In Go Web applications (such as `Gin`, `Echo`, `Chi`, or native `net/http`), tracing information for each `HTTP` request (such as Request ID, Trace ID, User ID, and Client IP) is usually passed between `Middleware`, `Service`, and `Handler` through `context.Context`.

`godailylog` provides `ContextExtractor` to automatically extract this tracing information from `context.Context` and append it to logs as structured JSON fields, without manually assembling or passing it for each log entry.


### 1. What Is ContextExtractor?

`ContextExtractor` is a custom function type defined as follows:

```go
type ContextExtractor func(ctx context.Context) map[string]any
```

- **Input**: The current request's `context.Context`.
- **Output**: Information to append to the log entry. Return `nil` or an empty map if the Context has no relevant data or nothing needs to be logged.
- **When it runs**: Set it in `godailylog.Options` when creating a `Logger`. It is then called automatically to extract fields for writes with a `Context`, such as `WithContext` or the `*Context` methods.

#### Example:

```go
type ctxKey string
const requestIDKey ctxKey = "requestID"
const userIDKey    ctxKey = "userID"

// Define extraction rules for requestID and userID from Context.
extractor := func(ctx context.Context) map[string]any {
    fields := make(map[string]any)

    if reqID, ok := ctx.Value(requestIDKey).(string); ok && reqID != "" {
        fields["requestId"] = reqID
    }
    if uid, ok := ctx.Value(userIDKey).(int64); ok && uid > 0 {
        fields["userId"] = uid
    }

    if len(fields) == 0 {
        return nil // No data: return nil without adding fields.
    }
    return fields
}

// Provide the extractor during initialization.
logger, err := godailylog.New(godailylog.Options{
    Dir:              dir,
    Prefix:           "app-",
    ContextExtractor: extractor,
})
```


### 2. Two Main Ways to Use It

After setting `ContextExtractor`, you can trigger Context field extraction in either of these ways:

The examples below use the `extractor` from the previous section and a `ctx` containing both a Request ID and a User ID:

```go
ctx := context.WithValue(context.Background(), requestIDKey, "req-123")
ctx = context.WithValue(ctx, userIDKey, int64(42))
```

#### Pattern A: Bind a Request with WithContext (Recommended in Middleware)

This is suitable for creating a request-specific `logger` in `HTTP Middleware`. A logger created with `WithContext(ctx)` retains that request's `Context`, so all subsequent calls (even ordinary `Info` and `Warn` calls) automatically include Context fields:

```go
// 1. Bind in Gin Middleware (c is a *gin.Context).
reqLogger := logger.WithContext(ctx)
c.Set("logger", reqLogger)

// 2. Use it directly in business logic; fields such as requestId are added automatically.
reqLogger := c.MustGet("logger").(*godailylog.Logger)
reqLogger.Info("starting order processing")
```

Log contents:
```text
INFO: starting order processing {"requestId":"req-123","userId":42}
```

#### Pattern B: Pass Context for a Single Call with a *Context Method

If you do not want to pass a `logger` instance between requests, use a global logger and pass `ctx` at each call:

```go
logger.InfoContext(ctx, "starting request processing")
logger.ErrorContext(ctx, "request processing failed", godailylog.Fields{"reason": "timeout"})
```

Log contents:
```text
INFO: starting request processing {"requestId":"req-123","userId":42}
ERROR: request processing failed {"reason":"timeout","requestId":"req-123","userId":42}
```


### 3. Context Precedence Rules

When `WithContext` and a `*Context` method are used together, Context is selected in this order:

1. **A non-`nil` Context passed to a `*Context` method**: Use the Context passed for this call first.
2. **`nil` passed to a `*Context` method**: Fall back to the Context stored by `WithContext(ctx)`.
3. **No `ContextExtractor` configured**: No fields are automatically extracted, whether or not a Context exists.



### 4. Integration Examples

#### Example One: Gin Framework Integration (Middleware Automatically Adds Request ID)

```go
package main

import (
	"context"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lilashih/godailylog"
)

type ctxKey string
const requestIDKey ctxKey = "requestID"

func main() {
	dir, _ := filepath.Abs("logs")

	// 1. Initialize Logger and register a global ContextExtractor.
	appLog, err := godailylog.New(godailylog.Options{
		Dir:         dir,
		Prefix:      "gin-app-",
		CompressOld: true,
		// Automatically extract fields from the provided Context.
		ContextExtractor: func(ctx context.Context) map[string]any {
            // Add requestId to the log entry.
			if reqID, ok := ctx.Value(requestIDKey).(string); ok {
				return map[string]any{"requestId": reqID}
			}
			return nil
		},
	})
	if err != nil {
		panic(err)
	}
	defer appLog.Close()

	r := gin.New()

	// 2. Register Gin logging Middleware.
	r.Use(func(c *gin.Context) {
		// Get or generate a Request ID.
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = uuid.NewString()
		}

		// Add the Request ID to request.Context.
		ctx := context.WithValue(c.Request.Context(), requestIDKey, reqID)
		c.Request = c.Request.WithContext(ctx)

		// Create a request-specific logger and store it in the Gin Context.
		reqLogger := appLog.WithContext(ctx)
		c.Set("logger", reqLogger)

		c.Next()

		// Log after the request completes.
		reqLogger.InfoContext(nil, "HTTP request completed", godailylog.Fields{
			"status": c.Writer.Status(),
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
			"ip":     c.ClientIP(),
		})
	})

	// 3. Use the logger in a business Handler.
	r.GET("/api/v1/user", func(c *gin.Context) {
		// Retrieve the logger with its bound Request ID from the Gin Context.
		logger := c.MustGet("logger").(*godailylog.Logger)

		logger.Info("querying user data")
		logger.InfoContext(nil, "query succeeded", godailylog.Fields{"userId": 9527})

		c.JSON(http.StatusOK, gin.H{"id": 9527, "name": "Alice"})
	})

	r.Run(":8080")
}
```

Log contents:
```t
INFO: querying user data {"requestId":"req-987654"}
INFO: query succeeded {"requestId":"req-987654","userId":9527}
INFO: HTTP request completed {"ip":"127.0.0.1","method":"GET","path":"/api/v1/user","requestId":"req-987654","status":200}
```

#### Example Two: Native Go net/http Integration

```go
package main

import (
	"context"
	"log"
	"net/http"
	"path/filepath"

	"github.com/lilashih/godailylog"
)

type ctxKey string
const requestIDKey ctxKey = "requestID"

func main() {
	dir, err := filepath.Abs("logs")
	if err != nil {
		log.Fatal(err)
	}

	logger, err := godailylog.New(godailylog.Options{
		Dir:    dir,
		Prefix: "web-",
		ContextExtractor: func(ctx context.Context) map[string]any {
            // Add requestId to the log entry.
			if id, ok := ctx.Value(requestIDKey).(string); ok {
				return map[string]any{"requestId": id}
			}
			return nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Close()

	// HTTP Handler example.
	http.HandleFunc("/api/user", func(w http.ResponseWriter, r *http.Request) {
		// Add the Request ID from the header to Context.
		ctx := context.WithValue(r.Context(), requestIDKey, r.Header.Get("X-Request-ID"))

		// Pattern A: Create a request-specific logger with WithContext.
		reqLogger := logger.WithContext(ctx)
		reqLogger.Info("starting user data processing")

		// Pattern B: Pass the Context directly to InfoContext.
		logger.InfoContext(ctx, "processing completed", godailylog.Fields{"userId": 42})

		w.WriteHeader(http.StatusNoContent)
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Printf("HTTP server stopped: %v", err)
	}
}
```

Log contents:
```text
INFO: starting user data processing {"requestId":"req-987654"}
INFO: processing completed {"requestId":"req-987654","userId":42}
```

### 5. Field Merge Precedence

When multiple sources contain the same key, the override precedence is as follows:

1. **Fields passed to an individual call** (highest priority, such as `Info(msg, Fields{...})` or `InfoContext(ctx, msg, Fields{...})`)
2. **Fixed Fields added with `With(fields)`**
3. **Fields extracted from Context by `ContextExtractor`** (lowest priority)

If multiple `Fields` values are passed to one call, a later value overrides an earlier value with the same key. If a field value cannot be serialized to JSON, the message is still written, but the entire field set is replaced by an error indicator containing `!error`.



## ▍Automatic Daily Rotation and Historical Log Compression

### 1. Automatic Daily Rotation (Lazy Rotation)

`godailylog` automatically creates log files based on the local date and uses lazy rotation, with no separate schedule required.

- **Filename format**: `<Prefix>YYYY-MM-DD.log`, for example `app-2026-11-26.log`.

- **Lazy rotation**: The file is not switched immediately when the date changes. It switches to the file for the corresponding date on the next log write that passes the `MinLevel` filter. Filtered logs do not trigger rotation.

- **Append mode**: When the program restarts on the same day, it opens that day's log file in `Append Mode`, preserving its contents instead of overwriting or clearing it.

### 2. Automatic Historical Log Compression (CompressOld)

With `CompressOld: true`, `godailylog` automatically scans and compresses eligible historical logs when the `logger` is created and after a successful date rotation.

- **Compression criteria**: Only `.log` files with the same filename prefix, a valid date format, and a date earlier than the current write date are processed.

- **Compression format**: Eligible logs are compressed to `.log.gz` files of the same name, preserving the source file's last modification time. The original `.log` file is removed only after compression succeeds.

- **File conflicts**: If a `.log.gz` file of the same name already exists, both files are retained, nothing is overwritten, and the conflict is reported through `OnError`.

- **Retention policy**: The package only compresses historical logs; it does not automatically delete old files based on retention days.

Note: Multiple running `logger` instances sharing the same log directory and filename prefix may interfere with one another during compression. Use separate directories or prefixes for different instances to avoid file operation conflicts.


## ▍Simultaneous Console Output and ANSI Color Handling

`godailylog` supports writing logs to both a file and the console. Set `Console` to the desired output destination:

```go
logger, err := godailylog.New(godailylog.Options{
	Dir:     dir,
	Prefix:  "app-",
	Console: os.Stdout, // Also write to the console.
})
if err != nil {
	log.Fatal(err)
}
defer logger.Close()
```

Subsequent logs are also written to the console:
```go
logger.Info("application started")
```

Output:
```text
INFO: application started
```

### ANSI Colors and Output Behavior

- **File output**: `ANSI CSI` control sequences (such as `\x1b[31m`) are automatically removed so color codes do not impair log readability. Other types of terminal control codes are not all filtered.

- **Console output**: `ANSI` control codes in the original message are preserved, supporting existing color effects. The package does not add colors to logs itself.

- **Write order**: The log file is written first, followed by `Console` only if the file write succeeds. If writing the file fails, that log entry is not sent to the console.


## ▍Error Handling and Concurrency Safety

`godailylog` provides explicit error reporting. Internal synchronization and asynchronous error callbacks reduce the risk of races and deadlocks during concurrent writes.

### 1. Error Handling and Reporting

`godailylog` reports errors differently according to when and how they occur:

- **Initialization errors**: If the log directory is not an absolute path, the filename prefix contains invalid characters, or the directory cannot be created or the log file opened, `godailylog.New` returns an error immediately without triggering `OnError`.

- **Errors during writes (OnError)**: File write, date rotation, and historical log compression failures are reported through the `OnError` callback. Compression errors during initialization are reported synchronously before `New` returns; errors during writes are reported asynchronously and may arrive after the write method returns.

- **Synchronous write errors (Output)**: Use `Output(calldepth, msg)` to check a write result directly. It writes at `INFO` level and returns file or `Console` write errors. Ordinary methods such as `Info` and `Print` do not return errors.
- **Other errors**: A failed `Console` write does not trigger `OnError`. Errors from `Close()` are available only through its return value and do not invoke the callback.

### 2. Deadlock Prevention and Concurrency Safety

`godailylog` protects log file writes with an internal lock and adjusts how error callbacks run so they do not block the logging path.

- **Deadlock prevention**: The internal writer (`dailyWriter`) releases its lock before invoking `OnError`, so the callback can operate on the same `logger` without deadlocking.

- **Asynchronous error callbacks**: Errors during writes are reported asynchronously through a `goroutine`; the write path does not wait for the callback to finish, so the callback can use the same `logger` without blocking it. Callback order is not guaranteed to match the order of errors. Because `Fatal` immediately calls `os.Exit(1)`, pending asynchronous callbacks are not guaranteed to run.

- **Concurrent write safety**: Writes through the same `logger` are synchronized internally to prevent multiple `goroutine`s from interleaving data in the log file.

Note: Internal synchronization does not cover all external resources. Callers must ensure safe concurrent access if `Fields` contain mutable reference types, `ContextExtractor` accesses shared data, or a custom `Console writer` is also used by other code.


## ▍Complete Example

The project includes a complete example with multiple Logger configurations. See [example/main.go](example/main.go).

Run from the project root:

```sh
go run ./example
```
