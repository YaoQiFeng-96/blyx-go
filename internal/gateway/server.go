// Package gateway is the WebSocket front end of the game server.
//
// It replaces the Java netty server (gaming-ruler NettySocketServer +
// WebSocketChannelInitializer + NettyHandler + PlayerActor mailbox):
//
//	client --binary frame--> gorilla/websocket --> per-session inbox channel
//	       --> worker goroutine (serial mailbox, like an Akka actor)
//	       --> handler.Registry[proto_id] --> response / pushes
package gateway

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/game"
	"github.com/YaoQiFeng-96/blyx-go/internal/handler"
	"github.com/YaoQiFeng-96/blyx-go/internal/protocol"
	"github.com/YaoQiFeng-96/blyx-go/internal/session"
)

const (
	maxFrameSize = 4 << 20 // 4MB
	inboxSize    = 256
)

// OnLogoutFunc is called exactly once when a session ends.
type OnLogoutFunc func(sess *session.Session, logoutType int32)

// TipsTextFunc resolves the DevTips text of a tips code from LanguageTips.
// ok is false when the code has no LanguageTips row.
type TipsTextFunc func(code int32) (text string, ok bool)

// connState is the server-side bookkeeping for one connection.
type connState struct {
	sess  *session.Session
	inbox chan *protocol.Request

	mu     sync.Mutex
	closed bool
	once   sync.Once
}

func (c *connState) enqueue(req *protocol.Request) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	select {
	case c.inbox <- req:
		return true
	default:
		return false
	}
}

func (c *connState) closeInbox() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		c.closed = true
		close(c.inbox)
	}
}

// Server is the WebSocket game gateway.
type Server struct {
	addr     string
	idle     time.Duration
	reg      *handler.Registry
	onLogout OnLogoutFunc
	tipsText TipsTextFunc
	upgrader websocket.Upgrader

	nextID atomic.Uint64

	mu          sync.Mutex
	conns       map[uint64]*connState
	logoutTypes map[uint64]int32
	online      map[int64]*session.Session

	listenAddr string
	httpSrv    *http.Server
	wg         sync.WaitGroup
}

// New creates a gateway server. idle is the reader idle timeout (0 disables it).
func New(addr string, idle time.Duration, reg *handler.Registry, onLogout OnLogoutFunc) *Server {
	s := &Server{
		addr:        addr,
		idle:        idle,
		reg:         reg,
		onLogout:    onLogout,
		conns:       make(map[uint64]*connState),
		logoutTypes: make(map[uint64]int32),
		online:      make(map[int64]*session.Session),
		upgrader: websocket.Upgrader{
			CheckOrigin:     func(r *http.Request) bool { return true },
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
		},
	}
	reg.SetRuntime(s)
	return s
}

// SetTipsText wires the LanguageTips lookup (Java TipsHelper.language +
// LanguageTipsCache.getText). It must be called before Start.
func (s *Server) SetTipsText(fn TipsTextFunc) { s.tipsText = fn }

func (s *Server) resolveTipsText(code int32, fallback string) string {
	if s.tipsText != nil {
		if text, ok := s.tipsText(code); ok {
			return text
		}
	}
	return fallback
}

// Start listens and serves WebSocket connections on addr.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.serveWS)
	s.listenAddr = ln.Addr().String()
	s.httpSrv = &http.Server{Handler: mux}
	go func() {
		if err := s.httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("gateway http server stopped", "err", err)
		}
	}()
	return nil
}

// Addr returns the actual listening address (useful in tests with port 0).
func (s *Server) Addr() string {
	if s.listenAddr != "" {
		return s.listenAddr
	}
	return s.addr
}

// Shutdown closes the listener and all sessions, waiting for workers.
func (s *Server) Shutdown(ctx context.Context) error {
	var err error
	if s.httpSrv != nil {
		err = s.httpSrv.Shutdown(ctx)
	}
	s.mu.Lock()
	conns := make([]*connState, 0, len(s.conns))
	for _, c := range s.conns {
		conns = append(conns, c)
	}
	s.mu.Unlock()
	for _, c := range conns {
		_ = c.sess.Close()
	}
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		return ctx.Err()
	}
	return err
}

