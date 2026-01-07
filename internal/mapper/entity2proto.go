package mapper

import (
	entitiesv1 "github.com/talx-hub/goph-nadzor/internal/gen/v1/entities"
	"github.com/talx-hub/goph-nadzor/internal/model"
)

func BlockedUsersToProto(ms model.SetBlockedUsers) *entitiesv1.SetBlockedUsers {
	return &entitiesv1.SetBlockedUsers{
		Users: ms,
	}
}

func BlockedUsersFromProto(p *entitiesv1.SetBlockedUsers) model.SetBlockedUsers {
	set := model.SetBlockedUsers(p.Users)
	return set
}

func CensoredWordsToProto(cw model.SetCensoredWords) *entitiesv1.SetCensoredWords {
	return &entitiesv1.SetCensoredWords{
		Words: cw,
	}
}

func CensoredWordsFromProto(p *entitiesv1.SetCensoredWords) model.SetCensoredWords {
	set := model.SetCensoredWords(p.Words)
	return set
}
