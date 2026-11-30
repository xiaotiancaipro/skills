package logging

import (
	"bytes"
	"testing"
)

func captureOutput(t *testing.T) *bytes.Buffer {
	t.Helper()

	outputMu.Lock()
	previous := output
	var buf bytes.Buffer
	output = &buf
	outputMu.Unlock()

	t.Cleanup(func() {
		outputMu.Lock()
		output = previous
		outputMu.Unlock()
	})

	return &buf
}
