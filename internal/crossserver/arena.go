package crossserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"sort"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
	"github.com/YaoQiFeng-96/blyx-go/internal/xjson"
)

// arenaRanker is the cross server's in-memory ArenaRanker (mirrors Java
// module.arena.model.ArenaRanker).
type arenaRanker struct {
	ID            int64
	CrossGroup    int32
	Season        int32
	PlayerID      int64
	Nick          string
	ServerID      int32
	Score         int64
	DailyRank     int32
	SeasonRank    int32
	Robot         bool
	RobotNick     string
	RobotImage    int32
	RobotHead     int32
	RobotFighting int64
	MonsterIDs    []int32
	HasFight      bool
	RobotCfg      int32
}

func rankerFromStore(a *store.ArenaRanker) *arenaRanker {
	r := &arenaRanker{
		ID: a.ID, CrossGroup: a.CrossGroup, Season: a.Season, PlayerID: a.PlayerID,
		Nick: a.Nick, ServerID: a.ServerID, Score: a.Score, DailyRank: a.DailyRank,
		SeasonRank: a.SeasonRank, Robot: a.Robot, RobotNick: a.RobotNick,
		RobotImage: a.RobotImage, RobotHead: a.RobotHead, RobotFighting: a.RobotFighting,
		HasFight: a.HasFight, RobotCfg: a.RobotCfg,
	}
	if a.MonsterIDsJSON != "" {
		_ = json.Unmarshal([]byte(a.MonsterIDsJSON), &r.MonsterIDs)
	}
	if r.MonsterIDs == nil {
		r.MonsterIDs = []int32{}
	}
	return r
}

func (r *arenaRanker) toStore() *store.ArenaRanker {
	ids := r.MonsterIDs
	if ids == nil {
		ids = []int32{}
	}
	b, _ := json.Marshal(ids)
	return &store.ArenaRanker{
		ID: r.ID, CrossGroup: r.CrossGroup, Season: r.Season, PlayerID: r.PlayerID,
		Nick: r.Nick, ServerID: r.ServerID, Score: r.Score, DailyRank: r.DailyRank,
		SeasonRank: r.SeasonRank, Robot: r.Robot, RobotNick: r.RobotNick,
		RobotImage: r.RobotImage, RobotHead: r.RobotHead, RobotFighting: r.RobotFighting,
		MonsterIDsJSON: string(b), HasFight: r.HasFight, RobotCfg: r.RobotCfg,
	}
}

func (s *Server) updateRankerRepo(r *arenaRanker) error {
	return s.arenaRankers.Update(context.Background(), r.toStore())
}

// arenaContext ports cross ArenaContext: a season and its TopList.
type arenaContext struct {
	serverRef *Server
	season    *store.ArenaSeason
	tops      []*arenaRanker // sorted: score desc, playerId asc
}

func arenaRankerLess(a, b *arenaRanker) bool {
	if a.Score != b.Score {
		return a.Score > b.Score
	}
	return a.PlayerID < b.PlayerID
}

func (c *arenaContext) insert(r *arenaRanker) int {
	idx := sort.Search(len(c.tops), func(i int) bool { return !arenaRankerLess(c.tops[i], r) })
	c.tops = append(c.tops, nil)
	copy(c.tops[idx+1:], c.tops[idx:])
	c.tops[idx] = r
	return idx + 1
}

func (c *arenaContext) delete(playerID int64) bool {
	for i, r := range c.tops {
		if r.PlayerID == playerID {
			c.tops = append(c.tops[:i], c.tops[i+1:]...)
			return true
		}
	}
	return false
}

func (c *arenaContext) getRankByPlayerID(playerID int64) int32 {
	for i, r := range c.tops {
		if r.PlayerID == playerID {
			return int32(i + 1)
		}
	}
	return 0
}

func (c *arenaContext) getRank(r *arenaRanker) int32 {
	return c.getRankByPlayerID(r.PlayerID)
}

func (c *arenaContext) getMaxRank() int32 { return int32(len(c.tops)) }

