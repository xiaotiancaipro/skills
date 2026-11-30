package logging

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	gormlogger "gorm.io/gorm/logger"
)

// GORMSlowThreshold is the minimum query duration that is written to the log.
const GORMSlowThreshold = 200 * time.Millisecond

// GORMLogger returns a GORM logger that emits only slow queries and errors.
// SQL parameters stay filtered so message contents and credentials never enter logs.
func GORMLogger() gormlogger.Interface {
	return gormlogger.New(gormWriter{}, gormlogger.Config{
		SlowThreshold:        GORMSlowThreshold,
		LogLevel:             gormlogger.Warn,
		ParameterizedQueries: true,
	})
}

type gormWriter struct{}

func (gormWriter) Printf(format string, args ...any) {
	message := strings.TrimSpace(fmt.Sprintf(format, args...))
	location, message := splitGORMMessage(message)
	message = strings.ReplaceAll(message, "\r\n", " ")
	message = strings.ReplaceAll(message, "\n", " ")

	writeAt(gormLogLevel(format, args), moduleGorm, location, message)
}

func gormLogLevel(format string, args []any) string {
	switch {
	case strings.HasPrefix(format, "%s\n[info] "):
		return levelInfo
	case strings.HasPrefix(format, "%s\n[warn] "):
		return levelWarn
	case strings.HasPrefix(format, "%s\n[error] "):
		return levelError
	case strings.HasPrefix(format, "%s %s\n[%.3fms] [rows:%v] %s"):
		// GORM uses the same trace template for slow queries and errors.
		// The second argument is the slow-query marker string or an error.
		if len(args) > 1 {
			if _, slowQuery := args[1].(string); slowQuery {
				return levelInfo
			}
		}
	}

	return levelError
}

func splitGORMMessage(message string) (location, body string) {
	firstLine, rest, _ := strings.Cut(message, "\n")
	if sourceEnd := gormSourceEnd(firstLine); sourceEnd > 0 {
		body = strings.TrimSpace(strings.TrimSpace(firstLine[sourceEnd:]) + " " + strings.TrimSpace(rest))
		return filepath.Base(firstLine[:sourceEnd]), body
	}
	return callerLocation(2), message
}

func gormSourceEnd(line string) int {
	goMarker := strings.Index(line, ".go:")
	if goMarker < 0 {
		return 0
	}
	for i := goMarker + len(".go:"); i < len(line); i++ {
		if line[i] < '0' || line[i] > '9' {
			return i
		}
	}
	return len(line)
}
