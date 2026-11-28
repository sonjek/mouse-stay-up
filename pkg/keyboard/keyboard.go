package keyboard

type Actions interface {
	LockKeyboard()
	UnlockKeyboard()
}

func NewController() *Controller {
	return NewKeyboardController()
}

// Locked reports whether the keyboard is currently locked.
func (c *Controller) Locked() bool {
	return c.KeyboardLocked.Load()
}
