// Package pbmap resolves the game protocol id of a protobuf message.
//
// Every game message in proto/src declares a nested enum:
//
//	message LoginRequest {
//		enum Proto {UNKNOWN = 0; ID = 200001;}
//		...
//	}
//
// The Java server uses <Message>.Proto.ID.getNumber() as the wrapper proto_id.
// We read the same value from the protobuf descriptor, so no extra codegen is
// needed when protos change.
package pbmap

import (
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var cache sync.Map // protoreflect.FullName -> int32 (0 means not declared)

// ProtoID returns the protocol id declared by the message's nested Proto.ID enum.
func ProtoID(m proto.Message) (int32, bool) {
	if m == nil {
		return 0, false
	}
	md := m.ProtoReflect().Descriptor()
	if v, ok := cache.Load(md.FullName()); ok {
		id := v.(int32)
		return id, id != 0
	}
	id := protoIDFromDesc(md)
	cache.Store(md.FullName(), id)
	return id, id != 0
}

func protoIDFromDesc(md protoreflect.MessageDescriptor) int32 {
	enums := md.Enums()
	for i := 0; i < enums.Len(); i++ {
		e := enums.Get(i)
		if e.Name() != "Proto" {
			continue
		}
		if v := e.Values().ByName("ID"); v != nil && v.Number() != 0 {
			return int32(v.Number())
		}
	}
	return 0
}
