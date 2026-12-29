package crossserver

import (
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
)

const (
	maxFrameSize = 64 << 20 // Java LengthFieldBasedFrameDecoder maxFrameLength 64MB

	protoGameConnect  int32 = 101001
	protoPlayerCross  int32 = 101002
	protoJumpRequest  int32 = 101003
	protoJumpResponse int32 = 101004
	protoTips         int32 = 100001
)

// crossConn wraps one accepted TCP connection with a serialized frame writer.
type crossConn struct {
	net.Conn
	mu     sync.Mutex
	closed atomic.Bool
}

func (c *crossConn) close() {
	if c.closed.Swap(true) {
		return
	}
	_ = c.Conn.Close()
}

// writeFrame writes 4-byte big-endian length + payload (LengthFieldPrepender).
func (c *crossConn) writeFrame(payload []byte) error {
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

func (c *crossConn) writeWrapper(msgID, protoID int32, payload []byte) error {
	frame, err := proto.Marshal(&pb.MessageWrapper{Id: msgID, ProtoId: protoID, Data: payload})
	if err != nil {
		return err
	}
	return c.writeFrame(frame)
}

func (c *crossConn) writeMessage(protoID int32, msg proto.Message) error {
	payload, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	return c.writeWrapper(0, protoID, payload)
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

// gameContext ports cross GameContext: one linked game server connection.
type gameContext struct {
	server *Server
	cc     *crossConn
	id     int32
	merges map[int32]bool
	closed atomic.Bool
	linked bool // handshake finished; state owned by dispatcher loop
}

func (g *gameContext) write(protoID int32, msg proto.Message) {
	if g == nil || g.closed.Load() {
		return
	}
	if err := g.cc.writeMessage(protoID, msg); err != nil {
		slog.Warn("cross write failed", "server", g.id, "proto", protoID, "err", err)
	}
}

func (g *gameContext) writeToPlayer(playerID int64, protoID int32, msg proto.Message, msgID int32, syncID int64) {
	if g == nil || g.closed.Load() {
		slog.Warn("cross writeToPlayer: context closed", "player", playerID, "proto", protoID)
		return
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return
	}
	wrapper := &pb.PlayerCrossWrapper{
		PlayerId: playerID,
		Id:       msgID,
		ProtoId:  protoID,
		Data:     data,
		SyncId:   syncID,
	}
	g.write(protoPlayerCross, wrapper)
}

func (g *gameContext) close() {
	if g == nil {
		return
	}
	g.closed.Store(true)
	g.cc.close()
}

// addContext registers a game context under its main server id and merge ids,
// closing any previous connection for the same ids.
func (s *Server) addContext(gc *gameContext) {
	old := map[*gameContext]bool{}
	if cur := s.contexts[gc.id]; cur != nil && cur != gc {
		old[cur] = true
	}
	s.contexts[gc.id] = gc
	for merge := range gc.merges {
		if cur := s.contexts[merge]; cur != nil && cur != gc {
			old[cur] = true
		}
		s.contexts[merge] = gc
	}
	for c := range old {
		c.closed.Store(true)
		_ = c.cc.Conn.Close()
		slog.Info("cross server connection replaced", "server", c.id)
	}
}

func (s *Server) removeContext(gc *gameContext) {
	if gc == nil {
		return
	}
	if s.contexts[gc.id] == gc {
		delete(s.contexts, gc.id)
	}
	for merge := range gc.merges {
		if s.contexts[merge] == gc {
			delete(s.contexts, merge)
		}
	}
	gc.closed.Store(true)
	gc.cc.close()
	slog.Info("game server disconnected from cross", "server", gc.id)
}

func (s *Server) isLinking(serverID int32) bool {
	gc := s.contexts[serverID]
	return gc != nil && !gc.closed.Load()
}

// writeToServer ports GameContextManager.writeTo(serverId, proto, msg).
func (s *Server) writeToServer(serverID int32, protoID int32, msg proto.Message) {
	gc := s.contexts[serverID]
	if gc == nil {
		slog.Error("cross writeTo: game server not linked", "server", serverID, "proto", protoID)
		return
	}
	gc.write(protoID, msg)
}

// writeToServers ports GameContextManager.writeTo(Collection<Integer>): stops
// at the first unlinked server (Java returns immediately).
func (s *Server) writeToServers(serverIDs []int32, protoID int32, msg proto.Message) {
	for _, id := range serverIDs {
		gc := s.contexts[id]
		if gc == nil {
			slog.Error("cross writeTo servers: game server not linked", "server", id, "proto", protoID)
			return
		}
		gc.write(protoID, msg)
	}
}
