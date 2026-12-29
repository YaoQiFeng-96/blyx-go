package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"

	"github.com/YaoQiFeng-96/blyx-go/internal/redisx"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
	"github.com/YaoQiFeng-96/blyx-go/internal/xjson"
)

// playerSnapshotJSON builds the Gson-compatible PlayerSnapshot pushed to
// Redis (Java PlayerService.onUpdate / start).
func playerSnapshotJSON(p *store.Player) string {
	snap := xjson.PlayerSnapshot{
		ID:       p.ID,
		Nick:     p.Nick,
		Level:    p.Level,
		Fighting: p.Fighting,
		Head:     p.Head,
		Online:   p.Online,
		ServerID: p.ServerID,
		Image:    p.Image,
	}
	b, err := json.Marshal(snap)
	if err != nil {
		return ""
	}
	return string(b)
}

func playerRedisKey(serverID int32) string {
	return "player:" + strconv.Itoa(int(serverID)) + ":players"
}

func (s *Service) syncPlayerSnapshot(p *store.Player) {
	if s.redis == nil || p == nil {
		return
	}
	raw := playerSnapshotJSON(p)
	if raw == "" {
		return
	}
	if err := s.redis.HSet(playerRedisKey(p.ServerID), strconv.FormatInt(p.ID, 10), raw); err != nil {
		slog.Debug("sync player snapshot to redis failed", "playerID", p.ID, "err", err)
	}
}

// InitPlayerSnapshotRedis ports PlayerService.start Redis import + onUpdate
// hook: existing players are pushed to player:<serverId>:players when the key
// is absent; later player updates (and inserts, for robustness) refresh the
// hash field immediately so the cross server can resolve nick/head/fighting.
func (s *Service) InitPlayerSnapshotRedis(ctx context.Context, r *redisx.Client) {
	if r == nil {
		return
	}
	s.redis = r
	s.players.SetOnChange(s.syncPlayerSnapshot)
	players, err := s.players.ListAll(ctx)
	if err != nil {
		slog.Error("player snapshot redis init: list players failed", "err", err)
		return
	}
	byServer := map[int32]map[string]string{}
	for _, p := range players {
		raw := playerSnapshotJSON(p)
		if raw == "" {
			continue
		}
		fields := byServer[p.ServerID]
		if fields == nil {
			fields = map[string]string{}
			byServer[p.ServerID] = fields
		}
		fields[strconv.FormatInt(p.ID, 10)] = raw
	}
	for sid, fields := range byServer {
		key := playerRedisKey(sid)
		exists, err := r.Exists(key)
		if err != nil {
			slog.Warn("player snapshot redis init: exists failed", "key", key, "err", err)
			continue
		}
		if exists {
			continue
		}
		if err := r.HSetMany(key, fields); err != nil {
			slog.Warn("player snapshot redis init: hmset failed", "key", key, "err", err)
			continue
		}
		slog.Info("loaded player snapshots to redis", "serverID", sid, "count", len(fields))
	}
}
