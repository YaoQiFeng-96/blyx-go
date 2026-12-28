package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// RankType ports module.rank.constant.RankType.
type rankTypeInfo struct {
	value      int32
	desc       string
	limit      int32
	activityID int32
}

var rankTypes = []rankTypeInfo{
	{1, "等级排行榜", 0, 0},
	{2, "主线战力排行榜", 0, 0},
	{3, "英雄基础战力排行榜", 0, 0},
	{4, "装备排行榜", 0, 0},
	{5, "炼狱轮回阶数排行榜", 0, 0},
	{6, "村庄保卫关卡排行榜", 0, 0},
	{7, "迷雾解锁排行榜", 0, 0},
	{8, "伙伴招募排行榜，活动", 0, 1008101},
	{9, "装备招募排行榜，活动", 0, 1008102},
	{10, "法宝招募排行榜，活动", 0, 1008103},
	{11, "普通塔排行榜", 0, 0},
}

func findRankType(value int32) (rankTypeInfo, bool) {
	for _, rt := range rankTypes {
		if rt.value == value {
			return rt, true
		}
	}
	return rankTypeInfo{}, false
}

// rankRewardData ports module.rank.struct.RankRewardData (Gson
// {"rankType":..,"rewards":[..]} stored in rank_player.type_rewards).
type rankRewardData struct {
	RankType int32   `json:"rankType"`
	Rewards  []int32 `json:"rewards"`
}

// rankFirstReach ports module.rank.struct.RankFirstReach (Gson stored in
// rank_reward.first_reachs; field order id/playerId/nick/time/head).
type rankFirstReach struct {
	ID       int32  `json:"id"`
	PlayerID int64  `json:"playerId"`
	Nick     string `json:"nick"`
	Time     int64  `json:"time"`
	Head     string `json:"head"`
}

func parseRankTypeRewards(raw string) map[int32]*rankRewardData {
	out := map[int32]*rankRewardData{}
	if raw == "" || raw == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[int32]*rankRewardData{}
	}
	for _, d := range out {
		if d == nil {
			continue
		}
		if d.Rewards == nil {
			d.Rewards = []int32{}
		}
	}
	return out
}

func encodeRankTypeRewards(m map[int32]*rankRewardData) string {
	if len(m) == 0 {
		return "{}"
	}
	keys := make([]int32, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	var b []byte
	b = append(b, '{')
	for i, k := range keys {
		if i > 0 {
			b = append(b, ',')
		}
		d := m[k]
		if d.Rewards == nil {
			d.Rewards = []int32{}
		}
		kb := []byte(strconv.Quote(strconv.Itoa(int(k))))
		vb, _ := json.Marshal(d)
		b = append(b, kb...)
		b = append(b, ':')
		b = append(b, vb...)
	}
	b = append(b, '}')
	return string(b)
}

func parseRankFirstReachs(raw string) map[int32]*rankFirstReach {
	out := map[int32]*rankFirstReach{}
	if raw == "" || raw == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[int32]*rankFirstReach{}
	}
	return out
}

