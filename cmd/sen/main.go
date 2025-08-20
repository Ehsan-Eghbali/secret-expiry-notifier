package main

import (
	"context"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/config"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/adapters/notifier/slack"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/adapters/provider/tlsprovider"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/app/service"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/observability"
)

// Entry-point wiring the hexagonal architecture (adapters -> app -> domain).
func main() {
	logger := observability.NewLogger()

	// Load 12-factor config from env.
	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Fatalf("config load error: %v", err)
	}

	logger.Infof("starting SEN interval=%s endpoints=%d warn=%d critical=%d panic=%d",
		cfg.Interval, len(cfg.Endpoints), cfg.WarnDays, cfg.CriticalDays, cfg.PanicDays)

	// Wire adapters.
	tlsProv := tlsprovider.NewFromConfig(cfg)
	notifiers := []service.Notifier{
		slack.New(cfg.SlackWebhookURL, logger),
	}

	// App service orchestrator.
	svc := service.NewScanService(cfg, tlsProv, notifiers, logger)

	// Graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Initial run.
	_ = svc.RunOnce(ctx)

	// Periodic loop.
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Infof("shutdown received, exiting")
			return
		case <-ticker.C:
			if err := svc.RunOnce(ctx); err != nil {
				logger.Errorf("scan run error: %v", err)
			}
		}
	}
}
