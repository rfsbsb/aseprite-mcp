// Package executor handles the execution of Lua scripts via the Aseprite CLI.
// It manages temporary file creation, process execution, result reading, and cleanup.
package executor

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Executor runs Lua scripts through the Aseprite CLI in batch (headless) mode.
type Executor struct {
	asepritePath string
}

// New creates a new Executor with the given path to the Aseprite binary.
func New(asepritePath string) *Executor {
	return &Executor{asepritePath: asepritePath}
}

// RunScript executes a Lua script string via Aseprite's --batch --script CLI flags.
// It writes the script to a temporary file, runs it, and returns combined stdout+stderr output.
func (e *Executor) RunScript(script string) (string, error) {
	// Create a temp file for the Lua script
	tmpFile, err := os.CreateTemp("", "aseprite_script_*.lua")
	if err != nil {
		return "", fmt.Errorf("failed to create temp script file: %w", err)
	}
	defer func() {
		if removeErr := os.Remove(tmpFile.Name()); removeErr != nil {
			log.Printf("warning: failed to remove temp script %s: %v", tmpFile.Name(), removeErr)
		}
	}()

	if _, err := tmpFile.WriteString(script); err != nil {
		return "", fmt.Errorf("failed to write Lua script: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return "", fmt.Errorf("failed to close temp script file: %w", err)
	}

	log.Printf("executing Aseprite script: %s", tmpFile.Name())

	// Run aseprite in batch mode (headless, no GUI)
	cmd := exec.Command(e.asepritePath, "--batch", "--script", tmpFile.Name())
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))

	if err != nil {
		return output, fmt.Errorf("aseprite execution failed: %w\noutput: %s", err, output)
	}

	return output, nil
}

// RunScriptWithResult executes a Lua script that writes a JSON result to a temp file.
// The script receives the result file path via the placeholder {{RESULT_FILE}}.
// The JSON result is decoded into the provided target value.
func (e *Executor) RunScriptWithResult(scriptTemplate string, target interface{}) error {
	// Create the result output file
	resultFile, err := os.CreateTemp("", "aseprite_result_*.json")
	if err != nil {
		return fmt.Errorf("failed to create result file: %w", err)
	}
	resultPath := resultFile.Name()
	if err := resultFile.Close(); err != nil {
		return fmt.Errorf("failed to close result file: %w", err)
	}
	defer func() {
		if removeErr := os.Remove(resultPath); removeErr != nil {
			log.Printf("warning: failed to remove result file %s: %v", resultPath, removeErr)
		}
	}()

	// Replace the placeholder with the actual result file path.
	// Lua needs forward slashes even on Windows.
	luaPath := filepath.ToSlash(resultPath)
	script := strings.ReplaceAll(scriptTemplate, "{{RESULT_FILE}}", luaPath)

	if _, err := e.RunScript(script); err != nil {
		return err
	}

	data, err := os.ReadFile(resultPath)
	if err != nil {
		return fmt.Errorf("failed to read result file: %w", err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("failed to parse result JSON: %w\ncontent: %s", err, string(data))
	}

	return nil
}
