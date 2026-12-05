package main

import (
	"errors"
	"testing"
	"time"
)

func TestRetrySucceedsAfterTransientFailures(t *testing.T) {
	calls := 0
	var slept []time.Duration
	err := retry(5, 2*time.Second, func(d time.Duration) { slept = append(slept, d) }, func() error {
		calls++
		if calls < 3 {
			return errors.New("belum siap")
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("err=%v calls=%d, want nil dan 3", err, calls)
	}
	if len(slept) != 2 || slept[0] != 2*time.Second {
		t.Fatalf("jeda = %v, want dua kali 2s (tidak tidur setelah berhasil)", slept)
	}
}

func TestRetryGivesUpAndReturnsLastError(t *testing.T) {
	calls := 0
	var slept int
	last := errors.New("percobaan terakhir")
	err := retry(3, time.Second, func(time.Duration) { slept++ }, func() error {
		calls++
		if calls == 3 {
			return last
		}
		return errors.New("lain")
	})
	if !errors.Is(err, last) || calls != 3 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
	if slept != 2 {
		t.Fatalf("tidur %d kali, want 2 (tidak tidur setelah percobaan terakhir)", slept)
	}
}

func TestRetrySucceedsImmediatelyWithoutSleeping(t *testing.T) {
	if err := retry(3, time.Hour, func(time.Duration) { t.Fatal("tidak boleh tidur") }, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
}
