package handler

import (
	"google.golang.org/protobuf/proto"

	"github.com/YaoQiFeng-96/blyx-go/internal/protocol"
	"github.com/YaoQiFeng-96/blyx-go/internal/session"
)

// Runtime is implemented by gateway.Server and gives handlers control over
// sessions (player binding / logout / lookup).
type Runtime interface {
	// BindPlayer binds the session to the player, kicks an older session of
	// the same player (异地登录) and returns that old session if any.
	BindPlayer(sess *session.Session, playerID int64, openID string) *session.Session
	// RequestLogout sends LogoutMessage{type} to the session and closes it;
	// the disconnect bookkeeping runs exactly once with that logout type.
	RequestLogout(sess *session.Session, logoutType int32)
	// OnlineSession returns the session currently bound to playerID, if any.
	OnlineSession(playerID int64) *session.Session
}

// Context carries one request through a handler.
type Context struct {
	Sess *session.Session
	Req  *protocol.Request
	RT   Runtime

	after []proto.Message
}

// NewContext creates a handler context.
func NewContext(sess *session.Session, req *protocol.Request, rt Runtime) *Context {
	return &Context{Sess: sess, Req: req, RT: rt}
}

// Msg returns the decoded request message.
func (c *Context) Msg() proto.Message { return c.Req.Msg }

// AfterResponse queues messages to push to the client right after the main
// response (mirrors Java PlayerContext.write pushes done in internal messages).
func (c *Context) AfterResponse(msgs ...proto.Message) {
	c.after = append(c.after, msgs...)
}

// After returns the queued post-response messages.
func (c *Context) After() []proto.Message { return c.after }
