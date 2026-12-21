package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/maciejparol/goodput/internal/config"
	"github.com/maciejparol/goodput/internal/history"
)

const cleanupInterval = time.Hour

func cleanUpRegularly(ctx context.Context, store *history.Store, settings config.Config, log *slog.Logger) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		cleanUp(ctx, store, settings, log)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func cleanUp(ctx context.Context, store *history.Store, settings config.Config, log *slog.Logger) {
	for _, kept := range []struct {
		what   string
		days   int
		remove func(context.Context, time.Time) (int64, error)
	}{
		{"results", settings.ResultDays, store.DeleteResults},
		{"charts", settings.ChartDays, store.DeleteTraces},
	} {
		if kept.days == 0 {
			continue
		}
		deleted, err := kept.remove(ctx, time.Now().AddDate(0, 0, -kept.days))
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			log.ErrorContext(ctx, "cleanup failed", "of", kept.what, "error", err)
		case deleted > 0:
			log.InfoContext(ctx, "deleted what was too old", "of", kept.what, "count", deleted)
		}
	}
}