func encodeRankFirstReachs(m map[int32]*rankFirstReach) string {
	if len(m) == 0 {
		return "{}"
	}
	keys := make([]int32, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	var b []byte
	b = append(b, '{')
	for i, k := range keys {
		if i > 0 {
			b = append(b, ',')
		}
		kb := []byte(strconv.Quote(strconv.Itoa(int(k))))
		vb, _ := json.Marshal(m[k])
		b = append(b, kb...)
		b = append(b, ':')
		b = append(b, vb...)
	}
	b = append(b, '}')
	return string(b)
}

func buildPbRankFirstReach(fr *rankFirstReach) *pb.PbRankFirstReach {
	return &pb.PbRankFirstReach{Id: fr.ID, PlayerId: fr.PlayerID, Nick: fr.Nick, Head: fr.Head, Time: fr.Time}
}

// rankTopList ports org.gaming.prefab.rank.top.TopList with the
// AbstractRankService comparator (score desc, subScore desc, time asc,
// entityId asc; ties identified by entityId).
type rankTopList struct {
	items []*store.Ranker
	limit int32
}

func rankCompare(a, b *store.Ranker) int {
	if a.Score != b.Score {
		if a.Score > b.Score {
			return -1
		}
		return 1
	}
	if a.SubScore != b.SubScore {
		if a.SubScore > b.SubScore {
			return -1
		}
		return 1
	}
	if a.Time != b.Time {
		if a.Time < b.Time {
			return -1
		}
		return 1
	}
	if a.EntityID != b.EntityID {
		if a.EntityID < b.EntityID {
			return -1
		}
		return 1
	}
	return 0
}

func (l *rankTopList) clear() { l.items = nil }

func (l *rankTopList) insert(ele *store.Ranker) int32 {
	pos := sort.Search(len(l.items), func(i int) bool { return rankCompare(l.items[i], ele) > 0 })
	if l.limit > 0 && int32(pos) >= l.limit {
		return 0
	}
	if pos < len(l.items) && rankCompare(l.items[pos], ele) == 0 {
		l.items[pos] = ele
		return int32(pos + 1)
	}
	l.items = append(l.items, nil)
	copy(l.items[pos+1:], l.items[pos:])
	l.items[pos] = ele
	return int32(pos + 1)
}

func (l *rankTopList) delete(ele *store.Ranker) int32 {
	for i, it := range l.items {
		if rankCompare(it, ele) == 0 {
			l.items = append(l.items[:i], l.items[i+1:]...)
			return 1
		}
	}
	return 0
}

func (l *rankTopList) getRank(ele *store.Ranker) int32 {
	if ele == nil {
		return 0
	}
	for i, it := range l.items {
		if rankCompare(it, ele) == 0 {
			return int32(i + 1)
		}
	}
	return 0
}

func (l *rankTopList) getElementsByRange(rankMin, rankMax int32) []*store.Ranker {
	if rankMin < 1 || rankMin > int32(len(l.items)) || rankMax < rankMin {
		return nil
	}
	end := rankMax
	if end > int32(len(l.items)) {
		end = int32(len(l.items))
	}
	out := make([]*store.Ranker, 0, end-rankMin+1)
	for i := rankMin - 1; i < end; i++ {
		out = append(out, l.items[i])
	}
	return out
}

func (l *rankTopList) all() []*store.Ranker {
	if len(l.items) == 0 {
		return nil
	}
	out := make([]*store.Ranker, len(l.items))
	copy(out, l.items)
	return out
}

// rankTop returns the in-memory top list of rankType, loading it from the
// ranker table on first use (Java AbstractRankService.start loads on startup).
// Caller must hold s.rankMu.
func (s *Service) rankTop(ctx context.Context, typ int32) (*rankTopList, error) {
	if s.rankTops == nil {
		s.rankTops = map[int32]*rankTopList{}
	}
	if l, ok := s.rankTops[typ]; ok {
		return l, nil
	}
	l := &rankTopList{}
	if rt, ok := findRankType(typ); ok {
		l.limit = rt.limit
	}
	rows, err := s.rankers.ListByRankType(ctx, typ)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		l.insert(row)
	}
	s.rankTops[typ] = l
	return l, nil
}

// getRankPlayerEntity ports RankPlayerService.getEntity (PlayerOneToOneService
// createWhenNull: {pid, type_rewards:{}}).
func (s *Service) getRankPlayerEntity(ctx context.Context, pid int64) (*store.RankPlayer, error) {
	row, err := s.rankPlayers.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if row != nil {
		return row, nil
	}
	row = &store.RankPlayer{Pid: pid, TypeRewardsJSON: "{}"}
	if err := s.rankPlayers.Insert(ctx, row); err != nil {
		if store.IsDuplicateKey(err) {
			if cur, e2 := s.rankPlayers.Get(ctx, pid); e2 == nil && cur != nil {
				return cur, nil
			}
		}
		return nil, err
	}
	return row, nil
}