func (s *Server) serveWS(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Warn("ws upgrade failed", "err", err)
		return
	}
	conn.SetReadLimit(maxFrameSize)
	id := s.nextID.Add(1)
	sess := session.New(id, conn, remoteHost(r.RemoteAddr))
	c := &connState{sess: sess, inbox: make(chan *protocol.Request, inboxSize)}

	s.mu.Lock()
	s.conns[id] = c
	s.mu.Unlock()

	slog.Info("connection opened", "sid", id, "ip", sess.RemoteIP())
	s.wg.Add(2)
	go s.worker(c)

	// readLoop runs in the http handler goroutine (like Netty's channelRead).
	s.readLoop(c)
	s.wg.Done()
}

func (s *Server) readLoop(c *connState) {
	defer s.endSession(c, game.LogoutConnectBreak)
	for {
		if s.idle > 0 {
			_ = c.sess.SetReadDeadline(time.Now().Add(s.idle))
		}
		mt, data, err := c.sess.ReadMessage()
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				s.endSession(c, game.LogoutIdleTooLong)
			} else if websocket.IsUnexpectedCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseNoStatusReceived) {
				slog.Info("connection read error", "sid", c.sess.ID, "err", err)
			}
			return
		}
		if mt != websocket.BinaryMessage {
			continue
		}
		w, err := protocol.DecodeWrapper(data)
		if err != nil {
			slog.Warn("decode wrapper failed", "sid", c.sess.ID, "err", err)
			continue
		}
		entry, ok := s.reg.Lookup(w.ProtoId)
		if !ok {
			slog.Warn("unknown proto id", "sid", c.sess.ID, "protoID", w.ProtoId)
			s.sendTips(c.sess, w.Id, bizerr.RequestFailed, nil, s.resolveTipsText(bizerr.RequestFailed, "未知协议"))
			continue
		}
		msg, err := entry.NewMessage()
		if err != nil {
			slog.Error("new request message failed", "protoID", w.ProtoId, "err", err)
			continue
		}
		if err := proto.Unmarshal(w.Data, msg); err != nil {
			slog.Warn("unmarshal request failed", "sid", c.sess.ID, "protoID", w.ProtoId, "err", err)
			s.sendTips(c.sess, w.Id, bizerr.RequestFailed, nil, s.resolveTipsText(bizerr.RequestFailed, "请求参数错误"))
			continue
		}
		req := &protocol.Request{ID: w.Id, ProtoID: w.ProtoId, Msg: msg, Raw: w.Data}
		if !c.enqueue(req) {
			slog.Warn("inbox full, drop request", "sid", c.sess.ID, "protoID", w.ProtoId)
		}
	}
}

func (s *Server) worker(c *connState) {
	defer s.wg.Done()
	for req := range c.inbox {
		s.handle(c, req)
	}
}

func (s *Server) handle(c *connState, req *protocol.Request) {
	sess := c.sess
	entry, ok := s.reg.Lookup(req.ProtoID)
	if !ok {
		return
	}
	// 与 Java @PlayerCmd(needLogin=true) 一致：未登录只允许 login / easyLogin
	if entry.NeedLogin && !sess.LoggedIn() {
		s.sendTips(sess, req.ID, bizerr.PlayerNotReady, nil, s.resolveTipsText(bizerr.PlayerNotReady, ""))
		return
	}
	ctx := handler.NewContext(sess, req, s.reg.Runtime())
	resp, err := entry.Fn(ctx)
	if err != nil {
		var be *bizerr.Error
		if errors.As(err, &be) {
			text := ""
			if custom, ok := be.CustomText(); ok {
				text = custom
			} else {
				text = s.resolveTipsText(be.Code, be.Text())
			}
			s.sendTips(sess, req.ID, be.Code, be.Params, text)
		} else {
			slog.Error("handle request failed", "sid", sess.ID, "protoID", req.ProtoID, "err", err)
			s.sendTips(sess, req.ID, bizerr.RequestFailed, nil, s.resolveTipsText(bizerr.RequestFailed, ""))
		}
		return
	}
	if resp != nil {
		if err := sess.SendResponse(req, resp); err != nil {
			slog.Warn("send response failed", "sid", sess.ID, "protoID", req.ProtoID, "err", err)
		}
	}
	for _, m := range ctx.After() {
		if err := sess.SendPush(m); err != nil {
			slog.Warn("send push failed", "sid", sess.ID, "err", err)
		}
	}
}

