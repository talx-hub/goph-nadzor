package mapper

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/talx-hub/goph-nadzor/internal/gen/v1/events"
	"github.com/talx-hub/goph-nadzor/internal/model"
)

func SendMessageToProto(ms *model.SendMessage) *eventsv1.SendMessage {
	return &eventsv1.SendMessage{
		UserId:      &ms.SenderID,
		RecipientId: &ms.RecipientID,
		CreatedAt:   timestamppb.New(ms.CreatedAt),
		Text:        &ms.Text,
	}
}

func SendMessageFromProto(p *eventsv1.SendMessage) *model.SendMessage {
	return &model.SendMessage{
		SenderID:    p.GetUserId(),
		RecipientID: p.GetRecipientId(),
		Text:        p.GetText(),
		CreatedAt:   p.GetCreatedAt().AsTime(),
	}
}

func BlockUserToProto(ub *model.BlockUser) *eventsv1.BlockUser {
	return &eventsv1.BlockUser{
		UserId:      &ub.UserID,
		BlockedById: &ub.BlockedByID,
		BlockedAt:   timestamppb.New(ub.BlockedAt),
	}
}

func BlockUserFromProto(p *eventsv1.BlockUser) *model.BlockUser {
	return &model.BlockUser{
		UserID:      p.GetUserId(),
		BlockedByID: p.GetBlockedById(),
		BlockedAt:   p.GetBlockedAt().AsTime(),
	}
}

func CensorWordToProto(wc *model.CensorWord) *eventsv1.CensorWord {
	return &eventsv1.CensorWord{
		Word:       &wc.Word,
		CensoredAt: timestamppb.New(wc.CensoredAt),
	}
}

func CensorWordFromProto(p *eventsv1.CensorWord) *model.CensorWord {
	return &model.CensorWord{
		Word:       p.GetWord(),
		CensoredAt: p.GetCensoredAt().AsTime(),
	}
}
