package game

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// villageParam ports module.villagedefense.struct.VillageParam (battle
// extraParam): soul stone exp and built fence count.
type villageParam struct {
	Exp      int32
	BuildNum int32
}

// getVillageSystemEntity ports VillageSystemService.getEntity(): the global
// season row of the current game server, created on first use with round=1
// and next_reset_time = nextWeekMondayOTime() (same Calendar quirk as the
// other weekly systems).
func (s *Service) getVillageSystemEntity(ctx context.Context) (*store.VillageSystem, error) {
	serverID := int32(s.cfg.GameServerID)
	row, err := s.villageSystems.Get(ctx, serverID)
	if err != nil {
		return nil, err
	}
	if row != nil {
		return row, nil
	}
	row = &store.VillageSystem{
		ServerID:      serverID,
		Round:         1,
		NextResetTime: nextWeekMondayOTime(time.Now()),
	}
	if err := s.villageSystems.Insert(ctx, row); err != nil {
		if store.IsDuplicateKey(err) {
			if cur, e2 := s.villageSystems.Get(ctx, serverID); e2 == nil && cur != nil {
				return cur, nil
			}
		}
		return nil, err
	}
	return row, nil
}

// getVillageEntity ports VillageService.getEntity
// (PlayerOneToOneResetableService): load or create the row (round=1,
// daily_time=now), then apply the daily reset (when now > daily_time: advance
// daily_time to nextDayOTime; if challenge_times > 0 grant one season ticket
// with NoticeType.SLIENT / GameCause.VILLAGE_TICKET; challenge_times = 0) and
// the special reset (when round != village_system.round: subtract
// village_break_level * gap from level, clamped at 0, round = system.round).
func (s *Service) getVillageEntity(ctx context.Context, pid int64) (*store.Village, error) {
	row, err := s.villages.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		row = &store.Village{Pid: pid, Round: 1, DailyTime: now}
		if err := s.villages.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.villages.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				return nil, fmt.Errorf("village row missing after duplicate insert")
			}
		}
	}
	needUpdate := false
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		// 发免费门票 昨天的没用 今天不发
		if row.ChallengeTimes > 0 {
			bt := s.tables.BattleType.Get(BattleTypeVillageDefense)
			if bt == nil || len(bt.FreeTicket) == 0 {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			ticket := bt.FreeTicket[0]
			if _, err := s.ThingAddCause(ctx, pid, []design.Item{{Item: ticket.Item, Num: ticket.Num}},
				NoticeSilent, GameCauseVillageTicket, ""); err != nil {
				return nil, err
			}
		}
		row.ChallengeTimes = 0
		needUpdate = true
	}
	vs, err := s.getVillageSystemEntity(ctx)
	if err != nil {
		return nil, err
	}
	if row.Round != vs.Round {
		gap := vs.Round - row.Round
		minus := int32(s.tables.BattleConst.Int("village_break_level")) * gap
		row.Round = vs.Round
		row.Level -= minus
		if row.Level < 0 {
			row.Level = 0
		}
		needUpdate = true
	}
	if needUpdate {
		if err := s.villages.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// PushVillage ports VillageDefenseHandler.pushInfo (DETAIL): VillageInfoResponse(2700001).
func (s *Service) PushVillage(ctx context.Context, playerID int64) (proto.Message, error) {
	village, err := s.getVillageEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	vs, err := s.getVillageSystemEntity(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.VillageInfoResponse{
		Level:         village.Level,
		TodayTimes:    village.ChallengeTimes,
		NextResetTime: vs.NextResetTime.UnixMilli(),
	}, nil
}

// VillageConfirmHero ports VillageDefenseHandler.confirmHero (2700003): add
// the requested owned hero to the current battle's ATK team as an aid hero.
func (s *Service) VillageConfirmHero(ctx context.Context, pid int64, heroID int32) (*pb.VillageConfirmHeroResponse, error) {
	c := s.getCurrBattleContext(pid)
	if c == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	hero, err := s.getHeroEntity(ctx, pid, heroID)
	if err != nil {
		return nil, err
	}
	if hero == nil {
		return nil, bizerr.New(bizerr.HeroNotExist, fmt.Sprint(heroID))
	}
	// context.addAidHero(hero, TeamSide.ATK): spawnHero + addAidSprite
	sp := s.spawnHero(c, hero, teamAtk)
	c.allSprites[sp.ID] = sp
	c.atkTeam.addSprite(sp)
	return &pb.VillageConfirmHeroResponse{HeroId: heroID, Sprite: buildPbSprite(sp)}, nil
}

// VillageSweep ports VillageDefenseHandler.sweep (2700002): cost one season
// ticket (GameCause.VILLAGE_SWEEP), increment challenge_times and grant the
// level reward + random reward packs with NoticeType.NORMAL.
func (s *Service) VillageSweep(ctx context.Context, pid int64, level int32) (*pb.VillageSweepResponse, error) {
	village, err := s.getVillageEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if village.Level < level {
		return nil, bizerr.New(bizerr.VillageLevelUnfinished)
	}
	bt := s.tables.BattleType.Get(BattleTypeVillageDefense)
	if bt == nil || len(bt.FreeTicket) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	ticket := bt.FreeTicket[0]
	if _, err := s.ThingCostCause(ctx, pid, []design.Item{{Item: ticket.Item, Num: 1}},
		NoticeSilent, GameCauseVillageSweep, ""); err != nil {
		return nil, err
	}
	village.ChallengeTimes++
	if err := s.villages.Update(ctx, village); err != nil {
		return nil, err
	}
	fairyland := s.tables.Fairyland.Get(level)
	if fairyland == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var rewardThings []design.Item
	if len(fairyland.Reward) > 0 {
		rewardThings = append(rewardThings, fairyland.Reward[0])
	}
	rewardThings = append(rewardThings, s.randomRewards(fairyland.RandomReward)...)
	if _, err := s.ThingAddCause(ctx, pid, rewardThings, NoticeNormal, GameCauseVillageSweep, ""); err != nil {
		return nil, err
	}
	return &pb.VillageSweepResponse{}, nil
}

// VillageBuild ports VillageDefenseHandler.build (2700004): cost the current
// level fence build (GameCause.VILLAGE_BUILD), increment battle build_num
// (max 3).
func (s *Service) VillageBuild(ctx context.Context, pid int64) (*pb.VillageBuildResponse, error) {
	c := s.getCurrBattleContext(pid)
	if c == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	if c.villageParam == nil {
		c.villageParam = &villageParam{}
	}
	if c.villageParam.BuildNum >= 3 {
		return nil, bizerr.New(bizerr.VillageBuildLimit)
	}
	fairyland := s.tables.Fairyland.Get(c.sceneID)
	if fairyland == nil || len(fairyland.FenceBuild) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if _, err := s.ThingCostCause(ctx, pid, fairyland.FenceBuild,
		NoticeSilent, GameCauseVillageBuild, ""); err != nil {
		return nil, err
	}
	c.villageParam.BuildNum++
	return &pb.VillageBuildResponse{BuildNum: c.villageParam.BuildNum}, nil
}

// ---------- VillagePointStorer (ItemType.VILLAGE_POINT, item kind 9) ----------

// villagePointStorer ports VillageStorer: adds/costs village.point and writes
// x1_4_log.village_YYYYMM.
type villagePointStorer struct{}

func (villagePointStorer) kind() int32     { return design.ItemKindVillagePoint }
func (villagePointStorer) lackCode() int32 { return bizerr.VillagePointLack }

func (villagePointStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	row, err := s.getVillageEntity(ctx, pid)
	if err != nil || row == nil {
		return 0, err
	}
	return row.Point, nil
}

func (villagePointStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error) {
	row, err := s.getVillageEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row.Point += total
	if err := s.villages.Update(ctx, row); err != nil {
		return nil, err
	}
	details := detailsFromItems(items)
	s.writeVillageLog(ctx, pid, details, 1, row.Point, cause, remark)
	return details, nil
}

func (st villagePointStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	return st.doCostCause(ctx, s, pid, items, 0, "")
}

func (villagePointStorer) doCostCause(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error) {
	row, err := s.getVillageEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row.Point -= total
	if err := s.villages.Update(ctx, row); err != nil {
		return nil, err
	}
	details := detailsFromItems(items)
	s.writeVillageLog(ctx, pid, details, -1, row.Point, cause, remark)
	return details, nil
}

// writeVillageLog ports NumberThingStorer.afterAdd/afterCost: one log row per
// detail with the post-change curr and the ItemType desc thing name.
func (s *Service) writeVillageLog(ctx context.Context, pid int64, details []thingDetail, sign int64, curr int64, cause int32, remark string) {
	if s.villageLogs == nil || len(details) == 0 {
		return
	}
	ownerName := ""
	if p, err := s.players.GetByID(ctx, pid); err == nil && p != nil {
		ownerName = p.Nick
	}
	now := time.Now()
	logs := make([]store.VillageLog, 0, len(details))
	for _, d := range details {
		logs = append(logs, store.VillageLog{
			OwnerID:       pid,
			OwnerName:     ownerName,
			ThingID:       d.ThingID,
			ThingName:     "村庄积分",
			Delta:         sign * d.Num,
			Curr:          curr,
			GameCause:     cause,
			GameCauseText: gameCauseText(cause),
			Time:          now,
			Remark:        remark,
		})
	}
	if err := s.villageLogs.Insert(ctx, logs); err != nil {
		slog.Error("village log insert failed", "playerID", pid, "err", err)
	}
}

// ---------- VillageDefenseBattleProcessor ----------

func (s *Service) getVillageContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.villageCtx[pid]
}

func (s *Service) setVillageContext(pid int64, bc *battleContext) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	s.villageCtx[pid] = bc
	s.currBattle[pid] = bc
}

