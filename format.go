package godailylog

import (
	"context"
	"encoding/json"
	"fmt"
)

// buildLogLine assembles a line: LEVEL: message {"key":"value",...}
func (l *Logger) buildLogLine(level Level, ctx context.Context, msg string, extraFields ...Fields) string {
	effectiveCtx := ctx
	if effectiveCtx == nil {
		effectiveCtx = l.ctx
	}

	var merged map[string]any

	// 1. Extract fields using the registered ContextExtractor.
	if l.extractor != nil && effectiveCtx != nil {
		if ctxData := l.extractor(effectiveCtx); len(ctxData) > 0 {
			merged = make(map[string]any, len(ctxData))
			for k, v := range ctxData {
				merged[k] = v
			}
		}
	}

	// 2. Merge the Logger's own structured fields.
	if len(l.fields) > 0 {
		if merged == nil {
			merged = make(map[string]any, len(l.fields))
		}
		for k, v := range l.fields {
			merged[k] = v
		}
	}

	// 3. Merge additional structured fields passed to this call.
	for _, f := range extraFields {
		if len(f) > 0 {
			if merged == nil {
				merged = make(map[string]any, len(f))
			}
			for k, v := range f {
				merged[k] = v
			}
		}
	}

	// 4. Serialize the JSON suffix, adding a space and JSON only when fields exist.
	var suffix string
	if len(merged) > 0 {
		if jsonBytes, err := json.Marshal(merged); err == nil {
			suffix = " " + string(jsonBytes)
		} else {
			suffix = fmt.Sprintf(" {\"!error\":\"json marshal failed: %v\"}", err)
		}
	}

	return fmt.Sprintf("%s: %s%s", level.String(), msg, suffix)
}

// output filters by log level, assembles the line, and writes it through the standard logger.
func (l *Logger) output(calldepth int, level Level, ctx context.Context, msg string, extraFields ...Fields) error {
	if level < l.minLevel {
		return nil
	}
	line := l.buildLogLine(level, ctx, msg, extraFields...)
	return l.standard.Output(calldepth, line)
}
