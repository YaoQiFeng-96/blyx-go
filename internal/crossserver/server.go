// Package crossserver is the Go rewrite of x1-cross-server: it accepts TCP
// connections from game servers (4-byte big-endian length framed MessageWrapper
// protobufs), routes player cross RPCs, holds the cross chat history and runs
// the cross-server arena season.
package crossserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/config"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/redisx"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

type crossGroupState struct {
	row     *store.CrossGroup
	servers map[int32]bool
	merges  map[int32]bool
}

func (g *crossGroupState) sortedServers() []int32 {
	out := make([]int32, 0, len(g.servers))
	for id := range g.servers {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func encodeInt32Set(set map[int32]bool) string {
	out := make([]int32, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	b, _ := json.Marshal(out)
	return string(b)
}

func decodeInt32Set(raw string) map[int32]bool {
	set := map[int32]bool{}
	if raw == "" {
		return set
	}
	var list []int32
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return set
	}
	for _, id := range list {
		set[id] = true
	}
	return set
}

// Server is the cross server runtime.
type Server struct {
	cfg    *config.Config
	db     *sql.DB
	tables *design.Tables
	redis  *redisx.Client

	gameServers   *store.GameServerRepo
	crossGroups   *store.CrossGroupRepo
	crossGroupSys *store.CrossGroupSystemRepo
	arenaRankers  *store.ArenaRankerRepo
	arenaSeasons  *store.ArenaSeasonRepo
	arenaSystems  *store.ArenaSystemRepo
	chatCrossRepo *store.ChatCrossRepo

	ln     net.Listener
	events chan func()
	done   chan struct{}
	once   sync.Once
	wg     sync.WaitGroup

	connMu sync.Mutex
	conns  map[*crossConn]bool

	// dispatcher-loop-owned state:
	contexts      map[int32]*gameContext
	groups        map[int32]*crossGroupState
	gameGroupMap  map[int32]int32
	arenaContexts map[int32]*arenaContext
	chatQueues    map[int32][]*pb.PbChatData
}

// New builds the cross server.
func New(cfg *config.Config, db *sql.DB, tables *design.Tables, redis *redisx.Client) *Server {
	if tables == nil {
		tables = &design.Tables{}
	}
	s := &Server{
		cfg:           cfg,
		db:            db,
		tables:        tables,
		redis:         redis,
		gameServers:   store.NewGameServerRepo(db),
		crossGroups:   store.NewCrossGroupRepo(db),
		crossGroupSys: store.NewCrossGroupSystemRepo(db),
		arenaRankers:  store.NewArenaRankerRepo(db),
		arenaSeasons:  store.NewArenaSeasonRepo(db),
		arenaSystems:  store.NewArenaSystemRepo(db),
		chatCrossRepo: store.NewChatCrossRepo(db),
		events:        make(chan func(), 1024),
		done:          make(chan struct{}),
		conns:         map[*crossConn]bool{},
		contexts:      map[int32]*gameContext{},
		groups:        map[int32]*crossGroupState{},
		gameGroupMap:  map[int32]int32{},
		arenaContexts: map[int32]*arenaContext{},
		chatQueues:    map[int32][]*pb.PbChatData{},
	}
	return s
}

func (s *Server) loop() {
	defer s.wg.Done()
	for {
		select {
		case fn := <-s.events:
			fn()
		case <-s.done:
			for {
				select {
				case fn := <-s.events:
					fn()
				default:
					return
				}
			}
		}
	}
}

func (s *Server) enqueue(fn func()) {
	select {
	case s.events <- fn:
	case <-s.done:
	}
}

func (s *Server) runSync(fn func()) {
	ch := make(chan struct{})
	s.enqueue(func() {
		defer close(ch)
		fn()
	})
	<-ch
}

// Start loads state, listens on the cross TCP port and starts the arena timer.
func (s *Server) Start() error {
	s.wg.Add(1)
	go s.loop()
	s.runSync(s.loadStart)

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", s.cfg.CrossPort))
	if err != nil {
		close(s.done)
		s.wg.Wait()
		return err
	}
	s.ln = ln
	s.wg.Add(1)
	go s.acceptLoop()
	s.wg.Add(1)
	go s.timerLoop()
	slog.Info("cross server started", "port", s.cfg.CrossPort, "serverID", s.cfg.CrossServerID)
	return nil
}

// Stop stops the listener, connections and dispatcher.
func (s *Server) Stop() {
	s.once.Do(func() {
		close(s.done)
		if s.ln != nil {
			_ = s.ln.Close()
		}
		s.connMu.Lock()
		for c := range s.conns {
			c.close()
		}
		s.connMu.Unlock()
	})
	s.wg.Wait()
}

func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			select {
			case <-s.done:
				return
			default:
				slog.Warn("cross accept failed", "err", err)
				continue
			}
		}
		cc := &crossConn{Conn: conn}
		gc := &gameContext{server: s, cc: cc, merges: map[int32]bool{}}
		s.connMu.Lock()
		s.conns[cc] = true
		s.connMu.Unlock()
		s.wg.Add(1)
		go s.readLoop(gc)
	}
}