func (s *Server) sendTips(sess *session.Session, msgID, code int32, params []string, text string) {
	tips := &pb.TipsMessage{Code: code, Params: params, DevTips: text}
	if err := sess.Send(msgID, protocol.TipsProtoID, tips); err != nil {
		slog.Warn("send tips failed", "sid", sess.ID, "code", code, "err", err)
	}
}

// endSession runs the disconnect bookkeeping exactly once per session.
func (s *Server) endSession(c *connState, defaultType int32) {
	c.once.Do(func() {
		sess := c.sess
		playerID := sess.PlayerID()
		lt := defaultType

		s.mu.Lock()
		if t, ok := s.logoutTypes[sess.ID]; ok {
			lt = t
			delete(s.logoutTypes, sess.ID)
		}
		if playerID > 0 && s.online[playerID] == sess {
			delete(s.online, playerID)
		}
		delete(s.conns, sess.ID)
		s.mu.Unlock()

		c.closeInbox()
		_ = sess.Close()
		if s.onLogout != nil {
			s.onLogout(sess, lt)
		}
		slog.Info("connection closed", "sid", sess.ID, "playerID", playerID, "logoutType", lt)
		sess.ClearPlayer()
	})
}

func (s *Server) setLogoutType(sid uint64, t int32) {
	s.mu.Lock()
	if _, exists := s.logoutTypes[sid]; !exists {
		s.logoutTypes[sid] = t
	}
	s.mu.Unlock()
}

// ---- handler.Runtime implementation ----

// BindPlayer binds sess to playerID and kicks a previous session of the same
// player with LogoutMessage{type: ANOTHER_LOGIN} (异地登录).
func (s *Server) BindPlayer(sess *session.Session, playerID int64, openID string) *session.Session {
	sess.SetPlayer(playerID, openID)
	s.mu.Lock()
	old := s.online[playerID]
	s.online[playerID] = sess
	s.mu.Unlock()
	if old != nil && old != sess {
		slog.Info("another login, kick old session", "playerID", playerID, "oldSid", old.ID, "newSid", sess.ID)
		s.setLogoutType(old.ID, game.LogoutAnotherLogin)
		_ = old.SendPush(&pb.LogoutMessage{Type: game.LogoutAnotherLogin})
		_ = old.Close()
	}
	return old
}

// RequestLogout sends LogoutMessage{type} to sess and closes it.
func (s *Server) RequestLogout(sess *session.Session, logoutType int32) {
	s.setLogoutType(sess.ID, logoutType)
	_ = sess.SendPush(&pb.LogoutMessage{Type: logoutType})
	_ = sess.Close()
}

// RequestLogoutForbid sends LogoutMessage{type: FORBID, forbind_end_time} to
// sess and closes it (Java LogoutInternalMessage.forbidEndTime).
func (s *Server) RequestLogoutForbid(sess *session.Session, forbidEndTime int64) {
	s.setLogoutType(sess.ID, game.LogoutForbid)
	_ = sess.SendPush(&pb.LogoutMessage{Type: game.LogoutForbid, ForbindEndTime: forbidEndTime})
	_ = sess.Close()
}

// OnlineSession returns the session currently bound to playerID.
func (s *Server) OnlineSession(playerID int64) *session.Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.online[playerID]
}

// OnlinePlayerIDs returns the ids of all currently bound online players
// (Java PlayerContextManager.onlines).
func (s *Server) OnlinePlayerIDs() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]int64, 0, len(s.online))
	for pid := range s.online {
		out = append(out, pid)
	}
	return out
}

// BroadcastPush sends a push message to every currently bound online session
// (Java PlayerContextManager.pushAll). Failures are logged per session.
func (s *Server) BroadcastPush(msg proto.Message) {
	s.mu.Lock()
	sessions := make([]*session.Session, 0, len(s.online))
	for _, sess := range s.online {
		sessions = append(sessions, sess)
	}
	s.mu.Unlock()
	for _, sess := range sessions {
		if err := sess.SendPush(msg); err != nil {
			slog.Warn("broadcast push failed", "sid", sess.ID, "err", err)
		}
	}
}

func remoteHost(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return strings.TrimSpace(remoteAddr)
	}
	return host
}
