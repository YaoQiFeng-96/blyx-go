// Package crossclient is the game server's TCP client to the cross server
// (Java NettyCrossLifecycle + NettyCrossHandler + CrossContextManager).
package crossclient

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
)

const (
	maxFrameSize = 64 << 20
	syncTimeout  = 2 * time.Second
	retryDelay   = 3 * time.Second
	dialTimeout  = 2 * time.Second

	protoConnect      int32 = 101001
	protoPlayerCross  int32 = 101002
	protoJumpRequest  int32 = 101003
	protoJumpResponse int32 = 101004
	protoTips         int32 = 100001
)

// Handler receives messages pushed by the cross server. Callbacks run in
// their own goroutine (the client read loop never blocks on game logic).
type Handler interface {
	HandlePlayerCross(protoID int32, playerID int64, msgID int32, data []byte)
	HandleCross(protoID int32, data []byte)
	HandleToOtherRequest(fromPlayerID int64, fromServerID int32, toPlayerID int64, toServerID int32, msgID int32, protoID int32, data []byte)
	HandleToOtherResponse(fromPlayerID int64, fromServerID int32, toPlayerID int64, toServerID int32, msgID int32, protoID int32, data []byte)
	HandleTips(tips *pb.TipsMessage)
}

type tcpConn struct {
	net.Conn
	mu     sync.Mutex
	closed atomic.Bool
}

func (c *tcpConn) close() {
	if c.closed.Swap(true) {
		return
	}
	_ = c.Conn.Close()
}