// getTopN ports TopList.getElementsByRange(rankMin, rankMax) (1-based,
// inclusive). Java returns an empty list for rankMin < 1 except rankMin==0
// (header/null quirk); we treat rankMin < 1 as empty to avoid a nil element.
func (c *arenaContext) getTopN(rankMin, rankMax int32) []*arenaRanker {
	if rankMin < 1 || rankMax < rankMin || int(rankMin) > len(c.tops) {
		return nil
	}
	end := int(rankMax)
	if end > len(c.tops) {
		end = len(c.tops)
	}
	out := make([]*arenaRanker, end-int(rankMin)+1)
	copy(out, c.tops[int(rankMin)-1:end])
	return out
}

func (c *arenaContext) getAllTopN() []*arenaRanker {
	out := make([]*arenaRanker, len(c.tops))
	copy(out, c.tops)
	return out
}

func (c *arenaContext) addRankers(list []*arenaRanker) {
	for _, r := range list {
		if r.Robot || r.HasFight {
			c.insert(r)
		}
	}
}

// arenaSystemEntity ports cross ArenaSystemService.getEntity (id=1).
func (s *Server) arenaSystemEntity() (*store.ArenaSystem, error) {
	ctx := context.Background()
	sys, err := s.arenaSystems.Get(ctx, 1)
	if err != nil {
		return nil, err
	}
	if sys != nil {
		return sys, nil
	}
	now := time.Now()
	sys = &store.ArenaSystem{
		ID:         1,
		SettleTime: nextWeekMondayOTime(now),
		DailyTime:  nextDayOTime(now),
	}
	if err := s.arenaSystems.Insert(ctx, sys); err != nil {
		if store.IsDuplicateKey(err) {
			return s.arenaSystems.Get(ctx, 1)
		}
		return nil, err
	}
	return sys, nil
}

// getArenaRanker ports ArenaRankerService.getRanker.
func (s *Server) getArenaRanker(crossGroup, season int32, playerID int64, serverID int32) (*arenaRanker, error) {
	ctx := context.Background()
	row, err := s.arenaRankers.Get(ctx, crossGroup, season, playerID)
	if err != nil {
		return nil, err
	}
	if row != nil {
		return rankerFromStore(row), nil
	}
	nick := ""
	if snap, ok, err := s.playerSnapshot(playerID, serverID); err == nil && ok {
		nick = snap.Nick
	}
	r := &arenaRanker{
		CrossGroup: crossGroup,
		Season:     season,
		PlayerID:   playerID,
		Nick:       nick,
		ServerID:   serverID,
		Score:      1000,
		MonsterIDs: []int32{},
	}
	if err := s.arenaRankers.Insert(ctx, r.toStore()); err != nil {
		if store.IsDuplicateKey(err) {
			if cur, e2 := s.arenaRankers.Get(ctx, crossGroup, season, playerID); e2 == nil && cur != nil {
				return rankerFromStore(cur), nil
			}
		}
		return nil, err
	}
	// reload to fill ID
	if cur, e2 := s.arenaRankers.Get(ctx, crossGroup, season, playerID); e2 == nil && cur != nil {
		return rankerFromStore(cur), nil
	}
	return r, nil
}

func (c *arenaContext) getRanker(playerID int64, serverID int32) (*arenaRanker, error) {
	return c.serverRef.getArenaRanker(c.season.ID, c.season.Season, playerID, serverID)
}

// arenaContexts maps cross group id to its active season context.
func (s *Server) loadArenaSeasons() {
	ctx := context.Background()
	seasons, err := s.arenaSeasons.ListAll(ctx)
	if err != nil {
		slog.Error("cross load arena_season failed", "err", err)
		return
	}
	for _, season := range seasons {
		actx := &arenaContext{season: season, serverRef: s}
		rows, err := s.arenaRankers.ListByGroupSeason(ctx, season.ID, season.Season)
		if err != nil {
			slog.Error("cross load arena_ranker failed", "group", season.ID, "season", season.Season, "err", err)
			continue
		}
		rankers := make([]*arenaRanker, 0, len(rows))
		for _, row := range rows {
			rankers = append(rankers, rankerFromStore(row))
		}
		actx.addRankers(rankers)
		s.arenaContexts[season.ID] = actx
		slog.Info("cross arena season loaded", "group", season.ID, "season", season.Season,
			"rankers", len(rows), "topN", len(actx.tops))
	}
}

