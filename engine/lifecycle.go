package engine

import (
	"context"
	"fmt"
)

// State represents engine lifecycle status.
type State int32

const (
	StateCreated State = iota
	StateRunning
	StateStopping
	StateStopped
)

func (s State) String() string {
	switch s {
	case StateCreated:
		return "created"
	case StateRunning:
		return "running"
	case StateStopping:
		return "stopping"
	case StateStopped:
		return "stopped"
	default:
		return fmt.Sprintf("state(%d)", int(s))
	}
}

// Start marks the engine as running and prepares background context.
func (e *Engine) Start(parent context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	switch e.state {
	case StateRunning:
		return nil
	case StateStopping, StateStopped:
		return fmt.Errorf("cannot start engine in state %s", e.state)
	}

	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	e.ctx = ctx
	e.cancel = cancel
	e.state = StateRunning
	e.log.Info().Msg("engine started")
	return nil
}

// Stop requests graceful shutdown and waits for in-flight work tracked via Go.
func (e *Engine) Stop(ctx context.Context) error {
	e.mu.Lock()
	if e.state == StateStopped {
		e.mu.Unlock()
		return nil
	}
	if e.state == StateStopping {
		e.mu.Unlock()
		return waitDone(ctx, &e.wg)
	}
	e.state = StateStopping
	cancel := e.cancel
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	done := make(chan struct{})
	go func() {
		e.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		e.mu.Lock()
		e.state = StateStopped
		e.mu.Unlock()
		return ctx.Err()
	}

	e.mu.Lock()
	e.state = StateStopped
	e.mu.Unlock()
	e.log.Info().Msg("engine stopped")
	return nil
}

// Go runs fn in a goroutine tracked for graceful shutdown.
func (e *Engine) Go(fn func(ctx context.Context)) {
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		fn(e.ctx)
	}()
}

func waitDone(ctx context.Context, wg interface{ Wait() }) error {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
