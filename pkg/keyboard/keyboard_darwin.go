//go:build darwin

package keyboard

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework Quartz
#include <Cocoa/Cocoa.h>
#include <Quartz/Quartz.h>
#include <stdatomic.h>

static CFMachPortRef eventTap = NULL;
static CFRunLoopSourceRef runLoopSource = NULL;
static CFRunLoopRef gRunLoop = NULL;
static atomic_bool lockActive = false;

CGEventRef myCGEventCallback(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
    if (type == kCGEventTapDisabledByTimeout) {
        // macOS disables a tap that is too slow. Re-enable it while the lock
        // is active, otherwise the keyboard silently unlocks.
        if (atomic_load(&lockActive) && eventTap) {
            CGEventTapEnable(eventTap, true);
        }
        return event;
    }
    if (type == kCGEventTapDisabledByUserInput) {
        // macOS disables the tap when secure input is engaged (e.g. the lock
        // screen). The lock must yield so the user can type the password —
        // do not re-enable, and pass the event through.
        atomic_store(&lockActive, false);
        return event;
    }
    return NULL; // Block all keyboard events
}

// Creates the tap and run-loop source on the current thread, returns 0 on
// success, 1 on failure. Does not run the loop — caller must invoke
// runEventLoop() on the same thread.
int createEventTap() {
    eventTap = CGEventTapCreate(
        kCGHIDEventTap,
        kCGHeadInsertEventTap,
        kCGEventTapOptionDefault,
        CGEventMaskBit(kCGEventKeyDown) | CGEventMaskBit(kCGEventFlagsChanged),
        myCGEventCallback,
        NULL
    );
    if (!eventTap) {
        fprintf(stderr, "Failed to create event tap\n");
        return 1;
    }

    runLoopSource = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, eventTap, 0);
    if (!runLoopSource) {
        fprintf(stderr, "Failed to create run loop source\n");
        CFRelease(eventTap);
        eventTap = NULL;
        return 1;
    }

    gRunLoop = CFRunLoopGetCurrent();
    CFRunLoopAddSource(gRunLoop, runLoopSource, kCFRunLoopCommonModes);
    CGEventTapEnable(eventTap, true);
    atomic_store(&lockActive, true);
    return 0;
}

void runEventLoop() {
    CFRunLoopRun();
}

// Safe to call from any thread.
void stopKeyboardLock() {
    atomic_store(&lockActive, false);
    if (eventTap) {
        CGEventTapEnable(eventTap, false);
    }
    if (gRunLoop) {
        CFRunLoopStop(gRunLoop);
    }
}

// Must be called on the same thread that ran runEventLoop().
void cleanupEventTap() {
    if (gRunLoop && runLoopSource) {
        CFRunLoopRemoveSource(gRunLoop, runLoopSource, kCFRunLoopCommonModes);
    }
    if (runLoopSource) {
        CFRelease(runLoopSource);
        runLoopSource = NULL;
    }
    if (eventTap) {
        CFRelease(eventTap);
        eventTap = NULL;
    }
    gRunLoop = NULL;
}
*/
import "C"

import (
	"log"
	"runtime"
	"sync"
	"sync/atomic"
)

type Controller struct {
	KeyboardLocked atomic.Bool
	mu             sync.Mutex
	started        chan int
	done           chan struct{}
}

func NewKeyboardController() *Controller {
	return &Controller{}
}

func (c *Controller) LockKeyboard() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.KeyboardLocked.Load() {
		return
	}

	c.KeyboardLocked.Store(true)
	c.started = make(chan int, 1)
	c.done = make(chan struct{})

	go func() {
		// The Cocoa run loop is thread-specific, so pin this goroutine to a
		// single OS thread.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(c.done)

		if rc := C.createEventTap(); rc != 0 {
			c.started <- int(rc)
			return
		}
		c.started <- 0

		C.runEventLoop()
		C.cleanupEventTap()
	}()

	if rc := <-c.started; rc != 0 {
		c.KeyboardLocked.Store(false)
		log.Print("keyboard: failed to start keyboard lock")
	}
}

func (c *Controller) UnlockKeyboard() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.KeyboardLocked.Load() {
		return
	}

	c.KeyboardLocked.Store(false)
	C.stopKeyboardLock()
	<-c.done
}
