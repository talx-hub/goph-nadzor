package mapper

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/talx-hub/goph-nadzor/internal/gen/v1/events"
	"github.com/talx-hub/goph-nadzor/internal/model"
)

func MessageSentToProto(ms *model.MessageSent) *eventsv1.MessageSent {
	return &eventsv1.MessageSent{
		UserId:      &ms.SenderID,
		RecipientId: &ms.RecipientID,
		CreatedAt:   timestamppb.New(ms.CreatedAt),
		Text:        &ms.Text,
	}
}

func MessageSentFromProto(p *eventsv1.MessageSent) *model.MessageSent {
	return &model.MessageSent{
		SenderID:    *p.UserId,
		RecipientID: *p.RecipientId,
		Text:        *p.Text,
		CreatedAt:   p.CreatedAt.AsTime(),
	}
}

func UserBlockedToProto(ub *model.UserBlocked) *eventsv1.UserBlocked {
	return &eventsv1.UserBlocked{
		UserId:      &ub.UserID,
		BlockedById: &ub.BlockedByID,
		BlockedAt:   timestamppb.New(ub.BlockedAt),
	}
}

func UserBlockedFromProto(p *eventsv1.UserBlocked) *model.UserBlocked {
	return &model.UserBlocked{
		UserID:      *p.UserId,
		BlockedByID: *p.BlockedById,
		BlockedAt:   p.BlockedAt.AsTime(),
	}
}

func UserUnblockedToProto(uub *model.UserUnblocked) *eventsv1.UserUnblocked {
	return &eventsv1.UserUnblocked{
		UserId:      &uub.UserID,
		UnblockedBy: &uub.UnblockedBy,
		UnblockedAt: timestamppb.New(uub.UnblockedAt),
	}
}

func UserUnblockedFromProto(p *eventsv1.UserUnblocked) *model.UserUnblocked {
	return &model.UserUnblocked{
		UserID:      *p.UserId,
		UnblockedBy: *p.UnblockedBy,
		UnblockedAt: p.UnblockedAt.AsTime(),
	}
}

func WordCensoredToProto(wc *model.WordCensored) *eventsv1.WordCensored {
	return &eventsv1.WordCensored{
		Word:       &wc.Word,
		CensoredAt: timestamppb.New(wc.CensoredAt),
	}
}

func WordCensoredFromProto(p *eventsv1.WordCensored) *model.WordCensored {
	return &model.WordCensored{
		Word:       *p.Word,
		CensoredAt: p.CensoredAt.AsTime(),
	}
}

func WordUncensoredToProto(wu *model.WordUncensored) *eventsv1.WordUncensored {
	return &eventsv1.WordUncensored{
		Word:         &wu.Word,
		UncensoredAt: timestamppb.New(wu.UncensoredAt),
	}
}

func WordUncensoredFromProto(p *eventsv1.WordUncensored) *model.WordUncensored {
	return &model.WordUncensored{
		Word:         *p.Word,
		UncensoredAt: p.UncensoredAt.AsTime(),
	}
}
