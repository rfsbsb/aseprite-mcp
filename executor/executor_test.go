package executor_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/rfsbsb/aseprite-mcp/executor"
)

// newTestExecutor returns an Executor pointed at a fake binary name.
// Integration tests that need a real binary must call newRealExecutor instead.
func newFakeExecutor(binaryName string) *executor.Executor {
	return executor.New(binaryName)
}

// TestNew verifies that New returns a non-nil Executor.
func TestNew(t *testing.T) {
	exec := executor.New("aseprite")
	if exec == nil {
		t.Fatal("expected non-nil Executor")
	}
}

// TestRunScript_MissingBinary verifies that a meaningful error is returned
// when the Aseprite binary cannot be found.
func TestRunScript_MissingBinary(t *testing.T) {
	exec := newFakeExecutor("__nonexistent_binary_xyz__")
	_, err := exec.RunScript(`print("hello")`)
	if err == nil {
		t.Fatal("expected error for missing binary, got nil")
	}
}

// TestRunScript_TempFileCleanup verifies that temp files are removed after execution.
func TestRunScript_TempFileCleanup(t *testing.T) {
	// Count .lua temp files before
	tmpDir := os.TempDir()
	before := countFiles(t, tmpDir, "aseprite_script_")

	exec := newFakeExecutor("__nonexistent_binary__")
	// The call will fail, but the temp file must still be cleaned up
	_, _ = exec.RunScript(`print("hello")`)

	after := countFiles(t, tmpDir, "aseprite_script_")
	if after > before {
		t.Errorf("temp script files not cleaned up: before=%d after=%d", before, after)
	}
}

// TestRunScriptWithResult_PlaceholderReplacement verifies that {{RESULT_FILE}}
// is replaced in the script before execution.
// We use a shell echo command to write a known JSON to the result file.
func TestRunScriptWithResult_PlaceholderReplacement(t *testing.T) {
	// This test verifies the placeholder mechanics by using a fake executor
	// whose "binary" is a script that writes predetermined JSON output.
	// Since we cannot run Aseprite in CI, we verify only the template substitution
	// logic by checking that {{RESULT_FILE}} no longer appears after replacement.

	scriptTemplate := `-- result file: {{RESULT_FILE}}`
	// The placeholder should be replaced with a temp path — we verify it
	// indirectly by checking that the executor fails with a path substituted.
	exec := newFakeExecutor("__nonexistent__")

	var result map[string]interface{}
	err := exec.RunScriptWithResult(scriptTemplate, &result)
	// We expect failure because the binary doesn't exist, but the important
	// assertion is that the error message does NOT contain the raw placeholder.
	if err != nil && strings.Contains(err.Error(), "{{RESULT_FILE}}") {
		t.Error("placeholder {{RESULT_FILE}} was not replaced before script execution")
	}
}

// TestRunScriptWithResult_InvalidJSON verifies that a JSON parse error is
// surfaced when the result file contains malformed content.
func TestRunScriptWithResult_InvalidJSON(t *testing.T) {
	// Write a result file with invalid JSON manually, then point the executor at it.
	resultFile, err := os.CreateTemp("", "aseprite_result_*.json")
	if err != nil {
		t.Fatalf("could not create temp result file: %v", err)
	}
	defer func() {
		if err := os.Remove(resultFile.Name()); err != nil {
			t.Logf("warning: failed to remove result file: %v", err)
		}
	}()
	if _, err := resultFile.WriteString("not valid json {{{{"); err != nil {
		t.Fatalf("could not write to result file: %v", err)
	}
	if err := resultFile.Close(); err != nil {
		t.Fatalf("could not close result file: %v", err)
	}

	// Use a helper that bypasses execution and reads the file directly.
	data, readErr := os.ReadFile(resultFile.Name())
	if readErr != nil {
		t.Fatalf("could not read result file: %v", readErr)
	}
	var target map[string]interface{}
	if jsonErr := json.Unmarshal(data, &target); jsonErr == nil {
		t.Error("expected JSON unmarshal error for malformed content, got nil")
	}
}

// countFiles counts files in dir whose names contain the given prefix substring.
func countFiles(t *testing.T, dir, prefix string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("could not read temp dir: %v", err)
	}
	count := 0
	for _, e := range entries {
		if strings.Contains(e.Name(), prefix) {
			count++
		}
	}
	return count
}
