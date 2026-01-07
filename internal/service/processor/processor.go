package processor

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/lovoo/goka"

	"github.com/talx-hub/goph-nadzor/internal/config"
	"github.com/talx-hub/goph-nadzor/internal/constant"
	entitiesv1 "github.com/talx-hub/goph-nadzor/internal/gen/v1/entities"
	eventsv1 "github.com/talx-hub/goph-nadzor/internal/gen/v1/events"
	"github.com/talx-hub/goph-nadzor/internal/logger"
	"github.com/talx-hub/goph-nadzor/internal/mapper"
	"github.com/talx-hub/goph-nadzor/internal/model"
	"github.com/talx-hub/goph-nadzor/internal/transport"
)

func NewBan(cfg *config.Config, log *logger.Logger) (*goka.Processor, error) {
	banCB := func(g goka.Context, msg interface{}) {
		ctx := g.Context()
		log.Info(ctx, "ban event received")
		log.Info(ctx, "persist",
			slog.String("key", g.Key()),
		)

		blockEvent, ok := msg.(*eventsv1.BlockUser)
		if !ok {
			log.Error(ctx,
				"ban event processing failed",
				errors.New("failed to cast message to *eventsv1.BlockUser"),
				slog.String("message-type", fmt.Sprintf("%T", msg)),
			)
			return
		}

		var modelBlocked model.SetBlockedUsers
		blocked := g.Value()
		if blocked == nil {
			modelBlocked = make(model.SetBlockedUsers)
		} else {
			entityBlocked, ok := blocked.(*entitiesv1.SetBlockedUsers)
			if !ok {
				log.Error(ctx,
					"ban event processing failed",
					errors.New("failed to cast g.Value() to *entitiesv1.SetBlockedUsers"),
					slog.String("got type", fmt.Sprintf("%T", g.Value())),
				)
				return
			}
			modelBlocked = mapper.BlockedUsersFromProto(entityBlocked)
		}
		modelBlocked[blockEvent.GetUserId()] = true

		g.SetValue(mapper.BlockedUsersToProto(modelBlocked))
		log.Info(ctx,
			"ban event processed",
			slog.String("blocked user", *blockEvent.UserId),
			slog.String("blocked by", *blockEvent.BlockedById),
		)
	}

	g := goka.DefineGroup(
		constant.GroupUsersBlocked,
		goka.Input(
			constant.TopicUsersBlocked,
			transport.NewProtoCodec(func() *eventsv1.BlockUser {
				return &eventsv1.BlockUser{}
			}),
			banCB),
		goka.Persist(
			transport.NewProtoCodec(func() *entitiesv1.SetBlockedUsers {
				return &entitiesv1.SetBlockedUsers{}
			}),
		))

	p, err := goka.NewProcessor(cfg.Brokers, g)
	if err != nil {
		return nil, fmt.Errorf("failed to create processor: %w", err)
	}

	return p, nil
}

func NewAddWord(cfg *config.Config, log *logger.Logger) (*goka.Processor, error) {
	addWordCB := func(g goka.Context, msg interface{}) {
		ctx := g.Context()
		log.Info(ctx, "add word event received")
		log.Info(ctx, "persist",
			slog.String("key", g.Key()),
		)

		wordEvent, ok := msg.(*eventsv1.CensorWord)
		if !ok {
			log.Error(ctx,
				"add word event processing failed",
				errors.New("failed to cast message to *eventsv1.CensorWord"),
				slog.String("message-type", fmt.Sprintf("%T", msg)),
			)
			return
		}

		var modelCensored model.SetCensoredWords
		censored := g.Value()
		if censored == nil {
			modelCensored = make(model.SetCensoredWords)
		} else {
			entityBlocked, ok := censored.(*entitiesv1.SetCensoredWords)
			if !ok {
				log.Error(ctx,
					"add word event processing failed",
					errors.New("failed to cast g.Value() to *entitiesv1.SetCensoredWords"),
					slog.String("got type", fmt.Sprintf("%T", g.Value())),
				)
				return
			}
			modelCensored = mapper.CensoredWordsFromProto(entityBlocked)
		}
		modelCensored[wordEvent.GetWord()] = true

		g.SetValue(mapper.CensoredWordsToProto(modelCensored))
		log.Info(ctx,
			"add word event processed",
			slog.String("censored word", *wordEvent.Word),
		)
	}

	g := goka.DefineGroup(
		constant.GroupWordsCensored,
		goka.Input(constant.TopicWordsCensored,
			transport.NewProtoCodec(func() *eventsv1.CensorWord {
				return &eventsv1.CensorWord{}
			}),
			addWordCB),
		goka.Persist(
			transport.NewProtoCodec(func() *entitiesv1.SetCensoredWords {
				return &entitiesv1.SetCensoredWords{}
			}),
		),
	)

	p, err := goka.NewProcessor(cfg.Brokers, g)
	if err != nil {
		return nil, fmt.Errorf("failed to create processor: %w", err)
	}

	return p, nil
}

