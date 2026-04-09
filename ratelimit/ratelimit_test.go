package ratelimit

import (
	"testing"
	"time"
)

// newTestLimiter returns a RateLimiter with a controllable clock.
func newTestLimiter(limit int, duration time.Duration) (*RateLimiter, *time.Time) {
	current := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	rl := New(limit, duration)
	rl.now = func() time.Time { return current }
	return rl, &current
}

func TestAllow_UnderLimit(t *testing.T) {
	rl, _ := newTestLimiter(3, time.Minute)

	for i := 0; i < 3; i++ {
		if !rl.Allow("client1") {
			t.Fatalf("request %d should be allowed, got denied", i+1)
		}
	}
}

func TestAllow_ExceedsLimit(t *testing.T) {
	rl, _ := newTestLimiter(3, time.Minute)

	for i := 0; i < 3; i++ {
		rl.Allow("client1")
	}

	if rl.Allow("client1") {
		t.Fatal("request beyond limit should be denied, got allowed")
	}
}

func TestAllow_ResetsAfterWindow(t *testing.T) {
	rl, current := newTestLimiter(2, time.Minute)

	rl.Allow("client1")
	rl.Allow("client1")

	if rl.Allow("client1") {
		t.Fatal("request beyond limit should be denied before window resets")
	}

	// Advance time past the window.
	*current = current.Add(2 * time.Minute)

	if !rl.Allow("client1") {
		t.Fatal("request should be allowed after window resets")
	}
}

func TestAllow_IndependentKeys(t *testing.T) {
	rl, _ := newTestLimiter(1, time.Minute)

	if !rl.Allow("client1") {
		t.Fatal("first request for client1 should be allowed")
	}
	if rl.Allow("client1") {
		t.Fatal("second request for client1 should be denied")
	}

	// A different key has its own independent window.
	if !rl.Allow("client2") {
		t.Fatal("first request for client2 should be allowed")
	}
}

func TestAllow_LimitOfOne(t *testing.T) {
	rl, _ := newTestLimiter(1, time.Minute)

	if !rl.Allow("x") {
		t.Fatal("first request should be allowed")
	}
	if rl.Allow("x") {
		t.Fatal("second request should be denied")
	}
}