func (c *tcpConn) writeFrame(payload []byte) error {
	if c.closed.Load() {
		return net.ErrClosed
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	buf := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(buf[:4], uint32(len(payload)))
	copy(buf[4:], payload)
	_, err := c.Conn.Write(buf)
	return err
}

func (c *tcpConn) writeWrapper(msgID, protoID int32, payload []byte) error {
	frame, err := proto.Marshal(&pb.MessageWrapper{Id: msgID, ProtoId: protoID, Data: payload})
	if err != nil {
		return err
	}
	return c.writeFrame(frame)
}

func readFrame(r io.Reader) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > maxFrameSize {
		return nil, errors.New("frame too large")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

type syncResult struct {
	protoID int32
	data    []byte
	err     error
}

// Client maintains the game server's connection to the cross server.
type Client struct {
	addr     string
	mainID   int32
	mergeIDs []int32
	handler  Handler

	mu    sync.RWMutex
	conn  *tcpConn
	ready bool

	pendingMu sync.Mutex
	pending   map[int64]chan *syncResult
	nextSync  atomic.Int64

	stopOnce sync.Once
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// New creates a client; call Start to begin connecting.
func New(addr string, mainServerID int32, mergeServerIDs []int32) *Client {
	return &Client{
		addr:     addr,
		mainID:   mainServerID,
		mergeIDs: append([]int32(nil), mergeServerIDs...),
		pending:  map[int64]chan *syncResult{},
		stopCh:   make(chan struct{}),
	}
}

// SetHandler wires the game-side cross handlers.
func (c *Client) SetHandler(h Handler) { c.handler = h }

// Start launches the reconnect loop.
func (c *Client) Start() {
	c.wg.Add(1)
	go c.run()
}

// Stop closes the connection and stops reconnecting.
func (c *Client) Stop() {
	c.stopOnce.Do(func() {
		close(c.stopCh)
		c.mu.Lock()
		if c.conn != nil {
			c.conn.close()
		}
		c.ready = false
		c.mu.Unlock()
	})
	c.wg.Wait()
}

func (c *Client) sleepStop(d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-c.stopCh:
		return false
	}
}

func (c *Client) run() {
	defer c.wg.Done()
	for {
		select {
		case <-c.stopCh:
			return
		default:
		}
		conn, err := net.DialTimeout("tcp", c.addr, dialTimeout)
		if err != nil {
			slog.Debug("cross connect failed", "addr", c.addr, "err", err)
			if !c.sleepStop(retryDelay) {
				return
			}
			continue
		}
		cc := &tcpConn{Conn: conn}
		c.mu.Lock()
		c.conn = cc
		c.ready = false
		c.mu.Unlock()

		// handshake (NettyCrossHandler.channelActive)
		reqData, _ := proto.Marshal(&pb.GameConnectConfirmRequest{
			MainServerId:   c.mainID,
			MergeServerIds: c.mergeIDs,
		})
		if err := cc.writeWrapper(0, protoConnect, reqData); err != nil {
			cc.close()
			if !c.sleepStop(retryDelay) {
				return
			}
			continue
		}
		c.readLoop(cc)
		cc.close()
		c.mu.Lock()
		if c.conn == cc {
			c.conn = nil
			c.ready = false
		}
		c.mu.Unlock()
		c.failPending(errors.New("cross connection closed"))
		if !c.sleepStop(retryDelay) {
			return
		}
	}
}

func (c *Client) readLoop(cc *tcpConn) {
	for {
		frame, err := readFrame(cc)
		if err != nil {
			select {
			case <-c.stopCh:
			default:
				slog.Info("cross connection lost", "err", err)
			}
			return
		}
		w := &pb.MessageWrapper{}
		if err := proto.Unmarshal(frame, w); err != nil {
			slog.Warn("cross client decode wrapper failed", "err", err)
			continue
		}
		c.dispatch(cc, w)
	}
}

func (c *Client) dispatch(cc *tcpConn, w *pb.MessageWrapper) {
	switch w.ProtoId {
	case protoConnect:
		resp := &pb.GameConnectConfirmResponse{}
		if err := proto.Unmarshal(w.Data, resp); err != nil {
			slog.Warn("cross confirm unmarshal failed", "err", err)
			return
		}
		c.mu.Lock()
		if c.conn == cc {
			c.ready = true
		}
		c.mu.Unlock()
		slog.Info("connected to cross server", "serverID", resp.GetServerId())
	case protoPlayerCross:
		pc := &pb.PlayerCrossWrapper{}
		if err := proto.Unmarshal(w.Data, pc); err != nil {
			slog.Warn("cross player wrapper unmarshal failed", "err", err)
			return
		}
		if pc.SyncId > 0 {
			c.deliverSync(pc.SyncId, &syncResult{protoID: pc.ProtoId, data: pc.Data})
			return
		}
		h := c.handler
		if h == nil {
			return
		}
		go func() {
			defer recoverCallback("playerCross")
			h.HandlePlayerCross(pc.ProtoId, pc.PlayerId, pc.Id, pc.Data)
		}()
	case protoJumpRequest:
		wr := &pb.PlayerToOtherRequestWrapper{}
		if err := proto.Unmarshal(w.Data, wr); err != nil {
			slog.Warn("cross jump request unmarshal failed", "err", err)
			return
		}
		h := c.handler
		if h == nil {
			return
		}
		go func() {
			defer recoverCallback("jumpRequest")
			h.HandleToOtherRequest(wr.FromPlayerId, wr.FromServerId, wr.ToPlayerId, wr.ToServerId, wr.Id, wr.ProtoId, wr.Data)
		}()
	case protoJumpResponse:
		wr := &pb.PlayerToOtherResponseWrapper{}
		if err := proto.Unmarshal(w.Data, wr); err != nil {
			slog.Warn("cross jump response unmarshal failed", "err", err)
			return
		}
		h := c.handler
		if h == nil {
			return
		}
		go func() {
			defer recoverCallback("jumpResponse")
			h.HandleToOtherResponse(wr.FromPlayerId, wr.FromServerId, wr.ToPlayerId, wr.ToServerId, wr.Id, wr.ProtoId, wr.Data)
		}()
	case protoTips:
		tips := &pb.TipsMessage{}
		_ = proto.Unmarshal(w.Data, tips)
		if h := c.handler; h != nil {
			h.HandleTips(tips)
		}
	default:
		h := c.handler
		if h == nil {
			return
		}
		protoID := w.ProtoId
		data := w.Data
		go func() {
			defer recoverCallback("cross")
			h.HandleCross(protoID, data)
		}()
	}
}

func recoverCallback(name string) {
	if r := recover(); r != nil {
		slog.Error("cross callback panic", "callback", name, "panic", r)
	}
}

func (c *Client) deliverSync(syncID int64, res *syncResult) {
	c.pendingMu.Lock()
	ch := c.pending[syncID]
	delete(c.pending, syncID)
	c.pendingMu.Unlock()
	if ch != nil {
		select {
		case ch <- res:
		default:
		}
	}
}

func (c *Client) failPending(err error) {
	c.pendingMu.Lock()
	pending := c.pending
	c.pending = map[int64]chan *syncResult{}
	c.pendingMu.Unlock()
	for _, ch := range pending {
		select {
		case ch <- &syncResult{err: err}:
		default:
		}
	}
}

func (c *Client) current() (*tcpConn, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn, c.ready
}

// Write sends a top-level MessageWrapper (CrossContextManager.write).
func (c *Client) Write(protoID int32, msg proto.Message) bool {
	cc, ready := c.current()
	if cc == nil || !ready {
		slog.Debug("cross not connected, drop write", "proto", protoID)
		return false
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return false
	}
	if err := cc.writeWrapper(0, protoID, data); err != nil {
		slog.Warn("cross write failed", "proto", protoID, "err", err)
		return false
	}
	return true
}

// WritePlayer sends a PlayerCrossWrapper for an async RPC.
func (c *Client) WritePlayer(playerID int64, msgID int32, protoID int32, msg proto.Message) bool {
	cc, ready := c.current()
	if cc == nil || !ready {
		slog.Debug("cross not connected, drop player write", "proto", protoID, "player", playerID)
		return false
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return false
	}
	wrapper := &pb.PlayerCrossWrapper{PlayerId: playerID, Id: msgID, ProtoId: protoID, Data: data}
	raw, err := proto.Marshal(wrapper)
	if err != nil {
		return false
	}
	if err := cc.writeWrapper(0, protoPlayerCross, raw); err != nil {
		slog.Warn("cross write player failed", "proto", protoID, "player", playerID, "err", err)
		return false
	}
	return true
}

// WritePlayerSync sends a PlayerCrossWrapper and waits for the response
// (CrossContext.writeSync + SyncMessageManager, 2000ms timeout). TipsMessage
// responses become a bizerr.Error like Java Asserts.
func (c *Client) WritePlayerSync(playerID int64, msgID int32, protoID int32, msg proto.Message, resp proto.Message) error {
	cc, ready := c.current()
	if cc == nil || !ready {
		return bizerr.New(bizerr.RequestFailed)
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	syncID := c.nextSync.Add(1)
	ch := make(chan *syncResult, 1)
	c.pendingMu.Lock()
	c.pending[syncID] = ch
	c.pendingMu.Unlock()
	wrapper := &pb.PlayerCrossWrapper{PlayerId: playerID, Id: msgID, ProtoId: protoID, Data: data, SyncId: syncID}
	raw, err := proto.Marshal(wrapper)
	if err != nil {
		c.removePending(syncID)
		return err
	}
	if err := cc.writeWrapper(0, protoPlayerCross, raw); err != nil {
		c.removePending(syncID)
		return bizerr.New(bizerr.RequestFailed)
	}
	timer := time.NewTimer(syncTimeout)
	defer timer.Stop()
	select {
	case res := <-ch:
		if res.err != nil {
			return res.err
		}
		if res.protoID == protoTips {
			tips := &pb.TipsMessage{}
			if err := proto.Unmarshal(res.data, tips); err != nil {
				return bizerr.New(bizerr.RequestFailed)
			}
			return bizerr.New(tips.GetCode(), tips.GetParams()...)
		}
		if resp != nil {
			if err := proto.Unmarshal(res.data, resp); err != nil {
				return err
			}
		}
		return nil
	case <-timer.C:
		c.removePending(syncID)
		return bizerr.New(bizerr.RequestFailed)
	case <-c.stopCh:
		c.removePending(syncID)
		return bizerr.New(bizerr.RequestFailed)
	}
}

func (c *Client) removePending(syncID int64) {
	c.pendingMu.Lock()
	delete(c.pending, syncID)
	c.pendingMu.Unlock()
}

// JumpRequest sends PlayerToOtherRequestWrapper (CrossContextManager.jumpRequest).
func (c *Client) JumpRequest(fromPlayerID int64, fromServerID int32, toPlayerID int64, toServerID int32, msgID int32, protoID int32, msg proto.Message) bool {
	cc, ready := c.current()
	if cc == nil || !ready {
		slog.Debug("cross not connected, drop jump request", "proto", protoID)
		return false
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return false
	}
	wrapper := &pb.PlayerToOtherRequestWrapper{
		FromPlayerId: fromPlayerID, FromServerId: fromServerID,
		ToPlayerId: toPlayerID, ToServerId: toServerID,
		Id: msgID, ProtoId: protoID, Data: data,
	}
	raw, err := proto.Marshal(wrapper)
	if err != nil {
		return false
	}
	if err := cc.writeWrapper(0, protoJumpRequest, raw); err != nil {
		slog.Warn("cross jump request write failed", "proto", protoID, "err", err)
		return false
	}
	return true
}

// JumpResponse sends PlayerToOtherResponseWrapper (CrossContextManager.jumpResponse).
func (c *Client) JumpResponse(fromPlayerID int64, fromServerID int32, toPlayerID int64, toServerID int32, msgID int32, protoID int32, msg proto.Message) bool {
	cc, ready := c.current()
	if cc == nil || !ready {
		slog.Debug("cross not connected, drop jump response", "proto", protoID)
		return false
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return false
	}
	wrapper := &pb.PlayerToOtherResponseWrapper{
		FromPlayerId: fromPlayerID, FromServerId: fromServerID,
		ToPlayerId: toPlayerID, ToServerId: toServerID,
		Id: msgID, ProtoId: protoID, Data: data,
	}
	raw, err := proto.Marshal(wrapper)
	if err != nil {
		return false
	}
	if err := cc.writeWrapper(0, protoJumpResponse, raw); err != nil {
		slog.Warn("cross jump response write failed", "proto", protoID, "err", err)
		return false
	}
	return true
}

var _ = fmt.Sprintf
var _ = protoTips