func NewFilter(cfg *config.Config, log *logger.Logger) (*goka.Processor, error) {
	filterCB := func(g goka.Context, msg interface{}) {
		ctx := g.Context()
		log.Info(ctx, "message received")

		message, ok := msg.(*eventsv1.SendMessage)
		if !ok {
			log.Error(ctx,
				"message processing failed",
				errors.New("failed to cast message to *eventsv1.SendMessage"),
				slog.String("got type", fmt.Sprintf("%T", msg)),
				slog.Any("message", msg),
			)
			return
		}
		log.Info(ctx, "lookup",
			slog.String("lookup_key", *message.RecipientId),
			slog.String("processor_key", g.Key()),
		)

		emit := func(msg *eventsv1.SendMessage) {
			g.Emit(constant.TopicMessagesFiltered, g.Key(), msg)
			log.Info(ctx, "message processed",
				slog.String("sender", message.GetUserId()),
				slog.String("recipient", message.GetRecipientId()),
			)
		}
		blockedListRaw := g.Lookup(constant.TableUsersBlocked, *message.RecipientId)
		if blockedListRaw == nil {
			emit(message)
			return
		}

		entityBlockedList, ok := blockedListRaw.(*entitiesv1.SetBlockedUsers)
		if !ok {
			log.Error(ctx,
				"message processing failed",
				errors.New("failed to cast blocked users from context"),
				slog.String("want type", "*entitiesv1.SetBlockedUsers"),
				slog.String("got type", fmt.Sprintf("%T", blockedListRaw)),
			)
			return
		}

		blockedList := mapper.BlockedUsersFromProto(entityBlockedList)
		if blockedList[*message.UserId] {
			log.Info(ctx, "message discarded",
				slog.String("recipient", message.GetRecipientId()),
				slog.String("sender", message.GetUserId()),
			)
			return
		}
		emit(message)
	}

	g := goka.DefineGroup(
		constant.GroupMessagesFiltered,
		goka.Input(
			constant.TopicMessages,
			transport.NewProtoCodec(func() *eventsv1.SendMessage {
				return &eventsv1.SendMessage{}
			}),
			filterCB),
		goka.Lookup(
			constant.TableUsersBlocked,
			transport.NewProtoCodec(func() *entitiesv1.SetBlockedUsers {
				return &entitiesv1.SetBlockedUsers{}
			})),
		goka.Output(
			constant.TopicMessagesFiltered,
			transport.NewProtoCodec(func() *eventsv1.SendMessage {
				return &eventsv1.SendMessage{}
			})),
	)

	p, err := goka.NewProcessor(cfg.Brokers, g)
	if err != nil {
		return nil, fmt.Errorf("failed to create processor: %w", err)
	}

	return p, nil
}

func NewCensor(cfg *config.Config, log *logger.Logger) (*goka.Processor, error) {
	censorCB := func(g goka.Context, msg interface{}) {
		ctx := g.Context()
		log.Info(ctx, "message received")

		message, ok := msg.(*eventsv1.SendMessage)
		if !ok {
			log.Error(ctx,
				"message processing failed",
				errors.New("failed to cast message to *eventsv1.SendMessage"),
				slog.String("got type", fmt.Sprintf("%T", msg)),
				slog.Any("message", msg),
			)
			return
		}

		emit := func(msg *eventsv1.SendMessage) {
			g.Emit(constant.TopicMessagesCensored, g.Key(), msg)
			log.Info(ctx, "message processed",
				slog.String("sender", message.GetUserId()),
				slog.String("recipient", message.GetRecipientId()),
				slog.String("text", message.GetText()),
			)
		}

		censoredWordsSetRaw := g.Lookup(
			constant.TableWordsCensored, constant.GlobalKeyWordsCensored)
		if censoredWordsSetRaw == nil {
			emit(message)
			return
		}
		censoredWordsSet, ok := censoredWordsSetRaw.(*entitiesv1.SetCensoredWords)
		if !ok {
			log.Error(ctx,
				"message processing failed",
				errors.New("failed to cast censored words from context"),
				slog.String("want type", "*entitiesv1.SetCensoredWords"),
				slog.String("got type", fmt.Sprintf("%T", censoredWordsSetRaw)),
			)
			return
		}

		m := mapper.SendMessageFromProto(message)
		messageWords := strings.Split(m.Text, " ")
		censoredWords := make([]string, 0, len(messageWords))
		for _, word := range messageWords {
			if _, ok := censoredWordsSet.Words[word]; !ok {
				censoredWords = append(censoredWords, word)
				continue
			}
			censoredWords = append(censoredWords, strings.Repeat("*", len(word)))
		}
		censoredText := strings.Join(censoredWords, " ")
		m.Text = censoredText

		log.Info(ctx, "message processed",
			slog.String("sender", message.GetUserId()),
			slog.String("recipient", message.GetRecipientId()),
			slog.String("censored_text", m.Text),
		)
		emit(mapper.SendMessageToProto(m))
	}

	g := goka.DefineGroup(
		constant.GroupMessagesCensored,
		goka.Input(
			constant.TopicMessagesFiltered,
			transport.NewProtoCodec(func() *eventsv1.SendMessage {
				return &eventsv1.SendMessage{}
			}),
			censorCB,
		),
		goka.Lookup(
			constant.TableWordsCensored,
			transport.NewProtoCodec(func() *entitiesv1.SetCensoredWords {
				return &entitiesv1.SetCensoredWords{}
			}),
		),
		goka.Output(constant.TopicMessagesCensored,
			transport.NewProtoCodec(func() *eventsv1.SendMessage {
				return &eventsv1.SendMessage{}
			})),
	)

	p, err := goka.NewProcessor(cfg.Brokers, g)
	if err != nil {
		return nil, fmt.Errorf("failed to create processor: %w", err)
	}

	return p, nil
}
