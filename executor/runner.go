package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type ExecuteRequest struct {
	Code string `json:"code"`
}

type ExecuteResponse struct {
	Output string `json:"output"`
	Error  string `json:"error"`
}

func ExecuteCode(code string) ExecuteResponse {
	// Create temporary directory for this execution
	tmpDir, err := os.MkdirTemp("", "goplay-*")
	if err != nil {
		return ExecuteResponse{Error: fmt.Sprintf("Failed to create temp dir: %v", err)}
	}
	defer os.RemoveAll(tmpDir)

	// Write code to temporary file
	tmpFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(tmpFile, []byte(code), 0644); err != nil {
		return ExecuteResponse{Error: fmt.Sprintf("Failed to write code: %v", err)}
	}

	// Execute with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", tmpFile)
	cmd.Dir = tmpDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	// Prepare response
	response := ExecuteResponse{
		Output: stdout.String(),
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			response.Error = "Execution timeout (5 seconds exceeded)"
		} else {
			errorMsg := stderr.String()
			if errorMsg == "" {
				errorMsg = err.Error()
			}
			response.Error = errorMsg
		}
	}

	return response
}



