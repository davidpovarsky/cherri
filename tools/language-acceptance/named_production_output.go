package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const namedProductionEvidenceDirectory = "CHERRI_NAMED_PRODUCTION_EVIDENCE_DIR"

type namedProductionOutputReceipt struct {
	Schema           string   `json:"schema"`
	Command          []string `json:"command"`
	WorkingDirectory string   `json:"workingDirectory"`
	RequiredTests    []string `json:"requiredTests"`
	StartedUTC       string   `json:"startedUTC"`
	ElapsedNanos     int64    `json:"elapsedNanos"`
	ProcessStarted   bool     `json:"processStarted"`
	ExitCode         *int     `json:"exitCode"`
	ProcessError     string   `json:"processError,omitempty"`
	OutputFile       string   `json:"outputFile"`
	OutputBytes      int      `json:"outputBytes"`
	OutputSHA256     string   `json:"outputSHA256"`
	OutputOrigin     string   `json:"outputOrigin"`
	AcceptanceClaim  bool     `json:"acceptanceClaim"`
}

// This optional sink preserves exactly the bytes already returned by CombinedOutput.
// Each invocation has its own directory, including repeated selections in one shard.
// It never substitutes a process result, separates merged streams, or grants a tier.
func captureNamedProductionOutput(root string, cmd *exec.Cmd, required []string, output []byte, processErr error, started time.Time, elapsed time.Duration) (string, error) {
	if root == "" {
		return "", nil
	}
	if !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return "", fmt.Errorf("named production evidence requires an absolute canonical directory")
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("named production evidence directory is unavailable: %s: %v", root, err)
	}
	physical, err := filepath.EvalSymlinks(root)
	if err != nil || physical != root {
		return "", fmt.Errorf("named production evidence directory contains a symbolic-link alias: %s", root)
	}
	if cmd == nil || len(cmd.Args) == 0 || started.IsZero() || elapsed < 0 {
		return "", fmt.Errorf("named production capture requires the original command and timing")
	}
	directory, err := os.MkdirTemp(root, "named-production-")
	if err != nil {
		return "", fmt.Errorf("reserve unique named production evidence: %w", err)
	}
	outputName := "named-production-combined.original.log"
	if err := writeNamedProductionOriginal(filepath.Join(directory, outputName), output); err != nil {
		return directory, err
	}
	digest := sha256.Sum256(output)
	receipt := namedProductionOutputReceipt{
		Schema:  "cherri-named-production-output/1",
		Command: append([]string{}, cmd.Args...), WorkingDirectory: cmd.Dir,
		RequiredTests: append([]string{}, required...),
		StartedUTC:    started.UTC().Format(time.RFC3339Nano), ElapsedNanos: int64(elapsed),
		ProcessStarted: cmd.ProcessState != nil,
		OutputFile:     outputName, OutputBytes: len(output),
		OutputSHA256: hex.EncodeToString(digest[:]),
		OutputOrigin: "exec.Cmd.CombinedOutput", AcceptanceClaim: false,
	}
	if cmd.ProcessState != nil {
		code := cmd.ProcessState.ExitCode()
		receipt.ExitCode = &code
	}
	if processErr != nil {
		receipt.ProcessError = processErr.Error()
	}
	metadata, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return directory, err
	}
	if err := writeNamedProductionOriginal(filepath.Join(directory, "named-production-process.json"), append(metadata, '\n')); err != nil {
		return directory, err
	}
	return directory, nil
}

func writeNamedProductionOriginal(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("create original named production evidence %s: %w", path, err)
	}
	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write original named production evidence %s: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close original named production evidence %s: %w", path, closeErr)
	}
	return nil
}
