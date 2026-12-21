//go:build ios || cherri24

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"howett.net/plist"
)

//go:embed .build/ios-cherri-core/compiler24.wasm
var compiler24 []byte

type limitedStream24 struct {
	bytes.Buffer
	limit int
}

func (s *limitedStream24) Write(b []byte) (int, error) {
	if len(b) > s.limit-s.Len() {
		return 0, errors.New("Cherri 2.4 exceeded its output limit")
	}
	return s.Buffer.Write(b)
}

func runCompiler24(src string) ([]byte, error) {
	if len(src) > 1<<20 {
		return nil, errors.New("Cherri 2.4 source exceeds 1 MiB")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigInterpreter().WithMemoryLimitPages(2048).WithCloseOnContextDone(true))
	defer r.Close(context.Background())
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, r); err != nil {
		return nil, err
	}
	// No mounts, environment or host networking. Each request gets a fresh
	// process image so exit, panic and mutable parser state stay isolated.
	out := &limitedStream24{limit: 16 << 20}
	diag := &limitedStream24{limit: 16 << 10}
	cfg := wazero.NewModuleConfig().WithArgs("cherri", "--no-ansi", "--skip-sign", "--no-toolkit").WithRandSource(rand.Reader).WithStdin(strings.NewReader(src)).WithStdout(out).WithStderr(diag)
	if _, err := r.InstantiateWithConfig(ctx, compiler24, cfg); err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("Cherri 2.4 compilation timed out")
		}
		if out.Len() > 0 && out.Len() <= 16<<10 {
			return nil, errors.New(strings.TrimSpace(out.String()))
		}
		return nil, fmt.Errorf("Cherri 2.4 compile failed: %w", err)
	}
	var document map[string]any
	if _, err := plist.Unmarshal(out.Bytes(), &document); err != nil {
		return nil, err
	}
	if _, ok := document["WFWorkflowActions"].([]any); !ok {
		return nil, errors.New("Cherri 2.4 returned an invalid Shortcut")
	}
	return out.Bytes(), nil
}
