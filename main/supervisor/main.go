package main

import (
	"context"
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

	const processorCount = 4
	wg := &sync.WaitGroup{}
	wg.Add(processorCount)

	lBan := log.With(slog.String("component", "ban-processor"))
	banProc, err := processor.NewBan(cfg, lBan)
	if err != nil {
		lBan.Error(ctx, "failed to create", err)
		return
	}
	lAddWord := log.With(slog.String("component", "add-word-processor"))
	addWordProc, err := processor.NewAddWord(cfg, lAddWord)
	if err != nil {
		lAddWord.Error(ctx, "failed to create", err)
		return
	}
	lFilter := log.With(slog.String("component", "filter-processor"))
	filterProc, err := processor.NewFilter(cfg, lFilter)
	if err != nil {
		lFilter.Error(ctx, "failed to create", err)
		return
	}
	lCensor := log.With(slog.String("component", "censor-processor"))
	censorProc, err := processor.NewCensor(cfg, lCensor)
	if err != nil {
		lCensor.Error(ctx, "failed to create", err)
		return
	}

	go func() {
		defer cancel()
		defer wg.Done()

		lBan.Info(ctx, "started")
		if err = banProc.Run(ctx); err != nil {
			lBan.Error(ctx, "failed to run", err)
			return
		}
		lBan.Info(ctx, "successfully finished")
	}()

	go func() {
		defer cancel()
		defer wg.Done()

		lAddWord.Info(ctx, "started")
		if err = addWordProc.Run(ctx); err != nil {
			lAddWord.Error(ctx, "failed to run", err)
			return
		}
		lAddWord.Info(ctx, "successfully finished")
	}()

	go func() {
		defer cancel()
		defer wg.Done()

		lFilter.Info(ctx, "started")
		if err := filterProc.Run(ctx); err != nil {
			lFilter.Error(ctx, "failed to run", err)
			return
		}
		lFilter.Info(ctx, "successfully finished")
	}()

	go func() {
		defer cancel()
		defer wg.Done()

		lCensor.Info(ctx, "started")
		if err := censorProc.Run(ctx); err != nil {
			lCensor.Error(ctx, "failed to run", err)
			return
		}
		lCensor.Info(ctx, "successfully finished")
	}()

	wg.Wait()
}
