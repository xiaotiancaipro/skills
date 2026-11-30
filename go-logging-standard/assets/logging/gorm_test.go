package logging

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestGORMLoggerOnlyLogsSlowQueries(t *testing.T) {
	buf := captureOutput(t)
	logger := GORMLogger()
	ctx := context.Background()
	query := func() (string, int64) { return "SELECT *\nFROM items WHERE id = ?", 1 }

	logger.Info(ctx, "must stay silent at warn level")
	logger.Trace(ctx, time.Now(), query, nil)
	if buf.Len() != 0 {
		t.Fatalf("fast query should not be logged:\n%s", buf.String())
	}

	logger.Trace(ctx, time.Now().Add(-(GORMSlowThreshold + time.Millisecond)), query, nil)

	got := buf.String()
	if !strings.Contains(got, " - INFO  - GORM - [gorm_test.go:") {
		t.Fatalf("slow query has unexpected level, module, or caller:\n%s", got)
	}
	for _, want := range []string{"SLOW SQL >= 200ms", "[rows:1]", "SELECT * FROM items WHERE id = ?"} {
		if !strings.Contains(got, want) {
			t.Fatalf("slow query log missing %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "\n") != 1 {
		t.Fatalf("slow query record must stay one line: %q", got)
	}
}

func TestGORMLoggerErrorLevel(t *testing.T) {
	buf := captureOutput(t)
	logger := GORMLogger()
	query := func() (string, int64) { return "SELECT * FROM items WHERE id = ?", 0 }

	logger.Trace(context.Background(), time.Now(), query, errors.New("connection reset"))

	got := buf.String()
	for _, want := range []string{" - ERROR - GORM - [gorm_test.go:", "connection reset", "SELECT * FROM items WHERE id = ?"} {
		if !strings.Contains(got, want) {
			t.Fatalf("error log missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "id = 123") {
		t.Fatalf("parameterized query leaked a bound value:\n%s", got)
	}
}

func TestGORMLoggerWarnLevel(t *testing.T) {
	buf := captureOutput(t)
	logger := GORMLogger()

	logger.Warn(context.Background(), "cache degraded: %v", "offline")

	got := buf.String()
	if !strings.Contains(got, " - WARN  - GORM - [gorm_test.go:") {
		t.Fatalf("warning has unexpected level, module, or caller:\n%s", got)
	}
	if !strings.Contains(got, "cache degraded: offline") {
		t.Fatalf("warning message missing:\n%s", got)
	}
}

func TestGORMLoggerParameterizedQueries(t *testing.T) {
	logger := GORMLogger()
	filter, ok := logger.(gorm.ParamsFilter)
	if !ok {
		t.Fatal("GORM logger must implement ParamsFilter")
	}

	sql, params := filter.ParamsFilter(context.Background(), "SELECT * FROM items WHERE id = ?", 123)
	if sql != "SELECT * FROM items WHERE id = ?" {
		t.Fatalf("unexpected SQL: %s", sql)
	}
	if params != nil {
		t.Fatalf("parameters must not be logged: %#v", params)
	}
}
