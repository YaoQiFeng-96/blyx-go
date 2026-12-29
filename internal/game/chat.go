package game

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// Chat channels (proto enum PbChatChannel).
const (
	ChatChannelWorld int32 = 1 // 世界（本服）聊天
	ChatChannelCross int32 = 2 // 跨服聊天
	ChatChannelSys   int32 = 3 // 系统消息
)

// chatCDMillis is the chat cooldown (AbstractChatingToChannelService.markChatCd:
// now + 30000).
const chatCDMillis int64 = 30000

// ---------- SensitiveUtil ----------

// sensitiveMatcher ports org.gaming.ruler.util.SensitiveUtil (the word list
// part; no channel registers regex patterns in the current code so
// matchAnyPattern never matches and doubt is always false).
//
// SensitiveUtil splits each word into firstChar + rest; the rest strings are
// grouped by firstChar, deduplicated and sorted by length descending so the
// longest word wins. has() scans the text left to right and returns the first
// match (firstChar+rest).
type sensitiveMatcher struct {
	list map[string][]string
}

func newSensitiveMatcher(words []string) *sensitiveMatcher {
	m := &sensitiveMatcher{list: map[string][]string{}}
	seen := map[string]map[string]bool{}
	for _, w := range words {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		runes := []rune(w)
		first := string(runes[0])
		rest := string(runes[1:])
		if seen[first] == nil {
			seen[first] = map[string]bool{}
		}
		if seen[first][rest] {
			continue
		}
		seen[first][rest] = true
		m.list[first] = append(m.list[first], rest)
	}
	for first := range m.list {
		words := m.list[first]
		sort.SliceStable(words, func(i, j int) bool {
			return len([]rune(words[i])) > len([]rune(words[j]))
		})
	}
	return m
}

// has ports SensitiveUtil.has: the first sensitive word (firstChar+rest) in
// content, or ("", false).
func (m *sensitiveMatcher) has(content string) (string, bool) {
	if m == nil {
		return "", false
	}
	content = strings.TrimSpace(content)
	runes := []rune(content)
	for i := 0; i < len(runes); i++ {
		first := string(runes[i])
		words := m.list[first]
		if len(words) == 0 {
			continue
		}
		j := i + 1
		for _, w := range words {
			wr := []rune(w)
			if j+len(wr) > len(runes) {
				continue
			}
			if string(runes[j:j+len(wr)]) == w {
				return first + w, true
			}
		}
	}
	return "", false
}

// loadSensitiveMatcher ports SensitiveService.start for the CSV word list
// (M敏感词库表统计_SensitiveWords.csv: id, word; 5 header rows). Failure is
// non-fatal: an empty matcher is used and a warning is logged.
func loadSensitiveMatcher(csvPath string) *sensitiveMatcher {
	if csvPath == "" {
		return newSensitiveMatcher(nil)
	}
	path, err := design.FindTableFile(csvPath, "SensitiveWords")
	if err != nil {
		slog.Warn("sensitive words csv not found, sensitive filter disabled", "csvPath", csvPath, "err", err)
		return newSensitiveMatcher(nil)
	}
	f, err := os.Open(path)
	if err != nil {
		slog.Warn("open sensitive words csv failed, sensitive filter disabled", "path", path, "err", err)
		return newSensitiveMatcher(nil)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	words := make([]string, 0, 48000)
	for i := 0; ; i++ {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			slog.Warn("read sensitive words csv failed, sensitive filter disabled", "path", path, "err", err)
			return newSensitiveMatcher(nil)
		}
		if i < 5 || len(rec) < 2 {
			continue
		}
		if w := strings.TrimSpace(rec[1]); w != "" {
			words = append(words, w)
		}
	}
	slog.Info("sensitive words loaded", "count", len(words))
	return newSensitiveMatcher(words)
}

// ---------- chat state on Service ----------

// chatState holds the in-memory chat state mirroring Java's JVM-cached
// entities:
//   - history: ChatingToWorldService.hisChatDatas (max 100, non-doubt only,
//     not loaded from DB on startup);
//   - cds: PlayerDetail.chatCds (loaded lazily from player_detail.chat_cds;
//     markChatCd only mutates the cached entity and never calls update(detail),
//     so the DB row is not rewritten — same as Java).
type chatState struct {
	mu      sync.Mutex
	history []*pb.PbChatData
	cds     map[int64]map[int32]int64
}

