package inputmode

import (
	"context"
	"iter"
	"time"
)

const pollInterval = 100 * time.Millisecond

func Watch(ctx context.Context) iter.Seq[State] {
	return func(yield func(State) bool) {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for ctx.Err() == nil {
			if state, _ := Get(); !yield(state) {
				return
			}
			select {
			case <-ctx.Done():
			case <-ticker.C:
			}
		}
	}
}
