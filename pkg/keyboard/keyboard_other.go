//go:build !darwin

package keyboard

import (
	"fmt"
	"sync/atomic"
)

type Controller struct {
	KeyboardLocked atomic.Bool
}

func NewKeyboardController() *Controller {
	return &Controller{}
}

func (c *Controller) LockKeyboard() {
	c.KeyboardLocked.Store(true)
	fmt.Println("LockKeyboard called on non-macOS platform. No operation performed.")
}

func (c *Controller) UnlockKeyboard() {
	c.KeyboardLocked.Store(false)
	fmt.Println("UnlockKeyboard called on non-macOS platform. No operation performed.")
}