// getRankRewardEntity ports RankRewardService.getEntity (OneToOneService
// createWhenNull: {type, name: RankType.desc, reward_id:0, max_score:0,
// first_reachs:{}}).
func (s *Service) getRankRewardEntity(ctx context.Context, typ int32) (*store.RankReward, error) {
	row, err := s.rankRewards.Get(ctx, typ)
	if err != nil {
		return nil, err
	}
	if row != nil {
		return row, nil
	}
	rt, ok := findRankType(typ)
	if !ok {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	row = &store.RankReward{Type: typ, Name: rt.desc, FirstReachsJSON: "{}"}
	if err := s.rankRewards.Insert(ctx, row); err != nil {
		if store.IsDuplicateKey(err) {
			if cur, e2 := s.rankRewards.Get(ctx, typ); e2 == nil && cur != nil {
				return cur, nil
			}
		}
		return nil, err
	}
	return row, nil
}

// rankServiceRegistered reports whether PlayerRankService.getService(rankType)
// is non-nil in Java. Type 8 (hero recruit) is registered by the ChongBang
// promotions module.
func rankServiceRegistered(typ int32) bool {
	switch typ {
	case 1, 2, 3, 4, 5, 6, 7, 8, 11:
		return true
	}
	return false
}

// PushRank ports RankHandler.pushInfo (DETAIL): RankInfoResponse(2300003) with
// every RankType in enum order.
func (s *Service) PushRank(ctx context.Context, pid int64) (proto.Message, error) {
	rp, err := s.getRankPlayerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	typeRewards := parseRankTypeRewards(rp.TypeRewardsJSON)
	resp := &pb.RankInfoResponse{}
	for _, rt := range rankTypes {
		rr, err := s.getRankRewardEntity(ctx, rt.value)
		if err != nil {
			return nil, err
		}
		info := &pb.PbRankInfo{RankType: rt.value, AchieveId: rr.RewardID}
		if d := typeRewards[rt.value]; d != nil {
			info.RewardId = d.Rewards
		}
		resp.RankInfos = append(resp.RankInfos, info)
	}
	return resp, nil
}

func (s *Service) rankEntityName(ctx context.Context, entityID int64) string {
	p, err := s.players.GetByID(ctx, entityID)
	if err != nil || p == nil {
		return ""
	}
	return p.Nick
}

func (s *Service) getRanker(ctx context.Context, typ int32, entityID int64) (*store.Ranker, error) {
	return s.rankers.GetByID(ctx, fmt.Sprintf("%d_%d", typ, entityID))
}

// updateRank ports AbstractRankService.updateRank: delete the old node, update
// (or insert) the ranker row and re-insert into the top list.
func (s *Service) updateRank(ctx context.Context, typ int32, entityID, score, subScore int64) error {
	s.rankMu.Lock()
	defer s.rankMu.Unlock()
	top, err := s.rankTop(ctx, typ)
	if err != nil {
		return err
	}
	ranker, err := s.getRanker(ctx, typ, entityID)
	if err != nil {
		return err
	}
	if ranker != nil {
		top.delete(ranker)
		ranker.Score = score
		ranker.SubScore = subScore
		ranker.Time = time.Now().UnixMilli()
		if err := s.rankers.Update(ctx, ranker); err != nil {
			return err
		}
	} else {
		rt, _ := findRankType(typ)
		ranker = &store.Ranker{
			ID:       fmt.Sprintf("%d_%d", typ, entityID),
			EntityID: entityID,
			Name:     s.rankEntityName(ctx, entityID),
			Score:    score,
			SubScore: subScore,
			RankType: typ,
			RankDesc: rt.desc,
			Time:     time.Now().UnixMilli(),
		}
		if err := s.rankers.Insert(ctx, ranker); err != nil {
			return err
		}
	}
	top.insert(ranker)
	return nil
}

// updateRankReward ports PlayerRankService.updateRankReward: advance the
// server-wide achievement (rank_reward) when score exceeds maxScore, record
// first reaches in config order, push RankRewardPushMessage(2300004) to all
// online players when the row changed.
func (s *Service) updateRankReward(ctx context.Context, typ int32, pid int64, score int64) error {
	s.rankRewardMu.Lock()
	defer s.rankRewardMu.Unlock()
	rr, err := s.getRankRewardEntity(ctx, typ)
	if err != nil {
		return err
	}
	if rr.MaxScore >= score {
		return nil
	}
	cfgs := s.tables.RankReward.FindInTypeCollector(typ)
	if cfgs == nil {
		rt, _ := findRankType(typ)
		slog.Error("未找到排行榜类型的达成奖励配置", "rankType", typ, "desc", rt.desc)
		return nil
	}
	firstReachs := parseRankFirstReachs(rr.FirstReachsJSON)
	var newFirstReaches []*rankFirstReach
	var maxRewardID int32
	for _, cfg := range cfgs {
		if cfg.RewardID <= rr.RewardID {
			continue
		}
		if cfg.Condition > score {
			continue
		}
		if cfg.RewardID > maxRewardID {
			maxRewardID = cfg.RewardID
		}
		if firstReachs[cfg.RewardID] == nil {
			p, err := s.players.GetByID(ctx, pid)
			if err != nil {
				return err
			}
			if p == nil {
				return bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
			}
			fr := &rankFirstReach{ID: cfg.RewardID, PlayerID: p.ID, Nick: p.Nick, Head: p.Head, Time: time.Now().UnixMilli()}
			firstReachs[fr.ID] = fr
			newFirstReaches = append(newFirstReaches, fr)
		}
	}
	if maxRewardID > rr.RewardID {
		rr.RewardID = maxRewardID
	}
	rr.MaxScore = score
	rr.FirstReachsJSON = encodeRankFirstReachs(firstReachs)
	if err := s.rankRewards.Update(ctx, rr); err != nil {
		return err
	}
	msg := &pb.RankRewardPushMessage{RankType: typ, AchieveId: rr.RewardID}
	for _, fr := range newFirstReaches {
		msg.FirstReaches = append(msg.FirstReaches, buildPbRankFirstReach(fr))
	}
	s.pushToAll(msg)
	return nil
}

// calculateInitFighting ports HeroService.calculateInitFighting: only the
// hero level config's global + level attributes (then settleAttr) plus skill
// fighting.
func (s *Service) calculateInitFighting(ctx context.Context, pid int64, identity int32) (int64, error) {
	hero, err := s.getHeroEntity(ctx, pid, identity)
	if err != nil {
		return 0, err
	}
	if hero == nil {
		return 0, bizerr.New(bizerr.HeroNotExist, fmt.Sprint(identity))
	}
	lv := s.tables.HeroLevel.Get(identity, hero.Level)
	if lv == nil {
		return 0, bizerr.New(bizerr.DesignNotFound)
	}
	attr := newBattleAttr()
	battleAttrAddKeyvs(attr, lv.GlobalAttribute)
	battleAttrAddKeyvs(attr, lv.LevelAttribute)
	s.settleAttr(identity, attr)
	attrFighting := s.calculateFighting(attr)
	skillFighting := s.calculateSkillFighting(lv.Skills)
	return attrFighting + skillFighting, nil
}

// rankInitWhenMyRankNotFound ports PlayerRankService.initWhenMyRankNotFound
// for the migrated rank types (1 level, 2 mainline fighting, 3 hero base
// fighting, 4 equip, 5 purgatory, 6 village, 7 fog, 11 tower normal). Type 8
// is wired when its module is migrated.
func (s *Service) rankInitWhenMyRankNotFound(ctx context.Context, typ int32, pid int64) (bool, error) {
	switch typ {
	case 1:
		p, err := s.players.GetByID(ctx, pid)
		if err != nil {
			return false, err
		}
		if p == nil {
			return false, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
		}
		if err := s.updateRank(ctx, typ, p.ID, int64(p.Level), 0); err != nil {
			return false, err
		}
		if err := s.updateRankReward(ctx, typ, p.ID, int64(p.Level)); err != nil {
			return false, err
		}
		return true, nil
	case 2:
		f, err := s.getFormationEntity(ctx, pid, BattleTypeMainline)
		if err != nil {
			return false, err
		}
		if err := s.updateRank(ctx, typ, pid, f.Fighting, 0); err != nil {
			return false, err
		}
		if err := s.updateRankReward(ctx, typ, pid, f.Fighting); err != nil {
			return false, err
		}
		return true, nil
	case 3:
		f, err := s.getFormationEntity(ctx, pid, BattleTypeMainline)
		if err != nil {
			return false, err
		}
		var fighting int64
		for identity := range parseFormationPositions(f.PositionsJSON) {
			v, err := s.calculateInitFighting(ctx, pid, identity)
			if err != nil {
				return false, err
			}
			fighting += v
		}
		if err := s.updateRank(ctx, typ, pid, fighting, 0); err != nil {
			return false, err
		}
		if err := s.updateRankReward(ctx, typ, pid, fighting); err != nil {
			return false, err
		}
		return true, nil
	case 4:
		wear, err := s.getEquipWearEntity(ctx, pid)
		if err != nil {
			return false, err
		}
		var total int64
		for _, equipID := range sortedEquipWearingValues(parseEquipWearing(wear.WearingJSON)) {
			eq, err := s.getEquipEntity(ctx, pid, equipID)
			if err != nil {
				return false, err
			}
			if eq != nil {
				total += eq.Score
			}
		}
		if total <= 0 {
			return false, nil
		}
		if err := s.updateRank(ctx, typ, pid, total, 0); err != nil {
			return false, err
		}
		if err := s.updateRankReward(ctx, typ, pid, total); err != nil {
			return false, err
		}
		return true, nil
	case 5:
		purgatory, err := s.getPurgatoryEntity(ctx, pid)
		if err != nil {
			return false, err
		}
		if purgatory.Level <= 0 {
			return false, nil
		}
		if err := s.updateRank(ctx, typ, pid, int64(purgatory.Level), 0); err != nil {
			return false, err
		}
		return true, nil
	case 6:
		village, err := s.getVillageEntity(ctx, pid)
		if err != nil {
			return false, err
		}
		if village.Level <= 0 {
			return false, nil
		}
		if err := s.updateRank(ctx, typ, pid, int64(village.Level), 0); err != nil {
			return false, err
		}
		return true, nil
	case 7:
		scenes, err := s.mainlineScenes.ListByPid(ctx, pid)
		if err != nil {
			return false, err
		}
		var score int64
		for _, sc := range scenes {
			score += int64(len(parseInt32List(jsonOr(sc.FogsJSON, "[]"))))
		}
		if score <= 0 {
			return false, nil
		}
		if err := s.updateRank(ctx, typ, pid, score, 0); err != nil {
			return false, err
		}
		if err := s.updateRankReward(ctx, typ, pid, score); err != nil {
			return false, err
		}
		return true, nil
	case 11:
		tower, err := s.getTowerEntity(ctx, pid)
		if err != nil {
			return false, err
		}
		totalScore := int64(tower.NormalLayer)
		if totalScore <= 0 {
			return false, nil
		}
		if err := s.updateRank(ctx, typ, pid, totalScore, 0); err != nil {
			return false, err
		}
		if err := s.updateRankReward(ctx, typ, pid, totalScore); err != nil {
			return false, err
		}
		return true, nil
	case 8:
		// HeroRecruitRankService.initWhenMyRankNotFound
		entity, err := s.getChongBangEntity(ctx, pid, chongBangHeroRecruitActivityID)
		if err != nil {
			return false, err
		}
		if entity.Score <= 0 {
			return false, nil
		}
		if err := s.updateRank(ctx, typ, pid, entity.Score, 0); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// buildTop3CustomInfo ports PlayerRankService.buildTop3CustomInfo:
// PbPlayerNormalTop3{leader_hero} serialized as PbRanker.data.
func (s *Service) buildTop3CustomInfo(ctx context.Context, pid int64) []byte {
	f, err := s.getFormationEntity(ctx, pid, BattleTypeMainline)
	if err != nil || f == nil {
		return nil
	}
	data, err := proto.Marshal(&pb.PbPlayerNormalTop3{LeaderHero: f.MainHeroIdentity})
	if err != nil {
		return nil
	}
	return data
}

// rankBuildList ports PlayerRankService.buildList (pageSize 50).
func (s *Service) rankBuildList(ctx context.Context, typ int32, page int32) ([]*pb.PbRanker, error) {
	pageSize := int32(50)
	startIndex := (page-1)*pageSize + 1
	endIndex := page * pageSize
	s.rankMu.Lock()
	top, err := s.rankTop(ctx, typ)
	if err != nil {
		s.rankMu.Unlock()
		return nil, err
	}
	rankers := top.getElementsByRange(startIndex, endIndex)
	s.rankMu.Unlock()
	out := make([]*pb.PbRanker, 0, len(rankers))
	for i, ranker := range rankers {
		p, err := s.players.GetByID(ctx, ranker.EntityID)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(ranker.EntityID))
		}
		rank := int32(i) + startIndex
		b := &pb.PbRanker{
			Score:    ranker.Score,
			SubScore: ranker.SubScore,
			Rank:     rank,
			EntityId: p.ID,
			Name:     p.Nick,
			Head:     p.Head,
		}
		if rank >= 1 && rank <= 3 {
			b.Data = s.buildTop3CustomInfo(ctx, p.ID)
		}
		out = append(out, b)
	}
	return out, nil
}

// rankBuildSelf ports PlayerRankService.buildSelf.
func (s *Service) rankBuildSelf(ctx context.Context, typ int32, pid int64) (*pb.PbRanker, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	ranker, err := s.getRanker(ctx, typ, pid)
	if err != nil {
		return nil, err
	}
	if ranker == nil {
		ok, err := s.rankInitWhenMyRankNotFound(ctx, typ, pid)
		if err != nil {
			return nil, err
		}
		if ok {
			ranker, err = s.getRanker(ctx, typ, pid)
			if err != nil {
				return nil, err
			}
		}
	}
	b := &pb.PbRanker{EntityId: p.ID, Name: p.Nick, Head: p.Head}
	if ranker != nil {
		s.rankMu.Lock()
		top, err := s.rankTop(ctx, typ)
		if err != nil {
			s.rankMu.Unlock()
			return nil, err
		}
		rank := top.getRank(ranker)
		s.rankMu.Unlock()
		b.Score = ranker.Score
		b.SubScore = ranker.SubScore
		b.Rank = rank
	}
	return b, nil
}

// RankInfo ports RankHandler.info (2300001): RankResponse with self rank,
// page of 50 list entries, claimed rewards, achieve id and first reaches.
func (s *Service) RankInfo(ctx context.Context, pid int64, rankType, page int32) (*pb.RankResponse, error) {
	rt, ok := findRankType(rankType)
	if !ok || !rankServiceRegistered(rt.value) {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	self, err := s.rankBuildSelf(ctx, rt.value, pid)
	if err != nil {
		return nil, err
	}
	list, err := s.rankBuildList(ctx, rt.value, page)
	if err != nil {
		return nil, err
	}
	rr, err := s.getRankRewardEntity(ctx, rt.value)
	if err != nil {
		return nil, err
	}
	rp, err := s.getRankPlayerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	resp := &pb.RankResponse{
		RankType:  rankType,
		Page:      page,
		RankList:  list,
		SelfRank:  self,
		AchieveId: rr.RewardID,
	}
	if d := parseRankTypeRewards(rp.TypeRewardsJSON)[rankType]; d != nil {
		resp.RewardId = d.Rewards
	}
	firstReachs := parseRankFirstReachs(rr.FirstReachsJSON)
	ids := make([]int32, 0, len(firstReachs))
	for id := range firstReachs {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if fr := firstReachs[id]; fr != nil {
			resp.FirstReaches = append(resp.FirstReaches, buildPbRankFirstReach(fr))
		}
	}
	return resp, nil
}

// RankRewardClaim ports RankHandler.receiveReward (2300002).
func (s *Service) RankRewardClaim(ctx context.Context, pid int64, rankType, rewardID int32) (*pb.RankRewardResponse, error) {
	rt, ok := findRankType(rankType)
	if !ok {
		return nil, bizerr.New(bizerr.RankTypeMiss)
	}
	rr, err := s.getRankRewardEntity(ctx, rt.value)
	if err != nil {
		return nil, err
	}
	if rewardID > rr.RewardID {
		return nil, bizerr.New(bizerr.RankNoReceivedReward)
	}
	rp, err := s.getRankPlayerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	typeRewards := parseRankTypeRewards(rp.TypeRewardsJSON)
	data := typeRewards[rt.value]
	if data == nil {
		data = &rankRewardData{RankType: rt.value, Rewards: []int32{}}
		typeRewards[rt.value] = data
	}
	for _, id := range data.Rewards {
		if id == rewardID {
			return nil, bizerr.New(bizerr.RankReceivedReward)
		}
	}
	cfg, ok := s.tables.RankReward.GetInTypeRewardIdIndex(rt.value, rewardID)
	if !ok {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	data.Rewards = append(data.Rewards, rewardID)
	rp.TypeRewardsJSON = encodeRankTypeRewards(typeRewards)
	if err := s.rankPlayers.Update(ctx, rp); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Reward, NoticeTips, GameCauseRankReward, ""); err != nil {
		return nil, err
	}
	return &pb.RankRewardResponse{RankType: rankType, RewardId: data.Rewards}, nil
}

// registerRankEvents wires the rank listeners of the migrated rank types.
// In Java EventDispatcher merges concrete listeners before ITaskEvent
// handlers.
func (s *Service) registerRankEvents() {
	// LevelRankService.listen(PlayerUpLevelEvent)
	eventbus.Subscribe(s.events, func(ctx context.Context, e PlayerUpLevelEvent) {
		if e.Player == nil {
			return
		}
		if err := s.updateRank(ctx, 1, e.Player.ID, int64(e.Player.Level), 0); err != nil {
			slog.Error("rank update failed", "rankType", 1, "playerID", e.Player.ID, "err", err)
			return
		}
		if err := s.updateRankReward(ctx, 1, e.Player.ID, int64(e.Player.Level)); err != nil {
			slog.Error("rank reward update failed", "rankType", 1, "playerID", e.Player.ID, "err", err)
		}
	})
	// FightingRankService.listen / HeroesRankService.listen(MainlineFormationChangeEvent)
	eventbus.Subscribe(s.events, func(ctx context.Context, e MainlineFormationChangeEvent) {
		f, err := s.getFormationEntity(ctx, e.Pid, BattleTypeMainline)
		if err != nil {
			slog.Error("rank formation load failed", "playerID", e.Pid, "err", err)
			return
		}
		if err := s.updateRank(ctx, 2, e.Pid, f.Fighting, 0); err != nil {
			slog.Error("rank update failed", "rankType", 2, "playerID", e.Pid, "err", err)
		} else if err := s.updateRankReward(ctx, 2, e.Pid, f.Fighting); err != nil {
			slog.Error("rank reward update failed", "rankType", 2, "playerID", e.Pid, "err", err)
		}
		var fighting int64
		heroErr := error(nil)
		for identity := range parseFormationPositions(f.PositionsJSON) {
			v, err := s.calculateInitFighting(ctx, e.Pid, identity)
			if err != nil {
				heroErr = err
				break
			}
			fighting += v
		}
		if heroErr != nil {
			slog.Error("rank hero fighting failed", "playerID", e.Pid, "err", heroErr)
			return
		}
		if err := s.updateRank(ctx, 3, e.Pid, fighting, 0); err != nil {
			slog.Error("rank update failed", "rankType", 3, "playerID", e.Pid, "err", err)
			return
		}
		if err := s.updateRankReward(ctx, 3, e.Pid, fighting); err != nil {
			slog.Error("rank reward update failed", "rankType", 3, "playerID", e.Pid, "err", err)
		}
	})
	// EquipRankService.listen(EquipWearChangEvent)
	eventbus.Subscribe(s.events, func(ctx context.Context, e EquipWearChangEvent) {
		wear, err := s.getEquipWearEntity(ctx, e.Pid)
		if err != nil {
			slog.Error("rank equip wear load failed", "playerID", e.Pid, "err", err)
			return
		}
		var total int64
		for _, equipID := range sortedEquipWearingValues(parseEquipWearing(wear.WearingJSON)) {
			eq, err := s.getEquipEntity(ctx, e.Pid, equipID)
			if err != nil {
				slog.Error("rank equip load failed", "playerID", e.Pid, "err", err)
				return
			}
			if eq != nil {
				total += eq.Score
			}
		}
		if total <= 0 {
			return
		}
		if err := s.updateRank(ctx, 4, e.Pid, total, 0); err != nil {
			slog.Error("rank update failed", "rankType", 4, "playerID", e.Pid, "err", err)
			return
		}
		if err := s.updateRankReward(ctx, 4, e.Pid, total); err != nil {
			slog.Error("rank reward update failed", "rankType", 4, "playerID", e.Pid, "err", err)
		}
	})
	// VillageRankService.listen(VillageLevelEvent)
	eventbus.Subscribe(s.events, func(ctx context.Context, e VillageLevelEvent) {
		s.rankVillageListen(ctx, e)
	})
	// PurgatoryRankService.listen(PurgatoryLevelEvent)
	eventbus.Subscribe(s.events, func(ctx context.Context, e PurgatoryLevelEvent) {
		s.rankPurgatoryListen(ctx, e)
	})
	// TowerNormalRankService.listen(TowerWinEvent)
	eventbus.Subscribe(s.events, func(ctx context.Context, e TowerWinEvent) {
		s.rankTowerListen(ctx, e)
	})
	// MainlineFogRankService.listen(FogOpenEvent)
	eventbus.Subscribe(s.events, func(ctx context.Context, e FogOpenEvent) {
		scene, err := s.getMainlineSceneOrThrow(ctx, e.PlayerID, e.SceneID)
		if err != nil {
			slog.Error("rank fog scene load failed", "playerID", e.PlayerID, "sceneID", e.SceneID, "err", err)
			return
		}
		n := int64(len(parseInt32List(jsonOr(scene.FogsJSON, "[]"))))
		if n <= 0 {
			return
		}
		if err := s.updateRank(ctx, 7, e.PlayerID, n, 0); err != nil {
			slog.Error("rank update failed", "rankType", 7, "playerID", e.PlayerID, "err", err)
			return
		}
		if err := s.updateRankReward(ctx, 7, e.PlayerID, n); err != nil {
			slog.Error("rank reward update failed", "rankType", 7, "playerID", e.PlayerID, "err", err)
		}
	})
}
