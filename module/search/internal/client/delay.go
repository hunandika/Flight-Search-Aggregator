package client

import (
	"context"
	"math/rand"
	"time"
)

// SleepRandom sleeps for a random duration in [minMs, maxMs] or returns ctx.Err().
func SleepRandom(ctx context.Context, minMs, maxMs int) error {
	if maxMs < minMs {
		maxMs = minMs
	}
	d := time.Duration(minMs+rand.Intn(maxMs-minMs+1)) * time.Millisecond
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