func (s *Service) removeVillageContext(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.villageCtx, pid)
}

// onVillageLogout ports BaseBattleProcessor.listen(PlayerLogoutEvent) for
// VILLAGE_DEFENSE (cleanOnLogout=true).
func (s *Service) onVillageLogout(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.villageCtx, pid)
	if bc := s.currBattle[pid]; bc != nil && bc.battleType == BattleTypeVillageDefense {
		delete(s.currBattle, pid)
	}
}

// villageRefreshMonster ports VillageDefenseBattleProcessor.refreshMonster:
// spawn the monsters of wave context.stage for difficulty
// sceneId + (round-1)*6 whose pos matches the spawn point (one sprite per
// matching entry; num is ignored like getSpriteList).
func (s *Service) villageRefreshMonster(ctx context.Context, c *battleContext, mp design.MapSpawnPoint) ([]*battleSprite, error) {
	village, err := s.getVillageEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	cfg := s.tables.FairylandMonster.FindInDifficultyWaveIndex(
		c.sceneID+(village.Round-1)*6, c.stage)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var out []*battleSprite
	for _, m := range cfg.Monsters {
		if m.Pos != mp.ID {
			continue
		}
		mc := s.tables.Monster.Get(m.MonsterID)
		if mc == nil {
			slog.Error("未找到怪物", "monsterPoint", mp.ID, "monster", m.MonsterID)
			continue
		}
		sp := s.spawnMonster(c, mc, teamDef, cfg.RefreshType, int32(mp.X), int32(mp.Y))
		out = append(out, sp)
	}
	return out, nil
}

