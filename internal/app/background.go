package app

import (
	"context"
)

type backgroundTask struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func startBackgroundTask(run func(context.Context)) *backgroundTask {
	ctx, cancel := context.WithCancel(context.Background())
	task := &backgroundTask{
		cancel: cancel,
		done:   make(chan struct{}),
	}

	go func() {
		defer close(task.done)
		run(ctx)
	}()

	return task
}

func (t *backgroundTask) Stop(ctx context.Context) error {
	t.cancel()

	select {
	case <-t.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
