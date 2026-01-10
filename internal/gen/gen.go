package gen

//go:generate protoc --proto_path=../.. --go_out=../.. --go_opt=module=github.com/talx-hub/goph-nadzor ../../proto/v1/events.proto
//go:generate protoc --proto_path=../.. --go_out=../.. --go_opt=module=github.com/talx-hub/goph-nadzor ../../proto/v1/entities.proto
