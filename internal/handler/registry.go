// Package handler is the Go counterpart of the Java @PlayerCmd handlers
// (e.g. module/player/PlayerHandler).
package handler

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/YaoQiFeng-96/blyx-go/internal/pbmap"
)

// HandlerFunc handles one protocol request.
// Return a non-nil proto.Message to send it back as the response (same proto
// id and wrapper id as the request). Queued AfterResponse messages are pushed
// right after the response.
type HandlerFunc func(ctx *Context) (proto.Message, error)

// Entry is one registered protocol handler.
type Entry struct {
	ProtoID   int32
	NeedLogin bool
	Fn        HandlerFunc
	newMsg    func() proto.Message
}

// NewMessage creates a new empty request message of this entry's type.
func (e *Entry) NewMessage() (proto.Message, error) {
	if e.newMsg == nil {
		return nil, fmt.Errorf("no request factory for proto %d", e.ProtoID)
	}
	return e.newMsg(), nil
}

// Registry maps proto id -> handler.
type Registry struct {
	m  map[int32]*Entry
	rt Runtime
}

// NewRegistry creates an empty handler registry.
func NewRegistry() *Registry {
	return &Registry{m: make(map[int32]*Entry)}
}

// SetRuntime attaches the session runtime (implemented by gateway.Server).
func (r *Registry) SetRuntime(rt Runtime) { r.rt = rt }

// Runtime returns the attached session runtime.
func (r *Registry) Runtime() Runtime { return r.rt }

// Lookup finds the handler for a proto id.
func (r *Registry) Lookup(protoID int32) (*Entry, bool) {
	e, ok := r.m[protoID]
	return e, ok
}

// Len returns the number of registered handlers.
func (r *Registry) Len() int { return len(r.m) }

// Register binds a request message type to a handler. The proto id is derived
// from the message's nested Proto.ID enum. It panics on duplicate proto ids
// (programming error at startup).
func (r *Registry) Register(reqMsg proto.Message, needLogin bool, fn HandlerFunc) *Entry {
	id, ok := pbmap.ProtoID(reqMsg)
	if !ok || id == 0 {
		panic(fmt.Sprintf("register: cannot resolve proto id from %T", reqMsg))
	}
	if _, dup := r.m[id]; dup {
		panic(fmt.Sprintf("register: duplicate handler for proto id %d (%T)", id, reqMsg))
	}
	t := reqMsg.ProtoReflect().Type()
	e := &Entry{
		ProtoID:   id,
		NeedLogin: needLogin,
		Fn:        fn,
		newMsg:    func() proto.Message { return t.New().Interface() },
	}
	r.m[id] = e
	return e
}
