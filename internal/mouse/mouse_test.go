package mouse

import (
	"errors"
	"testing"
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
		ok := moveWithRetry(func(relX, relY int) error {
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
				t.Errorf("attempt %d: move called with (%d, %d), want (%d, %d)", i+1, calls[i][0], calls[i][1], w[0], w[1])
			}
		}
	})

	t.Run("stops early when offsets halve to zero", func(t *testing.T) {
		calls := 0
		ok := moveWithRetry(func(relX, relY int) error {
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
		ok := moveWithRetry(func(relX, relY int) error {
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
