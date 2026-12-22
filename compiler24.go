//go:build ios || cherri24 || cherri30

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	runtimedebug "runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"howett.net/plist"
)

// Briefly retain the fixed embedded program and its WASI imports between
// editor requests. Every guest has fresh memory, globals, parser state and
// streams. Idle eviction releases code; no user source or Shortcut is cached.
type compiler24Cache struct {
	mu         sync.Mutex
	wasm       []byte // Fixed at construction; never contains an editor request.
	idleTTL    time.Duration
	runtime    wazero.Runtime
	program    wazero.CompiledModule
	active     int
	generation uint64
	idleTimer  *time.Timer
}

var preparedCompiler24 = compiler24Cache{wasm: embeddedOfficialCompiler, idleTTL: 2 * time.Second}

func (cache *compiler24Cache) acquire(ctx context.Context) (wazero.Runtime, wazero.CompiledModule, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if cache.program == nil {
		// Runtime and imports may outlive one request, but are released when
		// idle. Only compilation and guest execution use the request deadline.
		var runtimeContext = context.Background()
		var runtime = wazero.NewRuntimeWithConfig(runtimeContext, wazero.NewRuntimeConfigInterpreter().WithMemoryLimitPages(2048).WithCloseOnContextDone(true))
		if _, err := wasi_snapshot_preview1.Instantiate(runtimeContext, runtime); err != nil {
			runtime.Close(context.Background())
			return nil, nil, err
		}
		var program, err = runtime.CompileModule(ctx, cache.wasm)
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			runtime.Close(context.Background())
			return nil, nil, err
		}
		// Initialization failures are not cached, so a later request can recover.
		cache.runtime, cache.program = runtime, program
	}
	cache.generation++
	if cache.idleTimer != nil {
		cache.idleTimer.Stop()
		cache.idleTimer = nil
	}
	cache.active++
	return cache.runtime, cache.program, nil
}

func (cache *compiler24Cache) release() {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.active--
	if cache.active != 0 {
		return
	}
	var generation = cache.generation
	cache.idleTimer = time.AfterFunc(cache.idleTTL, func() {
		cache.evictIdle(generation)
	})
}

func (cache *compiler24Cache) evictIdle(generation uint64) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.active != 0 || cache.generation != generation || cache.program == nil {
		return
	}
	cache.program.Close(context.Background())
	cache.runtime.Close(context.Background())
	cache.program, cache.runtime, cache.idleTimer = nil, nil, nil
	cache.generation++
	// The interpreter program retains hundreds of MiB. Returning its idle
	// pages promptly matters on iOS; do this only after every guest is closed.
	runtimedebug.FreeOSMemory()
}

type limitedStream24 struct {
	bytes.Buffer
	limit int
}

func (s *limitedStream24) Write(b []byte) (int, error) {
	if len(b) > s.limit-s.Len() {
		return 0, errors.New(embeddedOfficialName + " exceeded its output limit")
	}
	return s.Buffer.Write(b)
}

// runOfficialCompiler refuses a version other than the embedded one instead of
// compiling the source with a different language.
func runOfficialCompiler(mode, src string) ([]byte, error) {
	if mode != embeddedOfficialMode {
		return nil, fmt.Errorf("This build embeds %s, not Cherri %s. Use the paired CLI.", embeddedOfficialName, strings.TrimPrefix(mode, "upstream-"))
	}
	return runCompiler24(src)
}

func runCompiler24(src string) ([]byte, error) {
	if len(src) > 1<<20 {
		return nil, errors.New(embeddedOfficialName + " source exceeds 1 MiB")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var r, program, prepareErr = preparedCompiler24.acquire(ctx)
	if prepareErr != nil {
		if ctx.Err() != nil {
			return nil, errors.New(embeddedOfficialName + " compilation timed out")
		}
		return nil, prepareErr
	}
	// This defer runs after guest.Close below, so eviction cannot close a live guest.
	defer preparedCompiler24.release()
	// No mounts, environment or host networking. Each request gets a fresh
	// process image so exit, panic and mutable parser state stay isolated.
	out := &limitedStream24{limit: 16 << 20}
	diag := &limitedStream24{limit: 16 << 10}
	cfg := wazero.NewModuleConfig().WithName("").WithArgs("cherri", "--no-ansi", "--skip-sign", "--no-toolkit").WithRandSource(rand.Reader).WithStdin(strings.NewReader(src)).WithStdout(out).WithStderr(diag)
	var guest, err = r.InstantiateModule(ctx, program, cfg)
	if guest != nil {
		defer guest.Close(context.Background())
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, errors.New(embeddedOfficialName + " compilation timed out")
		}
		if out.Len() > 0 && out.Len() <= 16<<10 {
			return nil, errors.New(strings.TrimSpace(out.String()))
		}
		return nil, fmt.Errorf("%s compile failed: %w", embeddedOfficialName, err)
	}
	var document map[string]any
	if _, err := plist.Unmarshal(out.Bytes(), &document); err != nil {
		return nil, err
	}
	if _, ok := document["WFWorkflowActions"].([]any); !ok {
		return nil, errors.New(embeddedOfficialName + " returned an invalid Shortcut")
	}
	return out.Bytes(), nil
}
