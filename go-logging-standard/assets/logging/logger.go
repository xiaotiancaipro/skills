package logging

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const timestampLayout = "2006-01-02 15:04:05"

const (
	levelInfo  = "INFO"
	levelWarn  = "WARN"
	levelError = "ERROR"
	levelFatal = "FATAL"

	moduleSystem = "SYS"
	moduleGin    = "GIN"
	moduleGorm   = "GORM"
)

var (
	output   io.Writer = os.Stdout
	outputMu sync.Mutex
)

// Infof writes an informational system log in the shared application format.
func Infof(format string, args ...any) {
	logf(levelInfo, moduleSystem, 2, format, args...)
}

// Warnf writes a warning system log in the shared application format.
func Warnf(format string, args ...any) {
	logf(levelWarn, moduleSystem, 2, format, args...)
}

// Errorf writes an error system log in the shared application format.
func Errorf(format string, args ...any) {
	logf(levelError, moduleSystem, 2, format, args...)
}

// Fatal writes a fatal system log and exits the process.
func Fatal(args ...any) {
	logf(levelFatal, moduleSystem, 2, "%s", fmt.Sprint(args...))
	os.Exit(1)
}

// Fatalf writes a formatted fatal system log and exits the process.
func Fatalf(format string, args ...any) {
	logf(levelFatal, moduleSystem, 2, format, args...)
	os.Exit(1)
}

func logf(level, module string, skip int, format string, args ...any) {
	location := callerLocation(skip)
	writeAt(level, module, location, fmt.Sprintf(format, args...))
}

func writeAt(level, module, location, message string) {
	writeRecord(level, module, location, flattenLogMessage(message))
}

func writeMultilineAt(level, module, location, message string) {
	writeRecord(level, module, location, strings.TrimRight(message, "\r\n"))
}

func writeRecord(level, module, location, message string) {
	line := fmt.Sprintf(
		"%s - %-5s - %-4s - [%s] %s\n",
		time.Now().Format(timestampLayout),
		level,
		module,
		location,
		message,
	)

	outputMu.Lock()
	_, _ = io.WriteString(output, line)
	outputMu.Unlock()
}

func flattenLogMessage(message string) string {
	message = strings.ReplaceAll(message, "\r\n", " ")
	message = strings.ReplaceAll(message, "\r", " ")
	message = strings.ReplaceAll(message, "\n", " ")
	message = strings.ReplaceAll(message, "\t", " ")
	return strings.TrimSpace(message)
}

func callerLocation(skip int) string {
	_, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return "unknown:0"
	}
	return fmt.Sprintf("%s:%d", filepath.Base(file), line)
}

type moduleWriter struct {
	module string
	level  string
}

func (w moduleWriter) Write(p []byte) (int, error) {
	writeAt(w.level, w.module, writerCallerLocation(), string(p))
	return len(p), nil
}

func writerCallerLocation() string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])

	for {
		frame, more := frames.Next()
		if !isWriterPlumbing(frame.Function) {
			return fmt.Sprintf("%s:%d", filepath.Base(frame.File), frame.Line)
		}
		if !more {
			break
		}
	}

	return "unknown:0"
}

func isWriterPlumbing(function string) bool {
	if strings.HasSuffix(function, ".moduleWriter.Write") {
		return true
	}
	for _, prefix := range []string{"fmt.", "io.", "log."} {
		if strings.HasPrefix(function, prefix) {
			return true
		}
	}
	return false
}