func (s *Server) readLoop(gc *gameContext) {
	defer s.wg.Done()
	defer func() {
		gc.cc.close()
		s.connMu.Lock()
		delete(s.conns, gc.cc)
		s.connMu.Unlock()
		s.enqueue(func() { s.removeContext(gc) })
	}()
	for {
		frame, err := readFrame(gc.cc)
		if err != nil {
			select {
			case <-s.done:
			default:
				slog.Info("cross connection closed", "err", err)
			}
			return
		}
		wrapper := &pb.MessageWrapper{}
		if err := proto.Unmarshal(frame, wrapper); err != nil {
			slog.Warn("cross decode wrapper failed", "err", err)
			continue
		}
		s.enqueue(func() { s.handleWrapper(gc, wrapper) })
	}
}

func (s *Server) timerLoop() {
	defer s.wg.Done()
	// Java LoopTask(ArenaTimer, 10000, initialDelay 0): run immediately, then
	// fixed delay 10s.
	s.enqueue(s.runArenaSchedule)
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.enqueue(s.runArenaSchedule)
		case <-s.done:
			return
		}
	}
}

// ---------- initial state ----------

func (s *Server) loadStart() {
	ctx := context.Background()
	groups, err := s.crossGroups.ListAll(ctx)
	if err != nil {
		slog.Error("cross load cross_group failed", "err", err)
	} else {
		for _, row := range groups {
			st := &crossGroupState{row: row, servers: decodeInt32Set(row.ServersJSON), merges: decodeInt32Set(row.MergeServersJSON)}
			s.groups[row.ID] = st
			for id := range st.servers {
				s.gameGroupMap[id] = row.ID
			}
			for id := range st.merges {
				s.gameGroupMap[id] = row.ID
			}
		}
		slog.Info("cross groups loaded", "count", len(groups))
	}
	s.loadArenaSeasons()
}

// ---------- cross groups ----------

func (s *Server) getCrossGroupID(gameServerID int32) int32 {
	return s.gameGroupMap[gameServerID]
}

func (s *Server) getCrossGroupByServer(gameServerID int32) *crossGroupState {
	gid, ok := s.gameGroupMap[gameServerID]
	if !ok {
		return nil
	}
	return s.groups[gid]
}

func (s *Server) getOrCreateGameServer(id int32) (*store.GameServer, error) {
	ctx := context.Background()
	row, err := s.gameServers.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if row != nil {
		return row, nil
	}
	row = &store.GameServer{ID: id, OpenTime: time.Now(), Open: false, MergeToServer: 0}
	if err := s.gameServers.Insert(ctx, row); err != nil {
		if store.IsDuplicateKey(err) {
			return s.gameServers.Get(ctx, id)
		}
		return nil, err
	}
	return row, nil
}

