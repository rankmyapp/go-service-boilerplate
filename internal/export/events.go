package export

import (
	"context"
	"time"
)

// ProgressEvent is sent while the (simulated) export runs.
type ProgressEvent struct {
	Percent int `json:"percent"`
}

// DoneEvent is sent once at the end.
type DoneEvent struct{}

const demoInterval = 200 * time.Millisecond

// streamDemo sends steps progress events, one per interval, then DoneEvent.
// It returns ctx.Err() as soon as the client leaves, or the send error.
func streamDemo(ctx context.Context, send func(any) error, steps int, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for i := range steps {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
		if err := send(ProgressEvent{Percent: (i + 1) * 100 / steps}); err != nil {
			return err
		}
	}
	return send(DoneEvent{})
}
