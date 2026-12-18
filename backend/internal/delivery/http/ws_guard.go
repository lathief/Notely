package http

import (
	"math"
	"sync"
	"time"
)

// tokenBucket adalah rate limiter ringan per koneksi WebSocket (mis. 10 pesan/detik, burst 20).
type tokenBucket struct {
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func newTokenBucket(ratePerSec, burst int) *tokenBucket {
	return &tokenBucket{
		rate:   float64(ratePerSec),
		burst:  float64(burst),
		tokens: float64(burst),
		last:   time.Now(),
	}
}

func (tb *tokenBucket) Allow() bool {
	now := time.Now()
	elapsed := now.Sub(tb.last).Seconds()
	tb.last = now
	tb.tokens = math.Min(tb.burst, tb.tokens+elapsed*tb.rate)
	if tb.tokens < 1 {
		return false
	}
	tb.tokens--
	return true
}

// wsConnTracker membatasi jumlah koneksi WebSocket aktif per IP klien.
type wsConnTracker struct {
	mu     sync.Mutex
	counts map[string]int
	maxIP  int
}

func newWSConnTracker(maxPerIP int) *wsConnTracker {
	return &wsConnTracker{
		counts: make(map[string]int),
		maxIP:  maxPerIP,
	}
}

func (t *wsConnTracker) Acquire(ip string) bool {
	if t.maxIP <= 0 {
		return true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.counts[ip] >= t.maxIP {
		return false
	}
	t.counts[ip]++
	return true
}

func (t *wsConnTracker) Release(ip string) {
	if t.maxIP <= 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.counts[ip] <= 1 {
		delete(t.counts, ip)
		return
	}
	t.counts[ip]--
}

type lockoutEntry struct {
	failures    int
	lockedUntil time.Time
}

// verifyLockout menerapkan exponential lockout per slug catatan untuk menahan brute-force terdistribusi.
type verifyLockout struct {
	mu          sync.Mutex
	entries     map[string]*lockoutEntry
	threshold   int
	baseLockout time.Duration
	maxLockout  time.Duration
}

func newVerifyLockout(threshold int, baseLockout time.Duration) *verifyLockout {
	if threshold <= 0 {
		threshold = 5
	}
	if baseLockout <= 0 {
		baseLockout = 5 * time.Second
	}
	return &verifyLockout{
		entries:     make(map[string]*lockoutEntry),
		threshold:   threshold,
		baseLockout: baseLockout,
		maxLockout:  15 * time.Minute,
	}
}

// Remaining mengembalikan sisa durasi lockout untuk slug jika sedang terkunci.
func (l *verifyLockout) Remaining(slug string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[slug]
	if !ok {
		return 0
	}
	rem := time.Until(e.lockedUntil)
	if rem <= 0 {
		return 0
	}
	return rem
}

func (l *verifyLockout) RecordFailure(slug string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[slug]
	if !ok {
		e = &lockoutEntry{}
		l.entries[slug] = e
	}
	e.failures++
	if e.failures >= l.threshold {
		shift := e.failures - l.threshold
		if shift > 10 {
			shift = 10
		}
		d := l.baseLockout << shift
		if d > l.maxLockout {
			d = l.maxLockout
		}
		e.lockedUntil = time.Now().Add(d)
	}
}

func (l *verifyLockout) Reset(slug string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, slug)
}
