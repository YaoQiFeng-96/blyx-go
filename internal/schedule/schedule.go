// Package schedule ports the minimal org.gaming.ruler.schedule task runner used
// by the game server (LoopTask / ScheduleManager). Each loop task runs in its
// own goroutine with a fixed delay between executions, matching
// ScheduledExecutorService.scheduleWithFixedDelay semantics.
package schedule

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type loopTask struct {
	name         string
	initialDelay time.Duration
	interval     time.Duration
	fn           func(context.Context)
}

// Manager holds scheduled loop tasks.
type Manager struct {
	mu    sync.Mutex
	tasks []loopTask
	wg    sync.WaitGroup
}

// New creates an empty Manager.
func New() *Manager { return &Manager{} }

// AddLoop registers a loop task. The first execution happens after
// initialDelay (0 executes immediately), then again interval after each
// execution finishes.
func (m *Manager) AddLoop(name string, initialDelay, interval time.Duration, fn func(context.Context)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks = append(m.tasks, loopTask{name: name, initialDelay: initialDelay, interval: interval, fn: fn})
}

// Start launches every registered loop task. It returns immediately; call
// Wait to block until all goroutines have stopped after ctx is cancelled.
func (m *Manager) Start(ctx context.Context) {
	m.mu.Lock()
	tasks := append([]loopTask(nil), m.tasks...)
	m.mu.Unlock()
	for _, t := range tasks {
		m.wg.Add(1)
		go func(t loopTask) {
			defer m.wg.Done()
			m.run(ctx, t)
		}(t)
	}
}

func (m *Manager) run(ctx context.Context, t loopTask) {
	if t.initialDelay > 0 {
		timer := time.NewTimer(t.initialDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
	for {
		m.invoke(ctx, t)
		if t.interval <= 0 {
			return
		}
		timer := time.NewTimer(t.interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (m *Manager) invoke(ctx context.Context, t loopTask) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("loop task panic", "task", t.name, "panic", r)
		}
	}()
	t.fn(ctx)
}

// Wait blocks until all loop goroutines exit (after ctx cancellation).
func (m *Manager) Wait() { m.wg.Wait() }
