package logging

import (
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func TestSystemRecords(t *testing.T) {
	tests := []struct {
		name       string
		log        func()
		levelField string
		message    string
	}{
		{
			name:       "info",
			log:        func() { Infof("hello %d", 42) },
			levelField: "INFO ",
			message:    "hello 42",
		},
		{
			name:       "warn",
			log:        func() { Warnf("warning %d", 7) },
			levelField: "WARN ",
			message:    "warning 7",
		},
		{
			name:       "error",
			log:        func() { Errorf("failed %s", "sync") },
			levelField: "ERROR",
			message:    "failed sync",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := captureOutput(t)

			tt.log()

			got := buf.String()
			prefix := regexp.QuoteMeta(" - " + tt.levelField + " - SYS  - [")
			pattern := regexp.MustCompile(
				`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}` + prefix +
					`logger_test\.go:\d+\] ` + regexp.QuoteMeta(tt.message) + `\n$`,
			)
			if !pattern.MatchString(got) {
				t.Fatalf("unexpected %s log format:\n%s", tt.name, got)
			}
		})
	}
}

func TestSystemMessageIsFlattened(t *testing.T) {
	buf := captureOutput(t)

	Infof("first\nsecond\tthird")

	got := buf.String()
	if strings.Count(got, "\n") != 1 {
		t.Fatalf("log record must be one line: %q", got)
	}
	if !strings.Contains(got, "first second third") {
		t.Fatalf("message was not flattened:\n%s", got)
	}
}

func TestConcurrentWritesStayWhole(t *testing.T) {
	const records = 200

	buf := captureOutput(t)
	var wg sync.WaitGroup
	for i := 0; i < records; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			Infof("event %03d", i)
		}(i)
	}
	wg.Wait()

	got := buf.String()
	if lines := strings.Count(got, "\n"); lines != records {
		t.Fatalf("got %d log lines, want %d", lines, records)
	}
	if count := strings.Count(got, " - INFO  - SYS  - [logger_test.go:"); count != records {
		t.Fatalf("got %d complete records, want %d", count, records)
	}
}

func TestFatalExitAndFormat(t *testing.T) {
	const helperEnv = "GO_LOGGING_STANDARD_FATAL_HELPER"

	switch os.Getenv(helperEnv) {
	case "fatal":
		Fatal("fatal test")
		return
	case "fatalf":
		Fatalf("fatal %d", 42)
		return
	}

	tests := []struct {
		name    string
		mode    string
		message string
	}{
		{name: "fatal", mode: "fatal", message: "fatal test"},
		{name: "fatalf", mode: "fatalf", message: "fatal 42"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestFatalExitAndFormat$")
			cmd.Env = append(os.Environ(), helperEnv+"="+tt.mode)

			var stdout bytes.Buffer
			var stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()
			if err == nil {
				t.Fatalf("FATAL process exited successfully; stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("run FATAL helper: %v", err)
			}
			if exitErr.ExitCode() != 1 {
				t.Fatalf("exit code = %d, want 1; stderr=%s", exitErr.ExitCode(), stderr.String())
			}

			got := stdout.String()
			pattern := regexp.MustCompile(
				`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - FATAL - SYS  - \[logger_test\.go:\d+\] ` +
					regexp.QuoteMeta(tt.message) + `\n$`,
			)
			if !pattern.MatchString(got) {
				t.Fatalf("unexpected FATAL log format: %q", got)
			}
			if stderr.Len() != 0 {
				t.Fatalf("FATAL wrote to stderr: %q", stderr.String())
			}
		})
	}
}
