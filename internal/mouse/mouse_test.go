package mouse

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRandomOffset(t *testing.T) {
	t.Run("retries while both axes are zero", func(t *testing.T) {
		values := []int{0, 0, 2, 0}
		i := 0
		gotX, gotY := randomOffset(func() int {
			v := values[i%len(values)]
			i++
			return v
		})
		if gotX != 2 || gotY != 0 {
			t.Errorf("randomOffset() = (%d, %d), want (2, 0)", gotX, gotY)
		}
		if gotX == 0 && gotY == 0 {
			t.Error("randomOffset() returned (0, 0), want at least one non-zero axis")
		}
	})
}

func TestMoveWithRetry(t *testing.T) {
	t.Run("returns true on first success", func(t *testing.T) {
		calls := 0
		ok := moveWithRetry(func(_, _ int) error {
			calls++
			return nil
		}, 8, -4)
		if !ok {
			t.Error("moveWithRetry() = false, want true")
		}
		if calls != 1 {
			t.Errorf("move called %d times, want 1", calls)
		}
	})

	t.Run("retries with halved offset after failure", func(t *testing.T) {
		var calls [][2]int
		attempts := 0
		ok := moveWithRetry(func(relX, relY int) error {
			attempts++
			calls = append(calls, [2]int{relX, relY})
			if attempts < 3 {
				return errors.New("rejected")
			}
			return nil
		}, 8, 4)
		if !ok {
			t.Error("moveWithRetry() = false, want true")
		}
		want := [][2]int{{8, 4}, {4, 2}, {2, 1}}
		if len(calls) != len(want) {
			t.Fatalf("move called %d times, want %d", len(calls), len(want))
		}
		for i, w := range want {
			if calls[i] != w {
				t.Errorf("attempt %d: move called with (%d, %d), want (%d, %d)",
					i+1, calls[i][0], calls[i][1], w[0], w[1])
			}
		}
	})

	t.Run("stops early when offsets halve to zero", func(t *testing.T) {
		calls := 0
		ok := moveWithRetry(func(_, _ int) error {
			calls++
			return errors.New("rejected")
		}, 2, 2)
		if ok {
			t.Error("moveWithRetry() = true, want false")
		}
		// Attempt 1: (2,2) fails -> halve to (1,1). Attempt 2: (1,1) fails ->
		// halve to (0,0) -> stop. 2 calls, not maxMoveAttempts.
		if calls != 2 {
			t.Errorf("move called %d times, want 2", calls)
		}
	})

	t.Run("gives up after maxMoveAttempts", func(t *testing.T) {
		calls := 0
		ok := moveWithRetry(func(_, _ int) error {
			calls++
			return errors.New("rejected")
		}, 8, 8)
		if ok {
			t.Error("moveWithRetry() = true, want false")
		}
		// Attempts: (8,8) fail -> (4,4) fail -> (2,2) fail -> loop ends.
		if calls != maxMoveAttempts {
			t.Errorf("move called %d times, want %d", calls, maxMoveAttempts)
		}
	})
}

func TestMoveIfIdle(t *testing.T) {
	t.Run("no move when position changed since last run", func(t *testing.T) {
		calls := 0
		moveCalled := false
		location := func() (int, int) {
			calls++
			return 10, 20
		}
		move := func(_, _ int) error {
			moveCalled = true
			return nil
		}
		gotX, gotY := moveIfIdle(location, move, 0, 0)
		if moveCalled {
			t.Error("move called, want no move (position changed)")
		}
		if calls != 1 {
			t.Errorf("location called %d times, want 1", calls)
		}
		if gotX != 10 || gotY != 20 {
			t.Errorf("moveIfIdle() = (%d, %d), want (10, 20)", gotX, gotY)
		}
	})

	t.Run("re-reads position after successful move", func(t *testing.T) {
		positions := [][2]int{{10, 10}, {12, 10}}
		calls := 0
		moveCalled := false
		location := func() (int, int) {
			p := positions[calls]
			calls++
			return p[0], p[1]
		}
		move := func(_, _ int) error {
			moveCalled = true
			return nil
		}
		gotX, gotY := moveIfIdle(location, move, 10, 10)
		if !moveCalled {
			t.Error("move not called, want move (position unchanged)")
		}
		if calls != 2 {
			t.Errorf("location called %d times, want 2", calls)
		}
		if gotX != 12 || gotY != 10 {
			t.Errorf("moveIfIdle() = (%d, %d), want (12, 10)", gotX, gotY)
		}
	})

	t.Run("does not re-read after failed move", func(t *testing.T) {
		calls := 0
		location := func() (int, int) {
			calls++
			return 10, 10
		}
		move := func(_, _ int) error {
			return errors.New("rejected")
		}
		gotX, gotY := moveIfIdle(location, move, 10, 10)
		if calls != 1 {
			t.Errorf("location called %d times, want 1", calls)
		}
		if gotX != 10 || gotY != 10 {
			t.Errorf("moveIfIdle() = (%d, %d), want (10, 10)", gotX, gotY)
		}
	})
}

func TestSleepCtx(t *testing.T) {
	t.Run("returns true after duration elapses", func(t *testing.T) {
		start := time.Now()
		if !sleepCtx(context.Background(), 20*time.Millisecond) {
			t.Error("sleepCtx() = false, want true")
		}
		if elapsed := time.Since(start); elapsed < 20*time.Millisecond {
			t.Errorf("sleepCtx() returned after %v, want at least 20ms", elapsed)
		}
	})

	t.Run("returns false when context is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if sleepCtx(ctx, time.Hour) {
			t.Error("sleepCtx() = true, want false")
		}
	})

	t.Run("returns false when context is cancelled mid-sleep", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(10 * time.Millisecond)
			cancel()
		}()
		if sleepCtx(ctx, time.Hour) {
			t.Error("sleepCtx() = true, want false")
		}
	})
}
