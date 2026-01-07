package constant

import "github.com/lovoo/goka"

const (
	GroupMessagesFiltered goka.Group = "messages_filtered_group"
	GroupMessagesCensored goka.Group = "messages_censored_group"
	GroupUsersBlocked     goka.Group = "users_blocked_group"
	GroupWordsCensored    goka.Group = "words_censored_group"

	TableWordsCensored goka.Table = "words_censored_group-table"
	TableUsersBlocked  goka.Table = "users_blocked_group-table"

	TopicMessages         goka.Stream = "messages"
	TopicMessagesCensored goka.Stream = "messages_censored"
	TopicMessagesFiltered goka.Stream = "messages_filtered"
	TopicUsersBlocked     goka.Stream = "users_blocked"
	TopicWordsCensored    goka.Stream = "words_censored"
)

const (
	GlobalKeyWordsCensored = "__global__"
)
