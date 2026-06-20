package callsite

import (
	"strings"
	"testing"
)

const testFileName = "callsite_test.go"

func TestSprintfContext(t *testing.T) {
	got := SprintfContext("value is %d", 42)

	const wantMsg = "value is 42"
	if !strings.HasSuffix(got, wantMsg) {
		t.Errorf("SprintfContext() = %q, want suffix %q", got, wantMsg)
	}
	if !strings.HasPrefix(got, testFileName+":") {
		t.Errorf("SprintfContext() = %q, want prefix %q", got, testFileName+":")
	}
	if !strings.Contains(got, ".TestSprintfContext()::") {
		t.Errorf("SprintfContext() = %q, want it to contain calling function name", got)
	}
}

func TestSprintfContextNoArgs(t *testing.T) {
	got := SprintfContext("plain message")

	if !strings.HasSuffix(got, "plain message") {
		t.Errorf("SprintfContext() = %q, want suffix %q", got, "plain message")
	}
}

func TestErrorfContext(t *testing.T) {
	err := ErrorfContext("failed with code %d", 7)
	if err == nil {
		t.Fatal("ErrorfContext() returned nil error")
	}

	got := err.Error()
	if !strings.HasSuffix(got, "failed with code 7") {
		t.Errorf("ErrorfContext() = %q, want suffix %q", got, "failed with code 7")
	}
	if !strings.HasPrefix(got, testFileName+":") {
		t.Errorf("ErrorfContext() = %q, want prefix %q", got, testFileName+":")
	}
	if !strings.Contains(got, ".TestErrorfContext()::") {
		t.Errorf("ErrorfContext() = %q, want it to contain calling function name", got)
	}
}

func TestCurrentFunctionName(t *testing.T) {
	got := CurrentFunctionName()

	if !strings.HasSuffix(got, ".TestCurrentFunctionName()") {
		t.Errorf("CurrentFunctionName() = %q, want suffix %q", got, ".TestCurrentFunctionName()")
	}
}

// TestContextReportsCallerLine verifies that the reported context reflects the
// immediate caller of the exported function, not the internals of the package.
func TestContextReportsCallerLine(t *testing.T) {
	got := helperThatCallsSprintf()

	// The function name in the context must be the helper, since the helper
	// is the direct caller of SprintfContext.
	if !strings.Contains(got, ".helperThatCallsSprintf()::") {
		t.Errorf("context = %q, want it to reference the direct caller helper", got)
	}
}

func helperThatCallsSprintf() string {
	return SprintfContext("from helper")
}
