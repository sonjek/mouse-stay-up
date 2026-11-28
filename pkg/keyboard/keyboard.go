package keyboard

type Actions interface {
	LockKeyboard()
	UnlockKeyboard()
}

func NewController() *Controller {
	return NewKeyboardController()
}
