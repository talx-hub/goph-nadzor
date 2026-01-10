package transport

import (
	"fmt"

	"google.golang.org/protobuf/proto"
)

type ProtoCodec[T proto.Message] struct {
	newT func() T
}

func NewProtoCodec[T proto.Message](newT func() T) *ProtoCodec[T] {
	return &ProtoCodec[T]{newT: newT}
}

func (p *ProtoCodec[T]) Encode(value any) ([]byte, error) {
	v, ok := value.(T)
	if !ok {
		return nil, fmt.Errorf("value is not %T: %T", p.newT(), value)
	}

	blob, err := proto.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal proto: %w", err)
	}
	return blob, nil
}

func (p *ProtoCodec[T]) Decode(blob []byte) (any, error) {
	v := p.newT()

	if err := proto.Unmarshal(blob, v); err != nil {
		return nil, fmt.Errorf("failed to unmarshal proto: %w", err)
	}
	return v, nil
}
