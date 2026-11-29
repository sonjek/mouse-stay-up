package main

import (
	"context"
	"fmt"
	"os"

	"github.com/sonjek/mouse-stay-up/internal/config"
	"github.com/sonjek/mouse-stay-up/internal/mouse"
	"github.com/sonjek/mouse-stay-up/internal/tray"
	"github.com/sonjek/mouse-stay-up/pkg/keyboard"
)

func main() {
	ctx := context.Background()

	conf, err := config.NewConfig()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "mouse-stay-up:", err)
		os.Exit(1)
	}

	mc := mouse.NewController(conf)
	kc := keyboard.NewController()
	trayIcon := tray.NewTray(ctx, mc, kc, conf)
	trayIcon.Run()
}