// dropSkillBook ports DungeonBookCache.dropSkillBook: 1..10000 <=
// drop_book_rate, then weighted pick over DungeonBook rows; 0 when no drop.
func (s *Service) dropSkillBook() int32 {
	if closeClose(1, 10000) > int32(s.tables.BattleConst.Int("drop_book_rate")) {
		return 0
	}
	rows := s.tables.DungeonBook.All()
	if len(rows) == 0 {
		return 0
	}
	var total int32
	for _, r := range rows {
		total += r.Weight
	}
	if total <= 0 {
		return 0
	}
	pick := closeClose(1, total)
	var acc int32
	for _, r := range rows {
		acc += r.Weight
		if pick <= acc {
			if r.ID > 0 {
				return r.ID
			}
			return 0
		}
	}
	return 0
}

// villageOnKillSprite ports VillageDefenseBattleProcessor.onKillSprite: marks
// the requested sprites dead (no side filtering), returns RebornTime=-1; DEF
// sprites drop a random skill book and roll village_soul_stone_rate to add one
// VillageParam.exp (soul stone exp).
func (s *Service) villageOnKillSprite(c *battleContext, spriteIDs []int32) []*pb.PbKillSprite {
	result := make([]*pb.PbKillSprite, 0, len(spriteIDs))
	for _, sid := range spriteIDs {
		sp := c.allSprites[sid]
		if sp == nil {
			continue
		}
		sp.Alive = false
		b := &pb.PbKillSprite{Id: sp.ID, RebornTime: -1}
		if sp.Side == teamDef {
			b.Book = s.dropSkillBook()
			if closeClose(1, 10000) <= int32(s.tables.BattleConst.Int("village_soul_stone_rate")) {
				if c.villageParam != nil {
					c.villageParam.Exp++
				}
			}
		}
		result = append(result, b)
	}
	return result
}

