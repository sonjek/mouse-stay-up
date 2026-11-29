package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/sonjek/mouse-stay-up/internal/config"
	"github.com/sonjek/mouse-stay-up/internal/mouse"
	"github.com/sonjek/mouse-stay-up/internal/tray"
	"github.com/sonjek/mouse-stay-up/pkg/keyboard"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conf, err := config.NewConfig()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "mouse-stay-up:", err)
		return 1
	}

	mc := mouse.NewController(conf)
	kc := keyboard.NewController()
	trayIcon := tray.NewTray(ctx, mc, kc, conf)
	trayIcon.Run()

	// Safety net: the tray's onExit already unlocks the keyboard, but make
	// sure it is unlocked even if onExit did not run (e.g. systray failed
	// to start). UnlockKeyboard is a no-op when already unlocked.
	if kc.Locked() {
		kc.UnlockKeyboard()
	}

	return 0
}
