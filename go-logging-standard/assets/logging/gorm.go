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

	level := levelWarn
	switch {
	case strings.Contains(message, "SLOW SQL >="):
		level = levelInfo
	case strings.Contains(message, "[info]"):
		level = levelInfo
	case strings.Contains(message, "[error]"):
		level = levelError
	case !strings.Contains(message, "[warn]"):
		// At Warn level, a trace without the slow-query marker is an error trace.
		level = levelError
	}
	writeAt(level, moduleGorm, location, message)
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