// villageRandomHero ports VillageDefenseBattleProcessor.randomHero: pick up
// to 3 owned heroes whose identity is not a key in atkTeam's sprite map
// (Java compares hero identity with sprite IDs, so in practice all owned
// heroes), weighted equally via DropUtil.randomDifDrop.
func (s *Service) villageRandomHero(ctx context.Context, pid int64) ([]*pb.PbHero, error) {
	c := s.getCurrBattleContext(pid)
	if c == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	heroes, err := s.heroes.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	heroMap := make(map[int32]*store.Hero, len(heroes))
	var identities []int32
	for _, h := range heroes {
		if _, ok := heroMap[h.Identity]; !ok {
			identities = append(identities, h.Identity)
		}
		heroMap[h.Identity] = h
	}
	var cands []dropCandidate
	for _, identity := range identities {
		if _, ok := c.atkTeam.all[identity]; ok {
			continue
		}
		cands = append(cands, dropCandidate{id: identity, rate: 1})
	}
	if len(cands) == 0 {
		return nil, nil
	}
	picked := randomDifDrop(cands, 3)
	out := make([]*pb.PbHero, 0, len(picked))
	for _, d := range picked {
		if h := heroMap[d.id]; h != nil {
			out = append(out, buildPbHero(h, false))
		}
	}
	return out, nil
}

type dropCandidate struct {
	id   int32
	rate int32
}

// randomDifDrop ports DropUtil.randomDifDrop(list, count): weighted draw
// without replacement; if count >= len(list) the original list is returned.
func randomDifDrop(cands []dropCandidate, count int) []dropCandidate {
	if len(cands) == 0 || count <= 0 {
		return nil
	}
	if count >= len(cands) {
		out := make([]dropCandidate, len(cands))
		copy(out, cands)
		return out
	}
	arr := make([]dropCandidate, len(cands))
	copy(arr, cands)
	alive := make([]bool, len(arr))
	total := 0
	for i := range arr {
		alive[i] = true
		total += int(arr[i].rate)
	}
	results := make([]dropCandidate, 0, count)
	for i := 0; i < count && total > 0; i++ {
		rnd := int(closeClose(1, int32(total)))
		value := 0
		for j := range arr {
			if !alive[j] {
				continue
			}
			value += int(arr[j].rate)
			if rnd <= value {
				if arr[j].id > 0 {
					alive[j] = false
					total -= int(arr[j].rate)
					results = append(results, arr[j])
				}
				break
			}
		}
	}
	return results
}

// checkVillageBattleEnd ports VillageDefenseBattleProcessor.checkBattleEnd.
func (s *Service) checkVillageBattleEnd(ctx context.Context, c *battleContext) (*pb.PbBattleEndData, error) {
	bt := s.tables.BattleType.Get(BattleTypeVillageDefense)
	if bt == nil || len(bt.FreeTicket) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	ticket := bt.FreeTicket[0]
	// context.isAtkTeamAllDead() (canRebornWithTime=false -> simple dead check)
	if isTeamAllDeadNoReborn(c.atkTeam) {
		if _, err := s.ThingCostCause(ctx, c.playerID, []design.Item{{Item: ticket.Item, Num: 1}},
			NoticeSilent, GameCauseVillageChallenge, ""); err != nil {
			return nil, err
		}
		s.removeVillageContext(c.playerID)
		s.returnToMainlineScene(c.playerID)
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_FAIL}, nil
	}
	result := &pb.PbVillageBattleResult{}
	// 魂石足够时添加一个英雄
	if c.villageParam != nil && c.villageParam.Exp == 20 {
		hs, err := s.villageRandomHero(ctx, c.playerID)
		if err != nil {
			return nil, err
		}
		result.Heros = append(result.Heros, hs...)
	}
	if !isTeamAllDeadNoReborn(c.defTeam) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_BATTLING}, nil
	}
	village, err := s.getVillageEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	cfgs := s.tables.FairylandMonster.FindInDifficultyCollector(village.Level + (village.Round-1)*6)
	if cfgs == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if c.stage < int32(len(cfgs)) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_DEF_ALL_DEAD_NEXT}, nil
	}
	// 扣除门票
	if _, err := s.ThingCostCause(ctx, c.playerID, []design.Item{{Item: ticket.Item, Num: 1}},
		NoticeSilent, GameCauseVillageChallenge, ""); err != nil {
		return nil, err
	}
	if village.Level < c.sceneID {
		village.Level = c.stage
		if err := s.villages.Update(ctx, village); err != nil {
			return nil, err
		}
	}
	// 抛出通过事件
	eventbus.Post(ctx, s.events, VillageLevelEvent{Pid: c.playerID, Level: c.sceneID})
	// 合并奖励
	fairyland := s.tables.Fairyland.Get(c.sceneID)
	if fairyland == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var rewardThings []design.Item
	if len(fairyland.Reward) > 0 {
		rewardThings = append(rewardThings, fairyland.Reward[0])
	}
	rewardThings = append(rewardThings, s.randomRewards(fairyland.RandomReward)...)
	receipt, err := s.ThingAddCause(ctx, c.playerID, rewardThings, NoticeSilent, GameCauseVillageComplete, "")
	if err != nil {
		return nil, err
	}
	// 战斗结束的时候移除上下文信息
	s.removeVillageContext(c.playerID)
	s.returnToMainlineScene(c.playerID)
	// 构建返回数据
	result.Level = c.stage
	for _, d := range receipt.details {
		result.Rewards = append(result.Rewards, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
	}
	data, _ := proto.Marshal(result)
	return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_WIN, Data: data}, nil
}

