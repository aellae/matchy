// Package ratelimit counts recent attempts, in memory.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows a number of attempts per key within a period.
type Limiter struct {
	max    int
	period time.Duration
	now    func() time.Time

	mu        sync.Mutex
	attempts  map[string][]time.Time
	nextSweep time.Time
}

// New builds a Limiter that allows max attempts per period.
func New(limit int, period time.Duration, now func() time.Time) *Limiter {
	return &Limiter{max: limit, period: period, now: now, attempts: map[string][]time.Time{}}
}

// Allow counts an attempt and reports whether it is within the limit. Refused
// attempts don't count, so waiting always helps.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	recent := l.recent(key, now)
	if len(recent) >= l.max {
		l.attempts[key] = recent
		return false
	}
	l.attempts[key] = append(recent, now)
	return true
}

// Forget clears a key, for example after the right password.
func (l *Limiter) Forget(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

func (l *Limiter) recent(key string, now time.Time) []time.Time {
	all := l.attempts[key]
	for len(all) > 0 && now.Sub(all[0]) >= l.period {
		all = all[1:]
	}
	return all
}

// sweep drops old keys once per period, so that the map can't grow forever.
func (l *Limiter) sweep(now time.Time) {
	if now.Before(l.nextSweep) {
		return
	}
	l.nextSweep = now.Add(l.period)
	for key := range l.attempts {
		if len(l.recent(key, now)) == 0 {
			delete(l.attempts, key)
		}
	}
}
