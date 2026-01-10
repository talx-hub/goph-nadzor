package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IBM/sarama"
	"github.com/gin-gonic/gin"
	"github.com/lovoo/goka"
	"google.golang.org/protobuf/proto"

	"github.com/talx-hub/goph-nadzor/internal/config"
	"github.com/talx-hub/goph-nadzor/internal/constant"
	eventsv1 "github.com/talx-hub/goph-nadzor/internal/gen/v1/events"
	"github.com/talx-hub/goph-nadzor/internal/logger"
	"github.com/talx-hub/goph-nadzor/internal/mapper"
	"github.com/talx-hub/goph-nadzor/internal/model"
	"github.com/talx-hub/goph-nadzor/internal/transport"
)

func main() {
	log := logger.New().With(slog.String("app-name", "agent"))

	cfg, err := config.New()
	if err != nil {
		log.Error(nil, "failed to load config", err)
		return
	}
	log.Info(nil, "config loaded", slog.Any("config", cfg))

	messageEmitter, err := newEmitter[*eventsv1.SendMessage](
		cfg,
		constant.TopicMessages,
		func() *eventsv1.SendMessage {
			return &eventsv1.SendMessage{}
		},
	)
	if err != nil {
		log.Error(context.Background(), "failed to create message emitter", err)
		return
	}
	defer func() {
		if err := messageEmitter.Close(); err != nil {
			log.Error(context.Background(), "failed to close message emitter", err)
		}
	}()

	blockUserEmitter, err := newEmitter[*eventsv1.BlockUser](
		cfg,
		constant.TopicUsersBlocked,
		func() *eventsv1.BlockUser {
			return &eventsv1.BlockUser{}
		},
	)
	if err != nil {
		log.Error(context.Background(), "failed to create ban emitter", err)
		return
	}
	defer func() {
		if err := blockUserEmitter.Close(); err != nil {
			log.Error(context.Background(), "failed to close message emitter", err)
		}
	}()

	wordCensorEmitter, err := newEmitter[*eventsv1.CensorWord](
		cfg,
		constant.TopicWordsCensored,
		func() *eventsv1.CensorWord { return &eventsv1.CensorWord{} },
	)
	if err != nil {
		log.Error(context.Background(), "failed to create ban emitter", err)
		return
	}
	defer func() {
		if err := wordCensorEmitter.Close(); err != nil {
			log.Error(context.Background(), "failed to close message emitter", err)
		}
	}()

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.POST("/message/send", func(c *gin.Context) {
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			log.Error(c, "failed to read request body", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}
		defer func() {
			if err := c.Request.Body.Close(); err != nil {
				log.Error(c, "failed to close request body", err)
			}
		}()

		var msg model.SendMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Error(c, "failed to unmarshal message", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}

		ctx, cancel := context.WithTimeout(c, 10*time.Second)
		defer cancel()
		err = messageEmitter.Emit(ctx, mapper.SendMessageToProto(&msg))
		if err != nil {
			log.Error(c, "failed to emit message", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}

		c.JSON(200, gin.H{"status": "ok"})
	})

	r.POST("/user/block", func(c *gin.Context) {
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			log.Error(c, "failed to read request body", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}
		defer func() {
			if err := c.Request.Body.Close(); err != nil {
				log.Error(c, "failed to close request body", err)
			}
		}()

		var msg model.BlockUser
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Error(c, "failed to unmarshal message", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}

		ctx, cancel := context.WithTimeout(c, 10*time.Second)
		defer cancel()
		err = blockUserEmitter.Emit(ctx, mapper.BlockUserToProto(&msg))
		if err != nil {
			log.Error(c, "failed to emit message", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}

		c.JSON(200, gin.H{"status": "ok"})
	})

	r.POST("/word/censor", func(c *gin.Context) {
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			log.Error(c, "failed to read request body", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}
		defer func() {
			if err := c.Request.Body.Close(); err != nil {
				log.Error(c, "failed to close request body", err)
			}
		}()

		var msg model.CensorWord
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Error(c, "failed to unmarshal message", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}

		ctx, cancel := context.WithTimeout(c, 10*time.Second)
		defer cancel()
		err = wordCensorEmitter.Emit(ctx, mapper.CensorWordToProto(&msg))
		if err != nil {
			log.Error(c, "failed to emit message", err)
			c.JSON(500, gin.H{"status": "error"})
			return
		}

		c.JSON(200, gin.H{"status": "ok"})
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r.Handler(),
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error(context.Background(),
				"server ListenAndServe() failed",
				err,
			)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info(context.Background(),
		"shutdown server...",
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error(ctx,
			"server.Shutdown() failed",
			err,
		)
	}
	log.Info(ctx, "agent finished")
}

type Emitter[T proto.Message] struct {
	emitter *goka.Emitter
}

func newEmitter[T proto.Message](
	cfg *config.Config,
	topic goka.Stream,
	newT func() T,
) (*Emitter[T], error) {
	gokaCfg := goka.DefaultConfig()
	gokaCfg.Version = sarama.V4_0_0_0

	gokaCfg.Producer.Timeout = 1 * time.Second
	gokaCfg.Producer.Retry.Max = 2
	gokaCfg.Producer.Retry.Backoff = 100 * time.Millisecond

	gokaCfg.Net.DialTimeout = 1 * time.Second
	gokaCfg.Net.ReadTimeout = 1 * time.Second
	gokaCfg.Net.WriteTimeout = 1 * time.Second

	emitter, err := goka.NewEmitter(
		cfg.Brokers,
		topic,
		transport.NewProtoCodec(newT),
		goka.WithEmitterProducerBuilder(
			goka.ProducerBuilderWithConfig(gokaCfg)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create emitter: %w", err)
	}

	return &Emitter[T]{
		emitter: emitter,
	}, nil
}

func (e *Emitter[T]) Close() error {
	if err := e.emitter.Finish(); err != nil {
		return fmt.Errorf("failed to finish emitter: %w", err)
	}
	return nil
}

func (e *Emitter[T]) Emit(ctx context.Context, msg any) error {
	var promise *goka.Promise
	var err error
	var key string
	switch v := msg.(type) {
	case *eventsv1.SendMessage:
		key = v.GetRecipientId()
	case *eventsv1.BlockUser:
		key = v.GetBlockedById()
	case *eventsv1.CensorWord:
		key = constant.GlobalKeyWordsCensored
	default:
		return fmt.Errorf("unknown message type: %T", msg)
	}
	promise, err = e.emitter.Emit(key, msg)
	if err != nil {
		return fmt.Errorf("failed to emit message: %w", err)
	}

	ch := make(chan error, 1)

	promise.Then(func(err error) {
		defer close(ch)
		ch <- err
	})

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ch:
		return err
	}
}