// ---------- rank settlement helpers (VillageSystemService.runInSchedule) ----------

// allRankers ports PlayerRankService.getAll (in-memory top list snapshot).
func (s *Service) allRankers(ctx context.Context, typ int32) ([]*store.Ranker, error) {
	s.rankMu.Lock()
	defer s.rankMu.Unlock()
	top, err := s.rankTop(ctx, typ)
	if err != nil {
		return nil, err
	}
	return top.all(), nil
}

// clearRankTop ports PlayerRankService.clearRank (clears the in-memory top
// list only, not the ranker rows).
func (s *Service) clearRankTop(ctx context.Context, typ int32) error {
	s.rankMu.Lock()
	defer s.rankMu.Unlock()
	top, err := s.rankTop(ctx, typ)
	if err != nil {
		return err
	}
	top.clear()
	return nil
}

// settleVillageSystem ports VillageSystemService.runInSchedule +
// DungeonSystemService.settle. The Java timer is disabled
// (//@Component on VillageTimer), so this is not scheduled; it is kept
// faithful for completeness/tests.
func (s *Service) settleVillageSystem(ctx context.Context, entity *store.VillageSystem) error {
	if !time.Now().After(entity.NextResetTime) {
		return nil
	}
	bt := s.tables.BattleType.Get(BattleTypeVillageDefense)
	if bt == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	rankers, err := s.allRankers(ctx, 6)
	if err != nil {
		return err
	}
	rankMails := make([]*store.Mail, 0, len(rankers))
	for i, ranker := range rankers {
		rank := int32(i + 1)
		rewards := s.tables.VillageRank.GetRankReward(rank)
		mail, err := s.newMail(ctx, ranker.EntityID, MailTemplateVillageRankFinish, nil,
			mailArgsOf(ranker.EntityID, rank), rewards, GameCauseVillageRankFinish)
		if err != nil {
			return err
		}
		rankMails = append(rankMails, mail)
	}
	if err := s.sendMails(ctx, rankMails, NoticeNormal); err != nil {
		return err
	}
	if err := s.clearRankTop(ctx, 6); err != nil {
		return err
	}
	backLevel := s.tables.BattleConst.Int("village_break_level")
	for _, ranker := range rankers {
		score := ranker.Score - backLevel
		if score <= 0 {
			continue
		}
		if err := s.updateRank(ctx, 6, ranker.EntityID, score, 0); err != nil {
			return err
		}
	}
	entity.Round++
	entity.NextResetTime = nextWeekMondayOTime(time.Now())
	return s.villageSystems.Update(ctx, entity)
}

// rankVillageListen ports VillageRankService.listen(VillageLevelEvent).
func (s *Service) rankVillageListen(ctx context.Context, e VillageLevelEvent) {
	village, err := s.getVillageEntity(ctx, e.Pid)
	if err != nil {
		slog.Error("rank village load failed", "playerID", e.Pid, "err", err)
		return
	}
	if village.Level < e.Level {
		if err := s.updateRank(ctx, 6, e.Pid, int64(e.Level), 0); err != nil {
			slog.Error("rank update failed", "rankType", 6, "playerID", e.Pid, "err", err)
		}
	}
}