// getArenaContext ports ArenaSeasonService.getContext(gameServerId).
func (s *Server) getArenaContext(gameServerID int32) (*arenaContext, error) {
	group := s.getCrossGroupByServer(gameServerID)
	if group == nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	if actx := s.arenaContexts[group.row.ID]; actx != nil {
		return actx, nil
	}
	ctx := context.Background()
	season := &store.ArenaSeason{ID: group.row.ID, Season: 1, TopsJSON: "[]"}
	if err := s.arenaSeasons.Insert(ctx, season); err != nil {
		if !store.IsDuplicateKey(err) {
			return nil, err
		}
		cur, e2 := s.arenaSeasons.Get(ctx, group.row.ID)
		if e2 != nil {
			return nil, e2
		}
		if cur != nil {
			season = cur
		}
	}
	actx := &arenaContext{season: season, serverRef: s}
	robots, err := s.buildArenaRobots(season)
	if err != nil {
		return nil, err
	}
	actx.addRankers(robots)
	s.arenaContexts[group.row.ID] = actx
	return actx, nil
}

func randCloseClose(min, max int32) int64 {
	if max < min {
		return int64(min)
	}
	return int64(min) + int64(rand.IntN(int(max-min)+1))
}

func shuffleInt32s(list []int32) {
	for i := len(list) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		list[i], list[j] = list[j], list[i]
	}
}

// buildArenaRobots ports ArenaSeasonService.buildRobots.
func (s *Server) buildArenaRobots(season *store.ArenaSeason) ([]*arenaRanker, error) {
	cfgs := s.tables.ArenaRobot.FindInSeasonCollector(season.Season)
	if cfgs == nil {
		all := s.tables.ArenaRobot.All()
		if len(all) == 0 {
			return nil, nil
		}
		last := all[len(all)-1]
		cfgs = s.tables.ArenaRobot.FindInSeasonCollector(last.Season)
	}
	if len(cfgs) == 0 {
		return nil, nil
	}
	var robotID int64
	var robots []*arenaRanker
	for _, cfg := range cfgs {
		baseMonsterIDs := make([]int32, len(cfg.MonsterIDs))
		copy(baseMonsterIDs, cfg.MonsterIDs)
		for rank := cfg.RankUp; rank <= cfg.RankDown; rank++ {
			robotID++
			score := randCloseClose(cfg.ScoreMin, cfg.ScoreMax)
			nick := ""
			if s.tables.NameRandom != nil {
				sex := 1
				if rand.IntN(2) == 1 {
					sex = 2
				}
				if n, err := s.tables.NameRandom.Generate(s.cfg.CrossLanguage, sex); err == nil {
					nick = n
				}
			}
			ids := make([]int32, len(baseMonsterIDs))
			copy(ids, baseMonsterIDs)
			shuffleInt32s(ids)
			n := int(cfg.MonsterNum)
			if n > len(ids) {
				n = len(ids)
			}
			chosen := make([]int32, 0, n)
			if n > 0 {
				chosen = append(chosen, ids[:n]...)
			}
			if len(chosen) == 0 {
				chosen = append(chosen, 7002001)
			}
			monster := s.tables.Monster.Get(chosen[0])
			if monster == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			robots = append(robots, &arenaRanker{
				CrossGroup:    season.ID,
				Season:        season.Season,
				PlayerID:      robotID,
				Score:         score,
				Robot:         true,
				RobotNick:     nick,
				RobotImage:    monster.Identity,
				RobotHead:     monster.Identity,
				RobotFighting: monster.Fighting,
				MonsterIDs:    chosen,
				RobotCfg:      cfg.ID,
			})
		}
	}
	storeRows := make([]*store.ArenaRanker, 0, len(robots))
	for _, r := range robots {
		storeRows = append(storeRows, r.toStore())
	}
	if err := s.arenaRankers.InsertAll(context.Background(), storeRows); err != nil {
		return nil, err
	}
	for i, r := range robots {
		r.ID = storeRows[i].ID
	}
	slog.Info("cross arena robots built", "group", season.ID, "season", season.Season, "count", len(robots))
	return robots, nil
}