// joinToCrossGroup ports CrossGroupSystemService.joinToCrossGroup.
func (s *Server) joinToCrossGroup(gameServerID int32) {
	if _, ok := s.gameGroupMap[gameServerID]; ok {
		return
	}
	ctx := context.Background()
	groupId := int32(math.Ceil(float64(float32(gameServerID) / float32(32))))
	st := s.groups[groupId]
	if st == nil {
		row, err := s.crossGroups.Get(ctx, groupId)
		if err != nil {
			slog.Error("joinToCrossGroup get group failed", "group", groupId, "err", err)
			return
		}
		if row == nil {
			row = &store.CrossGroup{ID: groupId, ServersJSON: "[]", MergeServersJSON: "[]"}
			if err := s.crossGroups.Insert(ctx, row); err != nil && !store.IsDuplicateKey(err) {
				slog.Error("joinToCrossGroup insert group failed", "group", groupId, "err", err)
				return
			}
		}
		st = &crossGroupState{row: row, servers: decodeInt32Set(row.ServersJSON), merges: decodeInt32Set(row.MergeServersJSON)}
		s.groups[groupId] = st
	}
	st.servers[gameServerID] = true
	st.row.ServersJSON = encodeInt32Set(st.servers)
	st.row.MergeServersJSON = encodeInt32Set(st.merges)
	if err := s.crossGroups.Update(ctx, st.row); err != nil {
		slog.Error("joinToCrossGroup update failed", "server", gameServerID, "group", groupId, "err", err)
	}
	s.gameGroupMap[gameServerID] = st.row.ID
	slog.Info("server joined cross group", "server", gameServerID, "group", st.row.ID)
}

// ---------- inbound dispatch ----------

func (s *Server) handleWrapper(gc *gameContext, w *pb.MessageWrapper) {
	switch w.ProtoId {
	case protoGameConnect:
		req := &pb.GameConnectConfirmRequest{}
		if err := proto.Unmarshal(w.Data, req); err != nil {
			slog.Warn("cross connect unmarshal failed", "err", err)
			return
		}
		s.handleConnect(gc, req)
	case protoPlayerCross:
		wrapper := &pb.PlayerCrossWrapper{}
		if err := proto.Unmarshal(w.Data, wrapper); err != nil {
			slog.Warn("cross player wrapper unmarshal failed", "err", err)
			return
		}
		s.handlePlayerCross(gc, wrapper)
	case protoJumpRequest:
		wrapper := &pb.PlayerToOtherRequestWrapper{}
		if err := proto.Unmarshal(w.Data, wrapper); err != nil {
			slog.Warn("cross jump request unmarshal failed", "err", err)
			return
		}
		s.handleJump(gc, wrapper.ToServerId, protoJumpRequest, wrapper, wrapper.Id)
	case protoJumpResponse:
		wrapper := &pb.PlayerToOtherResponseWrapper{}
		if err := proto.Unmarshal(w.Data, wrapper); err != nil {
			slog.Warn("cross jump response unmarshal failed", "err", err)
			return
		}
		s.handleJump(gc, wrapper.ToServerId, protoJumpResponse, wrapper, wrapper.Id)
	case int32(pb.ChatToRpcRequest_ID):
		req := &pb.ChatToRpcRequest{}
		if err := proto.Unmarshal(w.Data, req); err != nil {
			slog.Warn("cross chatTo unmarshal failed", "err", err)
			return
		}
		s.chatTo(gc, req)
	case protoTips:
		tips := &pb.TipsMessage{}
		_ = proto.Unmarshal(w.Data, tips)
		slog.Warn("cross received tips from game", "server", gc.id, "code", tips.GetCode(), "tips", tips.GetDevTips())
	default:
		slog.Debug("cross unknown wrapper proto", "proto", w.ProtoId, "server", gc.id)
	}
}

func (s *Server) handleConnect(gc *gameContext, req *pb.GameConnectConfirmRequest) {
	slog.Info("收到游戏服的连接确认请求", "mainServerID", req.GetMainServerId())
	gc.id = req.GetMainServerId()
	gc.merges = map[int32]bool{}
	for _, id := range req.GetMergeServerIds() {
		if id <= 0 {
			continue
		}
		gc.merges[id] = true
	}
	gc.linked = true
	s.addContext(gc)

	if _, err := s.getOrCreateGameServer(gc.id); err != nil {
		slog.Error("cross connect get main game_server failed", "server", gc.id, "err", err)
	}
	for _, mergeID := range req.GetMergeServerIds() {
		if mergeID <= 0 {
			continue
		}
		row, err := s.getOrCreateGameServer(mergeID)
		if err != nil {
			slog.Error("cross connect get merge game_server failed", "server", mergeID, "err", err)
			continue
		}
		if row.MergeToServer == gc.id {
			continue
		}
		row.MergeToServer = gc.id
		if err := s.gameServers.Update(context.Background(), row); err != nil {
			slog.Error("cross connect update merge game_server failed", "server", mergeID, "err", err)
		}
	}
	s.joinToCrossGroup(gc.id)
	gc.write(protoGameConnect, &pb.GameConnectConfirmResponse{ServerId: gc.id})
}

