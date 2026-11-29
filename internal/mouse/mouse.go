package mouse

import (
	"context"
	"log"
	"time"

	"github.com/go-vgo/robotgo"
	"github.com/sonjek/mouse-stay-up/internal/config"
	"github.com/sonjek/mouse-stay-up/internal/jitter"
	"github.com/sonjek/mouse-stay-up/internal/timewindow"
)

// maxMoveAttempts is the maximum number of move attempts per iteration.
// On each failed attempt (e.g. cursor at the screen edge) the offset is halved.
const maxMoveAttempts = 3

type Controller struct {
	conf         *config.Config
	lastX, lastY int
}

func NewController(conf *config.Config) *Controller {
	return &Controller{
		conf: conf,
	}
}

func (c *Controller) MoveMouse(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	<-timer.C // prepare timer for Reset inside sleepCtx

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Check if the application is enabled
		if !c.conf.IsEnabled() {
			if !sleepCtx(ctx, timer, 10*time.Second) {
				return
			}
			continue
		}

		// Check if the current time is within working hours.
		// If not, there is no reason to move the cursor.
		if !timewindow.IsInWorkingHours(time.Now(), c.conf.GetWorkingHoursInterval()) {
			if !sleepCtx(ctx, timer, 1*time.Minute) {
				return
			}
			continue
		}

		// Get current mouse position
		curX, curY := robotgo.Location()

		// Check if the mouse position has changed since the previous run
		// If position has not changed, then move the cursor randomly (between -8px and 8px)
		if c.lastX == curX && c.lastY == curY {
			relX, relY := randomOffset(jitter.GetRandomOffset)
			moveWithRetry(moveCursor, relX, relY)
		}

		// Update last known mouse position
		c.lastX, c.lastY = robotgo.Location()

		// Sleep for a random duration for rendomizing the mouse movement delay
		if !sleepCtx(ctx, timer, jitter.GetRandomSleepDuration()) {
			return
		}
	}
}

// moveCursor moves the cursor relatively by (relX, relY).
func moveCursor(relX, relY int) error {
	return robotgo.MoveSmoothRelative(relX, relY)
}

// randomOffset returns a random offset guaranteed to have at least one non-zero
// axis, so the cursor actually moves. randOffset is the source of random values
// (jitter.GetRandomOffset in production).
func randomOffset(randOffset func() int) (int, int) {
	relX, relY := randOffset(), randOffset()
	for relX == 0 && relY == 0 {
		relX, relY = randOffset(), randOffset()
	}
	return relX, relY
}

// moveWithRetry attempts to move the cursor by (relX, relY). On each failure
// (e.g. cursor at the screen edge) the offset is halved and the move is retried,
// up to maxMoveAttempts attempts. It returns true if the move succeeded.
func moveWithRetry(move func(int, int) error, relX, relY int) bool {
	for attempt := 0; attempt < maxMoveAttempts; attempt++ {
		if err := move(relX, relY); err != nil {
			log.Printf("mouse: failed to move cursor (attempt %d): %v", attempt+1, err)
			relX /= 2
			relY /= 2
			if relX == 0 && relY == 0 {
				return false
			}
			continue
		}
		return true
	}
	return false
}

// sleepCtx blocks for the given duration or until ctx is cancelled.
// Returns true if sleep completed normally, false if the context was cancelled.
func sleepCtx(ctx context.Context, t *time.Timer, d time.Duration) bool {
	t.Reset(d)
	select {
	case <-ctx.Done():
		if !t.Stop() {
			<-t.C
		}
		return false
	case <-t.C:
		return true
	}
}