// updateRank ports ArenaContext.updateRank(playerId, serverId, score, subScore).
func (c *arenaContext) updateRank(playerID int64, serverID int32, score int64, subScore int64) error {
	r, err := c.getRanker(playerID, serverID)
	if err != nil {
		return err
	}
	// Java updates the cached entity: the caller set hasFight=true before
	// updateRank. Our getRanker reloads from DB, so mark it here as well.
	if c.serverRef != nil {
	}
	c.delete(r.PlayerID)
	r.HasFight = true
	r.Score = score
	if err := c.serverRef.updateRankerRepo(r); err != nil {
		return err
	}
	c.insert(r)
	return nil
}

// markHasFightAndUpdate updates the ranker object directly (battleEnd path).
func (c *arenaContext) markHasFightAndUpdate(r *arenaRanker, score int64) error {
	r.HasFight = true
	c.delete(r.PlayerID)
	r.Score = score
	if err := c.serverRef.updateRankerRepo(r); err != nil {
		return err
	}
	c.insert(r)
	return nil
}

// ---------- timer settlement ----------

func (s *Server) runArenaSchedule() {
	sys, err := s.arenaSystemEntity()
	if err != nil {
		slog.Error("arena schedule: load arena_system failed", "err", err)
		return
	}
	now := time.Now()
	ctx := context.Background()
	if now.After(sys.DailyTime) {
		sys.DailyTime = nextDayOTime(now)
		if err := s.arenaSystems.Update(ctx, sys); err != nil {
			slog.Error("arena schedule: update daily_time failed", "err", err)
		}
		s.settleArenaDaily()
	}
	if now.After(sys.SettleTime) {
		sys.SettleTime = nextWeekMondayOTime(now)
		if err := s.arenaSystems.Update(ctx, sys); err != nil {
			slog.Error("arena schedule: update settle_time failed", "err", err)
		}
		s.settleArenaSeason()
	}
}

