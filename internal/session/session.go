// Package session wraps one client WebSocket connection.
//
// It is the Go counterpart of the Java PlayerContext: it carries the transport,
// the logged-in player identity and helpers to push framed messages.
package session

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"

	"github.com/YaoQiFeng-96/blyx-go/internal/pbmap"
	"github.com/YaoQiFeng-96/blyx-go/internal/protocol"
)

// ErrClosed is returned when writing to a closed session.
var ErrClosed = errors.New("session closed")

const writeTimeout = 10 * time.Second

// Session is one client connection.
type Session struct {
	ID   uint64
	conn *websocket.Conn

	writeMu sync.Mutex
	closed  atomic.Bool

	mu          sync.RWMutex
	playerID    int64
	openID      string
	loggedIn    bool
	channelData []byte
	deviceType  string
	deviceID    string
	remoteIP    string
}

// New creates a session for an upgraded WebSocket connection.
func New(id uint64, conn *websocket.Conn, remoteIP string) *Session {
	return &Session{ID: id, conn: conn, remoteIP: remoteIP}
}

func (s *Session) RemoteIP() string { return s.remoteIP }

// SetPlayer binds the session to a logged-in player.
func (s *Session) SetPlayer(playerID int64, openID string) {
	s.mu.Lock()
	s.playerID = playerID
	s.openID = openID
	s.loggedIn = true
	s.mu.Unlock()
}

// ClearPlayer resets the player identity (used when the session ends).
func (s *Session) ClearPlayer() {
	s.mu.Lock()
	s.playerID = 0
	s.openID = ""
	s.loggedIn = false
	s.mu.Unlock()
}

func (s *Session) PlayerID() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.playerID
}

func (s *Session) OpenID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.openID
}

func (s *Session) LoggedIn() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.loggedIn
}

func (s *Session) SetChannelData(b []byte) {
	s.mu.Lock()
	s.channelData = b
	s.mu.Unlock()
}

func (s *Session) ChannelData() []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.channelData
}

func (s *Session) SetDevice(deviceType, deviceID string) {
	s.mu.Lock()
	s.deviceType = deviceType
	s.deviceID = deviceID
	s.mu.Unlock()
}

func (s *Session) DeviceType() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.deviceType
}

func (s *Session) DeviceID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.deviceID
}

// Send writes one framed message: wrapper id=msgID, proto id=protoID.
func (s *Session) Send(msgID, protoID int32, m proto.Message) error {
	payload, err := proto.Marshal(m)
	if err != nil {
		return err
	}
	data, err := protocol.EncodeWrapper(msgID, protoID, payload)
	if err != nil {
		return err
	}
	return s.SendRaw(data)
}

// SendRaw writes a pre-encoded binary frame.
func (s *Session) SendRaw(data []byte) error {
	if s.closed.Load() {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = s.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	return s.conn.WriteMessage(websocket.BinaryMessage, data)
}

// SendPush sends a server-initiated message (wrapper id = 0).
func (s *Session) SendPush(m proto.Message) error {
	protoID, ok := pbmap.ProtoID(m)
	if !ok {
		return fmt.Errorf("message %T has no Proto.ID", m)
	}
	return s.Send(0, protoID, m)
}

// SendResponse echoes the request's wrapper id and proto id.
func (s *Session) SendResponse(req *protocol.Request, m proto.Message) error {
	return s.Send(req.ID, req.ProtoID, m)
}

// ReadMessage reads the next WebSocket frame.
func (s *Session) ReadMessage() (int, []byte, error) {
	return s.conn.ReadMessage()
}

// SetReadDeadline sets the read deadline used for idle detection.
func (s *Session) SetReadDeadline(t time.Time) error {
	return s.conn.SetReadDeadline(t)
}

// Close closes the underlying connection once.
func (s *Session) Close() error {
	if s.closed.Swap(true) {
		return nil
	}
	return s.conn.Close()
}

func (s *Session) Closed() bool { return s.closed.Load() }