func (s *Server) handleJump(gc *gameContext, toServerID int32, wireProtoID int32, msg proto.Message, msgID int32) {
	if !s.isLinking(toServerID) {
		tips := &pb.TipsMessage{
			Code:    10004,
			Params:  []string{strconv.Itoa(int(toServerID))},
			DevTips: s.resolveTips(10004, fmt.Sprintf("目标服务器%d未连接", toServerID)),
		}
		if gc != nil && gc.cc != nil {
			data, _ := proto.Marshal(tips)
			_ = gc.cc.writeWrapper(msgID, protoTips, data)
		}
		return
	}
	s.writeToServer(toServerID, wireProtoID, msg)
}

func (s *Server) handlePlayerCross(gc *gameContext, wrapper *pb.PlayerCrossWrapper) {
	var resp proto.Message
	var err error
	switch wrapper.ProtoId {
	case int32(pb.ArenaTopInfoRequest_ID):
		req := &pb.ArenaTopInfoRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.arenaTopInfo(gc, wrapper.PlayerId, req)
		}
	case int32(pb.ArenaResumeInfoRpcRequest_ID):
		req := &pb.ArenaResumeInfoRpcRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.arenaResumeInfo(gc, wrapper.PlayerId, req)
		}
	case int32(pb.ArenaInfoRpcRequest_ID):
		req := &pb.ArenaInfoRpcRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.arenaInfo(gc, wrapper.PlayerId, req)
		}
	case int32(pb.ArenaRefreshRpcRequest_ID):
		req := &pb.ArenaRefreshRpcRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.arenaRefresh(gc, wrapper.PlayerId, req)
		}
	case int32(pb.ArenaBattleEndRpcRequest_ID):
		req := &pb.ArenaBattleEndRpcRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.arenaBattleEnd(gc, wrapper.PlayerId, req)
		}
	case int32(pb.ArenaChallengeRobotRpcRequest_ID):
		req := &pb.ArenaChallengeRobotRpcRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.arenaChallengeRobot(gc, wrapper.PlayerId, req)
		}
	case int32(pb.ChatChannelInfoRequest_ID):
		req := &pb.ChatChannelInfoRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.chatChannelInfo(gc, wrapper.PlayerId, req)
		}
	case int32(pb.FriendInfoRequest_ID):
		req := &pb.FriendInfoRequest{}
		if e := proto.Unmarshal(wrapper.Data, req); e != nil {
			err = e
		} else {
			resp, err = s.friendTest(gc, wrapper.PlayerId, req)
		}
	default:
		slog.Warn("cross unknown player proto", "proto", wrapper.ProtoId, "player", wrapper.PlayerId)
		return
	}
	if err != nil {
		tips := s.tipsFromError(err)
		gc.writeToPlayer(wrapper.PlayerId, protoTips, tips, wrapper.Id, wrapper.SyncId)
		return
	}
	gc.writeToPlayer(wrapper.PlayerId, wrapper.ProtoId, resp, wrapper.Id, wrapper.SyncId)
}

func (s *Server) resolveTips(code int32, fallback string) string {
	if s.tables != nil && s.tables.LanguageTips != nil {
		lang := s.cfg.CrossLanguage
		if lang == "" {
			lang = "cn"
		}
		if text, ok := s.tables.LanguageTips.Lookup(lang, strconv.Itoa(int(code))); ok {
			return text
		}
	}
	return fallback
}

func (s *Server) tipsFromError(err error) *pb.TipsMessage {
	var be *bizerr.Error
	if errors.As(err, &be) {
		text := ""
		if custom, ok := be.CustomText(); ok {
			text = custom
		} else {
			text = s.resolveTips(be.Code, be.Text())
		}
		return &pb.TipsMessage{Code: be.Code, Params: be.Params, DevTips: text}
	}
	return &pb.TipsMessage{Code: bizerr.RequestFailed, DevTips: s.resolveTips(bizerr.RequestFailed, "")}
}

var _ = strings.TrimSpace