func (s *Server) sortedArenaContextIDs() []int32 {
	ids := make([]int32, 0, len(s.arenaContexts))
	for id := range s.arenaContexts {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (s *Server) settleArenaDaily() {
	for _, gid := range s.sortedArenaContextIDs() {
		actx := s.arenaContexts[gid]
		rankers := actx.getAllTopN()
		byServer := map[int32][]*pb.PbArenaSettleRanker{}
		for i, r := range rankers {
			r.DailyRank = int32(i + 1)
			if err := s.updateRankerRepo(r); err != nil {
				slog.Error("settleArenaDaily update ranker failed", "player", r.PlayerID, "err", err)
			}
			if r.ServerID <= 0 {
				continue
			}
			byServer[r.ServerID] = append(byServer[r.ServerID], &pb.PbArenaSettleRanker{
				PlayerId: r.PlayerID, Rank: r.DailyRank,
			})
		}
		servers := make([]int32, 0, len(byServer))
		for sid := range byServer {
			servers = append(servers, sid)
		}
		sort.Slice(servers, func(i, j int) bool { return servers[i] < servers[j] })
		for _, sid := range servers {
			msg := &pb.ArenaDailySettleRpcMessage{Rankers: byServer[sid]}
			s.writeToServer(sid, int32(pb.ArenaDailySettleRpcMessage_ID), msg)
		}
		slog.Info("arena daily settle done", "group", gid, "count", len(rankers))
	}
}

func (s *Server) settleArenaSeason() {
	ctx := context.Background()
	for _, gid := range s.sortedArenaContextIDs() {
		actx := s.arenaContexts[gid]
		rankers := actx.getAllTopN()
		tops := make([]xjson.ArenaTop, 0, 3)
		byServer := map[int32][]*pb.PbArenaSettleRanker{}
		for i, r := range rankers {
			r.SeasonRank = int32(i + 1)
			if i < 3 {
				tops = append(tops, xjson.ArenaTop{
					PlayerID: r.PlayerID, ServerID: r.ServerID, Rank: int32(i + 1),
					Robot: r.Robot, Nick: r.RobotNick, Image: r.RobotImage, Fighting: r.RobotFighting,
				})
			}
			if err := s.updateRankerRepo(r); err != nil {
				slog.Error("settleArenaSeason update ranker failed", "player", r.PlayerID, "err", err)
			}
			if r.ServerID <= 0 {
				continue
			}
			byServer[r.ServerID] = append(byServer[r.ServerID], &pb.PbArenaSettleRanker{
				PlayerId: r.PlayerID, Rank: r.SeasonRank,
			})
		}
		actx.season.TopsJSON = xjson.MarshalTops(tops)
		if err := s.arenaSeasons.Update(ctx, actx.season); err != nil {
			slog.Error("settleArenaSeason update season failed", "group", gid, "err", err)
		}
		servers := make([]int32, 0, len(byServer))
		for sid := range byServer {
			servers = append(servers, sid)
		}
		sort.Slice(servers, func(i, j int) bool { return servers[i] < servers[j] })
		for _, sid := range servers {
			msg := &pb.ArenaSeasonSettleRpcMessage{Rankers: byServer[sid]}
			s.writeToServer(sid, int32(pb.ArenaSeasonSettleRpcMessage_ID), msg)
		}
		slog.Info("arena season settle done", "group", gid, "season", actx.season.Season, "count", len(rankers))
	}
	// Advance every season row and build the new season's robots.
	seasons, err := s.arenaSeasons.ListAll(ctx)
	if err != nil {
		slog.Error("settleArenaSeason reload seasons failed", "err", err)
		return
	}
	for _, season := range seasons {
		season.Season++
		newCtx := &arenaContext{season: season, serverRef: s}
		robots, err := s.buildArenaRobots(season)
		if err != nil {
			slog.Error("settleArenaSeason build robots failed", "group", season.ID, "season", season.Season, "err", err)
		}
		newCtx.addRankers(robots)
		s.arenaContexts[season.ID] = newCtx
	}
	for _, season := range seasons {
		if err := s.arenaSeasons.Update(ctx, season); err != nil {
			slog.Error("settleArenaSeason update new season failed", "group", season.ID, "err", err)
		}
	}
}

// ---------- PlayerSnapshot lookup (Redis) ----------

func (s *Server) playerSnapshot(playerID int64, serverID int32) (*xjson.PlayerSnapshot, bool, error) {
	if s.redis == nil {
		return nil, false, nil
	}
	key := "player:" + strconv.Itoa(int(serverID)) + ":players"
	raw, ok, err := s.redis.HGet(key, strconv.FormatInt(playerID, 10))
	if err != nil || !ok || raw == "" {
		return nil, false, err
	}
	snap := &xjson.PlayerSnapshot{}
	if err := json.Unmarshal([]byte(raw), snap); err != nil {
		return nil, false, err
	}
	return snap, true, nil
}

// ---------- ArenaHandler (cross) ----------

func parseArenaTops(raw string) []xjson.ArenaTop {
	if raw == "" {
		return nil
	}
	var out []xjson.ArenaTop
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func (s *Server) arenaTopInfo(gc *gameContext, playerID int64, req *pb.ArenaTopInfoRequest) (proto.Message, error) {
	actx, err := s.getArenaContext(gc.id)
	if err != nil {
		return nil, err
	}
	resp := &pb.ArenaTopInfoResponse{}
	for _, top := range parseArenaTops(actx.season.TopsJSON) {
		item := &pb.PbArenaTopPlayer{Rank: top.Rank}
		if !top.Robot {
			snap, ok, err := s.playerSnapshot(top.PlayerID, top.ServerID)
			if err != nil || !ok {
				return nil, bizerr.New(bizerr.RequestFailed)
			}
			item.PlayerId = snap.ID
			item.Nick = snap.Nick
			item.Image = snap.Image
			item.Fighting = snap.Fighting
		} else {
			item.PlayerId = 0
			item.Nick = top.Nick
			item.Image = top.Image
			item.Fighting = top.Fighting
		}
		resp.TopPlayers = append(resp.TopPlayers, item)
	}
	return resp, nil
}

func (s *Server) arenaResumeInfo(gc *gameContext, playerID int64, req *pb.ArenaResumeInfoRpcRequest) (proto.Message, error) {
	actx, err := s.getArenaContext(gc.id)
	if err != nil {
		return nil, err
	}
	ranker, err := actx.getRanker(playerID, req.GetServerId())
	if err != nil {
		return nil, err
	}
	sys, err := s.arenaSystemEntity()
	if err != nil {
		return nil, err
	}
	return &pb.ArenaResumeInfoRpcResponse{
		Rank:       actx.getRank(ranker),
		Score:      ranker.Score,
		SettleTime: sys.SettleTime.UnixMilli(),
	}, nil
}

func (s *Server) arenaInfo(gc *gameContext, playerID int64, req *pb.ArenaInfoRpcRequest) (proto.Message, error) {
	actx, err := s.getArenaContext(gc.id)
	if err != nil {
		return nil, err
	}
	resp := &pb.ArenaInfoResponse{}
	rankers := actx.getTopN(1, 5)
	for i, r := range rankers {
		if r.Robot {
			resp.TopPlayers = append(resp.TopPlayers, &pb.PbArenaTopPlayer{
				Rank: int32(i + 1), PlayerId: r.PlayerID, Nick: r.RobotNick, Image: r.RobotImage,
			})
		} else {
			snap, ok, err := s.playerSnapshot(r.PlayerID, r.ServerID)
			if err != nil || !ok {
				return nil, bizerr.New(bizerr.RequestFailed)
			}
			resp.TopPlayers = append(resp.TopPlayers, &pb.PbArenaTopPlayer{
				Rank: int32(i + 1), PlayerId: snap.ID, Nick: snap.Nick, Image: snap.Image,
			})
		}
	}
	ranker, err := actx.getRanker(playerID, req.GetServerId())
	if err != nil {
		return nil, err
	}
	myRank, err := s.buildArenaPbRanker(ranker, actx)
	if err != nil {
		return nil, err
	}
	resp.MyRank = myRank
	if req.GetRefresh() {
		competitors := s.arenaRefreshList(ranker, actx)
		for _, c := range competitors {
			pbRanker, err := s.buildArenaPbRanker(c, actx)
			if err != nil {
				return nil, err
			}
			resp.Competitors = append(resp.Competitors, pbRanker)
		}
	}
	return resp, nil
}

// arenaRefreshList ports ArenaHandler.refresh(ranker, arenaContext).
func (s *Server) arenaRefreshList(ranker *arenaRanker, actx *arenaContext) []*arenaRanker {
	myRank := actx.getRank(ranker)
	if myRank == 0 {
		myRank = actx.getMaxRank()
	}
	result := make([]*arenaRanker, 0, 3)
	competitorOne := actx.getTopN(myRank-5, myRank+5)
	if len(competitorOne) > 0 {
		shuffleRankers(competitorOne)
		for len(competitorOne) > 0 {
			one := competitorOne[0]
			competitorOne = competitorOne[1:]
			if one.PlayerID != ranker.PlayerID {
				result = append(result, one)
				break
			}
		}
	}
	competitorTwo := actx.getTopN(myRank-5, myRank-15)
	if len(competitorTwo) > 0 {
		shuffleRankers(competitorTwo)
		two := competitorTwo[0]
		competitorTwo = competitorTwo[1:]
		result = append(result, two)
	}
	competitorThree := actx.getTopN(myRank+5, myRank+15)
	if len(competitorThree) > 0 {
		shuffleRankers(competitorThree)
		three := competitorThree[0]
		competitorThree = competitorThree[1:]
		result = append(result, three)
	}
	if len(result) < 3 {
		pools := make([]*arenaRanker, 0, len(competitorOne)+len(competitorTwo)+len(competitorThree))
		pools = append(pools, competitorOne...)
		pools = append(pools, competitorTwo...)
		pools = append(pools, competitorThree...)
		shuffleRankers(pools)
		for i := 0; i < len(pools) && len(result) < 3; i++ {
			result = append(result, pools[i])
		}
	}
	return result
}

func shuffleRankers(list []*arenaRanker) {
	for i := len(list) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		list[i], list[j] = list[j], list[i]
	}
}

func (s *Server) buildArenaPbRanker(ranker *arenaRanker, actx *arenaContext) (*pb.PbArenaRanker, error) {
	rank := actx.getRankByPlayerID(ranker.PlayerID)
	out := &pb.PbArenaRanker{
		Rank:     rank,
		PlayerId: ranker.PlayerID,
	}
	if ranker.Robot {
		out.Nick = ranker.RobotNick
		out.Fighting = 0
		out.Head = strconv.Itoa(int(ranker.RobotHead))
		out.ServerId = 0
		out.Image = ranker.RobotImage
	} else {
		snap, ok, err := s.playerSnapshot(ranker.PlayerID, ranker.ServerID)
		if err != nil || !ok {
			return nil, bizerr.New(bizerr.RequestFailed)
		}
		out.Nick = snap.Nick
		out.Fighting = snap.Fighting
		out.Head = snap.Head
		out.ServerId = snap.ServerID
		out.Image = snap.Image
	}
	out.Score = ranker.Score
	return out, nil
}

func (s *Server) arenaRefresh(gc *gameContext, playerID int64, req *pb.ArenaRefreshRpcRequest) (proto.Message, error) {
	actx, err := s.getArenaContext(gc.id)
	if err != nil {
		return nil, err
	}
	ranker, err := actx.getRanker(playerID, req.GetServerId())
	if err != nil {
		return nil, err
	}
	competitors := s.arenaRefreshList(ranker, actx)
	resp := &pb.ArenaRefreshRpcResponse{}
	for _, c := range competitors {
		pbRanker, err := s.buildArenaPbRanker(c, actx)
		if err != nil {
			return nil, err
		}
		resp.Competitors = append(resp.Competitors, pbRanker)
	}
	return resp, nil
}

func (s *Server) arenaBattleEnd(gc *gameContext, playerID int64, req *pb.ArenaBattleEndRpcRequest) (proto.Message, error) {
	actx, err := s.getArenaContext(gc.id)
	if err != nil {
		return nil, err
	}
	ranker, err := actx.getRanker(playerID, req.GetServerId())
	if err != nil {
		return nil, err
	}
	other, err := actx.getRanker(req.GetOtherPlayerId(), req.GetOtherServerId())
	if err != nil {
		return nil, err
	}
	difScore := int64(0)
	if req.GetResult() == 1 {
		delta := other.Score - ranker.Score
		difScore = 20 + delta/10
		if difScore <= 10 {
			difScore = 10
		}
		ranker.HasFight = true
		if err := actx.markHasFightAndUpdate(ranker, ranker.Score+difScore); err != nil {
			return nil, err
		}
	} else {
		delta := other.Score - ranker.Score
		difScore = -10
		if delta > 0 {
			difScore += delta / 10
			if difScore >= -3 {
				difScore = -3
			}
		}
		ranker.HasFight = true
		if err := actx.markHasFightAndUpdate(ranker, ranker.Score+difScore); err != nil {
			return nil, err
		}
	}
	return &pb.ArenaBattleEndRpcResponse{
		PlayerId: req.GetPlayerId(),
		ServerId: req.GetServerId(),
		Score:    difScore,
	}, nil
}

func (s *Server) arenaChallengeRobot(gc *gameContext, playerID int64, req *pb.ArenaChallengeRobotRpcRequest) (proto.Message, error) {
	actx, err := s.getArenaContext(gc.id)
	if err != nil {
		return nil, err
	}
	ranker, err := actx.getRanker(req.GetPlayerId(), req.GetServerId())
	if err != nil {
		return nil, err
	}
	cfg := s.tables.ArenaRobot.Get(ranker.RobotCfg)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	fighter := xjson.TemplateFighter{
		ID:       ranker.PlayerID,
		ServerID: 0,
		Nick:     ranker.RobotNick,
		Level:    cfg.Level,
		Type:     2,
		Fighting: 0,
		Sprites:  make([]xjson.TemplateSprite, 0, len(ranker.MonsterIDs)),
	}
	for i, monsterID := range ranker.MonsterIDs {
		monster := s.tables.Monster.Get(monsterID)
		if monster == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		fighter.Sprites = append(fighter.Sprites, xjson.TemplateSprite{
			Identity:  monster.ID,
			Level:     monster.Level,
			PanelAttr: xjson.BattleAttrFromKeyvs(monster.Attribute),
			Pos:       int32(i + 1),
		})
	}
	raw, err := json.Marshal(fighter)
	if err != nil {
		return nil, err
	}
	return &pb.ArenaChallengeRobotRpcResponse{
		PlayerId:    req.GetPlayerId(),
		ServerId:    req.GetServerId(),
		FighterJson: string(raw),
	}, nil
}
