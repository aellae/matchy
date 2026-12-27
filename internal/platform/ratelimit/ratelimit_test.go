package ratelimit

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	now := time.Unix(0, 0)
	l := New(2, time.Minute, func() time.Time { return now })
	for range 2 {
		if !l.Allow("a") {
			t.Fatal("the first two attempts should pass")
		}
	}
	if l.Allow("a") {
		t.Error("the third attempt should be refused")
	}
	if !l.Allow("b") {
		t.Error("another key has its own limit")
	}
	now = now.Add(time.Minute)
	if !l.Allow("a") {
		t.Error("attempts should be possible again after the period")
	}
	if len(l.attempts) != 1 {
		t.Errorf("old keys should be gone, have %d", len(l.attempts))
	}
	l.Allow("a")
	l.Forget("a")
	if !l.Allow("a") {
		t.Error("a forgotten key starts afresh")
	}
}