// SetBroadcaster wires the gateway broadcast hook (Java
// PlayerContextManager.pushAll); wired by cmd/gameserver.
func (s *Service) SetBroadcaster(fn func(msg proto.Message)) { s.broadcaster = fn }

// pushToAll pushes an async message to every online session (Java
// PlayerContextManager.pushAll).
func (s *Service) pushToAll(msg proto.Message) {
	if s.broadcaster != nil {
		s.broadcaster(msg)
	}
}

// getChatCd ports AbstractChatingToChannelService.getChatCd.
func (s *Service) getChatCd(ctx context.Context, pid int64, channel int32) int64 {
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	if s.chat.cds == nil {
		s.chat.cds = map[int64]map[int32]int64{}
	}
	cds, ok := s.chat.cds[pid]
	if !ok {
		cds = map[int32]int64{}
		// Load the persisted map once (PlayerDetail JvmCache initial state).
		if detail, err := s.getPlayerDetailEntity(ctx, pid); err == nil && detail != nil {
			if raw := strings.TrimSpace(detail.ChatCdsJSON); raw != "" {
				var m map[int32]int64
				if json.Unmarshal([]byte(raw), &m) == nil {
					for k, v := range m {
						cds[k] = v
					}
				}
			}
		}
		s.chat.cds[pid] = cds
	}
	return cds[channel]
}

// markChatCd ports AbstractChatingToChannelService.markChatCd: store
// now+30000 for the channel in the cached PlayerDetail.chatCds and return it.
// Like Java the player_detail row is not updated.
func (s *Service) markChatCd(ctx context.Context, pid int64, channel int32) int64 {
	s.getChatCd(ctx, pid, channel) // ensure loaded
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	cd := time.Now().UnixMilli() + chatCDMillis
	s.chat.cds[pid][channel] = cd
	return cd
}

// ---------- ChatHandler ----------

// ChatChannelInfo ports ChatHandler.channelInfo (3600001): WORLD returns the
// in-memory history + chat cd; CROSS writes a ChatChannelInfoRequest RPC to the
// cross server and returns no immediate response (nil, nil); other channels
// return CHAT_CHANNEL_MISS(3600002) with the channel as param.
func (s *Service) ChatChannelInfo(ctx context.Context, pid int64, msgID int32, channel int32, targetID int64) (*pb.ChatChannelInfoResponse, error) {
	switch channel {
	case ChatChannelWorld:
		s.chat.mu.Lock()
		datas := make([]*pb.PbChatData, len(s.chat.history))
		copy(datas, s.chat.history)
		s.chat.mu.Unlock()
		return &pb.ChatChannelInfoResponse{
			Channel:   channel,
			TargetId:  targetID,
			ChatDatas: datas,
			ChatCd:    s.getChatCd(ctx, pid, channel),
		}, nil
	case ChatChannelCross:
		// ChatingToCrossService.getChatDatas writes a ChatChannelInfoRequest
		// to the cross server and returns null; the handler sends no response
		// (the cross server replies asynchronously).
		if s.cross == nil {
			slog.Warn("cross client not configured, drop cross channel info", "playerID", pid)
			return nil, nil
		}
		s.cross.WritePlayer(pid, msgID, int32(pb.ChatChannelInfoRequest_ID), &pb.ChatChannelInfoRequest{
			Channel:  ChatChannelCross,
			TargetId: targetID,
		})
		return nil, nil
	default:
		return nil, bizerr.New(bizerr.ChatChannelMiss, strconv.Itoa(int(channel)))
	}
}

// handleCrossChatToRpcResponse ports Game ChatHandler.chatTo(@CrossCmd,
// ChatToRpcResponse): build ChatToMessage and push to everyone (or only the
// speaker when doubt).
func (s *Service) handleCrossChatToRpcResponse(data []byte) {
	rpc := &pb.ChatToRpcResponse{}
	if err := proto.Unmarshal(data, rpc); err != nil {
		slog.Warn("chatTo rpc response unmarshal failed", "err", err)
		return
	}
	msg := &pb.ChatToMessage{
		Channel:  rpc.GetChannel(),
		TargetId: rpc.GetTargetId(),
		ChatData: rpc.GetChatData(),
	}
	if rpc.GetDoubt() {
		if rpc.GetChatData() != nil {
			s.pushToPlayer(rpc.GetChatData().GetSpeakerId(), msg)
		}
	} else {
		s.pushToAll(msg)
	}
}

