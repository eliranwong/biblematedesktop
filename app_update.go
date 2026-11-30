package main

import (
	"context"
	"time"

	"BibleMateDesktop/internal/update"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// CheckAppUpdate compares this copy with the published zip for this system.
func (a *App) CheckAppUpdate() update.Status {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return update.Check(ctx, a.cfg.UserDir)
}

// ApplyAppUpdate downloads that zip and restarts onto it.
// An empty string means the swap has started.
func (a *App) ApplyAppUpdate() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := update.Apply(ctx, a.cfg.UserDir); err != nil {
		return err.Error()
	}
	go func() {
		time.Sleep(400 * time.Millisecond)
		if a.ctx != nil {
			runtime.Quit(a.ctx)
		}
	}()
	return ""
}
