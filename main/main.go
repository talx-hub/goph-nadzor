package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"

	"github.com/talx-hub/goph-nadzor/internal/config"
	"github.com/talx-hub/goph-nadzor/internal/logger"
	"github.com/talx-hub/goph-nadzor/internal/service/processor"
)

func main() {
	log := logger.New()

	cfg, err := config.New()
	if err != nil {
		log.Error(context.Background(), "failed to load config", err)
		return
	}
	log.Info(context.Background(), "config loaded", slog.Any("config", cfg))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		wait := make(chan os.Signal, 1)
		signal.Notify(wait, os.Interrupt)
		<-wait
		cancel()
	}()

	const processorCount = 2
	wg := &sync.WaitGroup{}
	wg.Add(processorCount)
	errCh := make(chan error, processorCount)

	go func() {
		defer wg.Done()
		banProc, err := processor.NewBan(cfg)
		if err != nil {
			errCh <- fmt.Errorf("processor.NewBan(): %w", err)
			return
		}

		l := log.With(slog.String("component", "ban-processor"))
		l.Info("started")
		if err = banProc.Run(ctx); err != nil {
			errCh <- fmt.Errorf("banProc.Run(): %w", err)
			return
		}
		l.Info("successfully finished")
	}()

	go func() {
		defer wg.Done()
		filterProc, err := processor.NewFilter(cfg)
		if err != nil {
			errCh <- fmt.Errorf("processor.NewFilter(): %w", err)
			return
		}

		l := log.With(slog.String("component", "filter-processor"))
		l.Info("started")
		if err := filterProc.Run(ctx); err != nil {
			errCh <- fmt.Errorf("filterProc.Run(): %w", err)
			return
		}
		l.Info("successfully finished")
	}()

	go func() {
		wg.Wait()
		close(errCh)
	}()

	for err := range errCh {
		if err == nil {
			continue
		}
		log.Error(ctx, "component failed", err)
		cancel()
	}
}