// ChatSend ports ChatHandler.chatTo (3600002): rejects sensitive words
// (CHAT_HAS_SENSITIVE 3600001), dispatches to the channel, marks the cooldown
// and returns the channel + new chat_cd. matchAnyPattern has no patterns in the
// current server so doubt is always false.
func (s *Service) ChatSend(ctx context.Context, pid int64, channel int32, targetID int64, content string) (*pb.ChatToResponse, error) {
	if _, ok := s.sensitive.has(content); ok {
		return nil, bizerr.New(bizerr.ChatHasSensitive)
	}
	switch channel {
	case ChatChannelWorld:
		if err := s.chatToWorld(ctx, pid, content); err != nil {
			return nil, err
		}
	case ChatChannelCross:
		if err := s.chatToCross(ctx, pid, content); err != nil {
			return nil, err
		}
	default:
		return nil, bizerr.New(bizerr.ChatChannelMiss, strconv.Itoa(int(channel)))
	}
	cd := s.markChatCd(ctx, pid, channel)
	return &pb.ChatToResponse{Channel: channel, ChatCd: cd}, nil
}

// chatToCross ports ChatingToCrossService.chatTo: write ChatToRpcRequest to the
// cross server (no local push; the cross server sends back ChatToRpcResponse).
func (s *Service) chatToCross(ctx context.Context, pid int64, content string) error {
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return err
	}
	if player == nil {
		return bizerr.New(bizerr.PlayerNotExist, strconv.FormatInt(pid, 10))
	}
	if s.cross == nil {
		slog.Warn("cross client not configured, drop cross chat", "playerID", pid)
		return nil
	}
	req := &pb.ChatToRpcRequest{
		Channel:  ChatChannelCross,
		TargetId: 0,
		ChatData: &pb.PbChatData{
			SpeakerId:   player.ID,
			SpeakerNick: player.Nick,
			Head:        player.Head,
			Sex:         player.Sex,
			Content:     content,
			VipLevel:    player.VipLevel,
			Level:       player.Level,
		},
		Doubt:      false,
		OriContent: content,
	}
	s.cross.Write(int32(pb.ChatToRpcRequest_ID), req)
	return nil
}

// chatToWorld ports ChatingToWorldService.chatTo: insert the chat_world row,
// build PbChatData, append to history (max 100) and push ChatToMessage(3600003)
// to every online player (or only the speaker when doubt).
func (s *Service) chatToWorld(ctx context.Context, pid int64, content string) error {
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return err
	}
	if player == nil {
		return bizerr.New(bizerr.PlayerNotExist, strconv.FormatInt(pid, 10))
	}
	doubt := false
	row := &store.ChatWorld{
		SpeakerID:   player.ID,
		SpeakerNick: player.Nick,
		Head:        player.Head,
		Sex:         player.Sex,
		Content:     content,
		OriContent:  content,
		Doubt:       doubt,
		Level:       player.Level,
		VipLevel:    player.VipLevel,
	}
	if err := s.chatWorlds.Insert(ctx, row); err != nil {
		return err
	}
	pbChat := &pb.PbChatData{
		Id:          row.ID,
		SpeakerId:   row.SpeakerID,
		SpeakerNick: row.SpeakerNick,
		Head:        row.Head,
		Sex:         row.Sex,
		Content:     row.Content,
		VipLevel:    row.VipLevel,
		Level:       row.Level,
		Time:        row.InsertTime.UnixMilli(),
	}
	msg := &pb.ChatToMessage{Channel: ChatChannelWorld, TargetId: 0, ChatData: pbChat}
	if !doubt {
		s.chat.mu.Lock()
		s.chat.history = append(s.chat.history, pbChat)
		for len(s.chat.history) > 100 {
			s.chat.history = s.chat.history[1:]
		}
		s.chat.mu.Unlock()
		s.pushToAll(msg)
	} else {
		s.pushToPlayer(pid, msg)
	}
	return nil
}
