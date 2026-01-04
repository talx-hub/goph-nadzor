package consts

import "github.com/lovoo/goka"

const (
	TopicMessages         goka.Stream = "messages"
	TopicUsersBlocked     goka.Stream = "users_blocked"
	TopicMessagesFiltered goka.Stream = "messages_filtered"

	GroupUsersBlocked     goka.Group = "users_blocked_group"
	GroupMessagesFiltered goka.Group = "messages_filtered_group"
)
