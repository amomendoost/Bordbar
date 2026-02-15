package utils

import (
	"math/rand"
	"time"
)

type Backoff struct {
	attempt    int
	baseDelay  time.Duration
	maxDelay   time.Duration
	maxRetries int
}

func NewBackoff(baseDelay, maxDelay time.Duration, maxRetries int) *Backoff {
	return &Backoff{
		baseDelay:  baseDelay,
		maxDelay:   maxDelay,
		maxRetries: maxRetries,
	}
}

func (b *Backoff) Next() time.Duration {
	if b.maxRetries > 0 && b.attempt >= b.maxRetries {
		return b.maxDelay
	}
	delay := b.baseDelay << uint(b.attempt)
	if delay > b.maxDelay {
		delay = b.maxDelay
	}
	// Add jitter: 75%-125% of delay
	jitter := time.Duration(rand.Int63n(int64(delay/2))) - delay/4
	delay += jitter
	b.attempt++
	return delay
}

func (b *Backoff) Reset() {
	b.attempt = 0
}

func (b *Backoff) Attempt() int {
	return b.attempt
}
