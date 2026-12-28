package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// purgatoryParam ports module.purgatory.struct.PurgatoryParam (battle
// extraParam): plus flag, formation bonus (0; Java TODO) and round at entry.
type purgatoryParam struct {
	PlusFlag      int32
	FormationPlus int32
	Round         int32
}

// purgatoryAttr mirrors com.xiugou.x1.battle.config.Attr as stored in the
// purgatory.attrs Gson map.
type purgatoryAttr struct {
	AttrID int32 `json:"attrId"`
	Value  int64 `json:"value"`
}

// parsePurgatoryAttrs parses the purgatory.attrs JSON (Gson
// Map<Integer,Attr>) tolerantly; empty/null/invalid become an empty map.
func parsePurgatoryAttrs(raw string) map[int32]purgatoryAttr {
	out := map[int32]purgatoryAttr{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return map[int32]purgatoryAttr{}
	}
	if out == nil {
		out = map[int32]purgatoryAttr{}
	}
	return out
}

// encodePurgatoryAttrs encodes the attrs map with keys in ascending numeric
// order and field order attrId/value (Gson field declaration order).
func encodePurgatoryAttrs(attrs map[int32]purgatoryAttr) string {
	if len(attrs) == 0 {
		return "{}"
	}
	keys := make([]int32, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(strconv.Itoa(int(k)))
		b.Write(kb)
		b.WriteByte(':')
		b.WriteString(`{"attrId":`)
		b.WriteString(strconv.Itoa(int(attrs[k].AttrID)))
		b.WriteString(`,"value":`)
		b.WriteString(strconv.FormatInt(attrs[k].Value, 10))
		b.WriteByte('}')
	}
	b.WriteByte('}')
	return b.String()
}

// getPurgatorySystemEntity ports PurgatorySystemService.getEntity(): the
// global season row of the current game server, created on first use with
// round=1 and next_reset_time = shopSystemService.resetTimeByOpening(7).
func (s *Service) getPurgatorySystemEntity(ctx context.Context) (*store.PurgatorySystem, error) {
	serverID := int32(s.cfg.GameServerID)
	row, err := s.purgatorySystems.Get(ctx, serverID)
	if err != nil {
		return nil, err
	}
	if row != nil {
		return row, nil
	}
	next, err := s.shopResetTimeByOpening(ctx, 7, time.Now())
	if err != nil {
		return nil, err
	}
	row = &store.PurgatorySystem{ServerID: serverID, Round: 1, NextResetTime: next}
	if err := s.purgatorySystems.Insert(ctx, row); err != nil {
		if store.IsDuplicateKey(err) {
			if cur, e2 := s.purgatorySystems.Get(ctx, serverID); e2 == nil && cur != nil {
				return cur, nil
			}
		}
		return nil, err
	}
	return row, nil
}

// getPurgatoryEntity ports PurgatoryService.getEntity
// (PlayerOneToOneResetableService): load or create the row (round from the
// global system, daily_time=now, attrs {}), then apply the daily reset (when
// now > daily_time: advance daily_time to nextDayOTime and clear free_times)
// and the special reset (when round != purgatory_system.round: subtract
// purgatory_break_level * gap from level, delete attrs whose level key is
// above the new level, clamp level at 0, round = system.round).
func (s *Service) getPurgatoryEntity(ctx context.Context, pid int64) (*store.Purgatory, error) {
	row, err := s.purgatories.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		vs, err := s.getPurgatorySystemEntity(ctx)
		if err != nil {
			return nil, err
		}
		row = &store.Purgatory{Pid: pid, Round: vs.Round, AttrsJSON: "{}", DailyTime: now}
		if err := s.purgatories.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.purgatories.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				return nil, fmt.Errorf("purgatory row missing after duplicate insert")
			}
		}
	}
	needUpdate := false
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		row.FreeTimes = 0
		needUpdate = true
	}
	vs, err := s.getPurgatorySystemEntity(ctx)
	if err != nil {
		return nil, err
	}
	if row.Round != vs.Round {
		gap := vs.Round - row.Round
		minus := int32(s.tables.BattleConst.Int("purgatory_break_level")) * gap
		row.Round = vs.Round
		row.Level -= minus
		attrs := parsePurgatoryAttrs(row.AttrsJSON)
		for attrLevel := range attrs {
			if attrLevel > row.Level {
				delete(attrs, attrLevel)
			}
		}
		row.AttrsJSON = encodePurgatoryAttrs(attrs)
		if row.Level < 0 {
			row.Level = 0
		}
		needUpdate = true
	}
	if needUpdate {
		if err := s.purgatories.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// PushPurgatory ports PurgatoryHandler.pushInfo (DETAIL):
// PurgatoryInfoResponse(2600001). Java does not set `times` (0 always).
func (s *Service) PushPurgatory(ctx context.Context, pid int64) (proto.Message, error) {
	p, err := s.getPurgatoryEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	vs, err := s.getPurgatorySystemEntity(ctx)
	if err != nil {
		return nil, err
	}
	resp := &pb.PurgatoryInfoResponse{
		Level:         p.Level,
		FreeTimes:     p.FreeTimes,
		NextResetTime: vs.NextResetTime.UnixMilli(),
	}
	attrs := parsePurgatoryAttrs(p.AttrsJSON)
	keys := make([]int32, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, k := range keys {
		a := attrs[k]
		resp.Attrs = append(resp.Attrs, &pb.PbLevelAttr{
			Level:  k,
			PbAttr: &pb.PbAttr{AttrId: a.AttrID, Value: a.Value},
		})
	}
	return resp, nil
}

// purgatoryAttrByStash ports PurgatoryService.getAttrByStashId:
// PurgatoryAttrCache.getInStashIdCollector(stashId) + DropUtil.randomDrop
// (weighted by weight).
func (s *Service) purgatoryAttrByStash(ctx context.Context, stashID int32) (*purgatoryAttr, error) {
	rows := s.tables.PurgatoryAttr.InStashCollector(stashID)
	if len(rows) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var total int32
	for _, r := range rows {
		total += r.Weight
	}
	if total <= 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	pick := closeClose(1, total)
	var acc int32
	for _, r := range rows {
		acc += r.Weight
		if pick <= acc {
			return &purgatoryAttr{AttrID: r.Attr.Key, Value: int64(r.Attr.Value)}, nil
		}
	}
	return nil, bizerr.New(bizerr.DesignNotFound)
}

// PurgatoryBuyRefineItem ports PurgatoryHandler.buyRefineItem (2600005):
// cost battleConst purgatory_buy_refine_item (GameCause.PURGATORY_BUY_REFINE),
// then grant one PurgatoryRefine(1).cost thing with NoticeType.TIPS.
func (s *Service) PurgatoryBuyRefineItem(ctx context.Context, pid int64) (*pb.PurgatoryBuyRefineItemResponse, error) {
	cost := s.tables.BattleConst.Items("purgatory_buy_refine_item")
	if len(cost) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if _, err := s.ThingCostCause(ctx, pid, cost, NoticeSilent, GameCausePurgatoryBuyRefine, ""); err != nil {
		return nil, err
	}
	cfg := s.tables.PurgatoryRefine.Get(1)
	if cfg == nil || len(cfg.Cost) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	itemID := cfg.Cost[0].Item
	if _, err := s.ThingAddCause(ctx, pid, []design.Item{{Item: itemID, Num: 1}},
		NoticeTips, GameCausePurgatoryBuyRefine, ""); err != nil {
		return nil, err
	}
	return &pb.PurgatoryBuyRefineItemResponse{Rewards: &pb.PbItem{Item: itemID, Num: 1}}, nil
}

// PurgatoryBuyPlusTimes ports PurgatoryHandler.buyPlusTimes (2600002):
// requires free_times >= 2 (2600003 "还有免费洗炼次数"), costs battleConst
// purgatory_buy_plus_times (GameCause.PURGATORY_BUY_PLUS_TIMES), plus_times++.
func (s *Service) PurgatoryBuyPlusTimes(ctx context.Context, pid int64) (*pb.PurgatoryBuyPlusTimesResponse, error) {
	p, err := s.getPurgatoryEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p.FreeTimes >= 2 {
		return nil, bizerr.New(bizerr.PurgatoryHaveFreeTimes)
	}
	cost := s.tables.BattleConst.Items("purgatory_buy_plus_times")
	if len(cost) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if _, err := s.ThingCostCause(ctx, pid, cost, NoticeSilent, GameCausePurgatoryBuyPlus, ""); err != nil {
		return nil, err
	}
	p.PlusTimes++
	if err := s.purgatories.Update(ctx, p); err != nil {
		return nil, err
	}
	return &pb.PurgatoryBuyPlusTimesResponse{Times: p.PlusTimes}, nil
}

// PurgatoryRefine ports PurgatoryHandler.refine (2600003): level must be <=
// current purgatory.level (2600004); cost PurgatoryRefine(refine_times+1)
// passCost when status==1 else cost (GameCause.PURGATORY_REFINE); status==1
// increments refine_times; roll a weighted attr from the level's attrStash and
// store it at attrs[level].
func (s *Service) PurgatoryRefine(ctx context.Context, pid int64, level, status int32) (*pb.PurgatoryRefineResponse, error) {
	p, err := s.getPurgatoryEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if level > p.Level {
		return nil, bizerr.New(bizerr.PurgatoryLevelNotDone)
	}
	cfg := s.tables.PurgatoryRefine.Get(p.RefineTimes + 1)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	cost := cfg.Cost
	if status == 1 {
		cost = cfg.PassCost
	}
	if len(cost) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if _, err := s.ThingCostCause(ctx, pid, cost, NoticeSilent, GameCausePurgatoryRefine, ""); err != nil {
		return nil, err
	}
	if status == 1 {
		p.RefineTimes++
	}
	pcfg := s.tables.Purgatory.Get(level)
	if pcfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	attr, err := s.purgatoryAttrByStash(ctx, pcfg.AttrStash)
	if err != nil {
		return nil, err
	}
	attrs := parsePurgatoryAttrs(p.AttrsJSON)
	attrs[level] = *attr
	p.AttrsJSON = encodePurgatoryAttrs(attrs)
	if err := s.purgatories.Update(ctx, p); err != nil {
		return nil, err
	}
	return &pb.PurgatoryRefineResponse{Attr: &pb.PbAttr{AttrId: attr.AttrID, Value: attr.Value}}, nil
}

// ---------- PurgatoryPointsStorer (ItemType.PURGATORY_POINTS, kind 10) ----------

type purgatoryPointStorer struct{}

func (purgatoryPointStorer) kind() int32     { return design.ItemKindPurgatoryPoints }
func (purgatoryPointStorer) lackCode() int32 { return bizerr.PurgatoryPointsLack }

func (purgatoryPointStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	row, err := s.getPurgatoryEntity(ctx, pid)
	if err != nil || row == nil {
		return 0, err
	}
	return row.Points, nil
}

func (purgatoryPointStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error) {
	row, err := s.getPurgatoryEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row.Points += total
	if err := s.purgatories.Update(ctx, row); err != nil {
		return nil, err
	}
	details := detailsFromItems(items)
	s.writePurgatoryLog(ctx, pid, details, 1, row.Points, cause, remark)
	return details, nil
}

func (st purgatoryPointStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	return st.doCostCause(ctx, s, pid, items, 0, "")
}

func (purgatoryPointStorer) doCostCause(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error) {
	row, err := s.getPurgatoryEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row.Points -= total
	if err := s.purgatories.Update(ctx, row); err != nil {
		return nil, err
	}
	details := detailsFromItems(items)
	s.writePurgatoryLog(ctx, pid, details, -1, row.Points, cause, remark)
	return details, nil
}

// writePurgatoryLog ports NumberThingStorer.afterAdd/afterCost: one
// purgatory_points_log_YYYYMM row per detail with the post-change curr.
func (s *Service) writePurgatoryLog(ctx context.Context, pid int64, details []thingDetail, sign int64, curr int64, cause int32, remark string) {
	if s.purgatoryLogs == nil || len(details) == 0 {
		return
	}
	ownerName := ""
	if p, err := s.players.GetByID(ctx, pid); err == nil && p != nil {
		ownerName = p.Nick
	}
	now := time.Now()
	logs := make([]store.PurgatoryLog, 0, len(details))
	for _, d := range details {
		logs = append(logs, store.PurgatoryLog{
			OwnerID:       pid,
			OwnerName:     ownerName,
			ThingID:       d.ThingID,
			ThingName:     "炼狱积分",
			Delta:         sign * d.Num,
			Curr:          curr,
			GameCause:     cause,
			GameCauseText: gameCauseText(cause),
			Time:          now,
			Remark:        remark,
		})
	}
	if err := s.purgatoryLogs.Insert(ctx, logs); err != nil {
		slog.Error("purgatory log insert failed", "playerID", pid, "err", err)
	}
}

// ---------- PurgatoryBattleProcessor ----------

func (s *Service) getPurgatoryContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.purgatoryCtx[pid]
}

func (s *Service) setPurgatoryContext(pid int64, bc *battleContext) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	s.purgatoryCtx[pid] = bc
	s.currBattle[pid] = bc
}

func (s *Service) removePurgatoryContext(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.purgatoryCtx, pid)
}

// onPurgatoryLogout ports BaseBattleProcessor.listen(PlayerLogoutEvent) for
// PURGATORY (cleanOnLogout=true).
func (s *Service) onPurgatoryLogout(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.purgatoryCtx, pid)
	if bc := s.currBattle[pid]; bc != nil && bc.battleType == BattleTypePurgatory {
		delete(s.currBattle, pid)
	}
}

// purgatoryRefreshMonster ports PurgatoryBattleProcessor.refreshMonster:
// lookup the (difficulty=sceneId+(round-1)*2, zoneId, refreshId=spawn point
// id) row (missing -> DesignNotFound) and spawn count monsters of each keyv
// at the point.
func (s *Service) purgatoryRefreshMonster(ctx context.Context, c *battleContext, zoneID int32, mp design.MapSpawnPoint) ([]*battleSprite, error) {
	p, err := s.getPurgatoryEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	cfg := s.tables.PurgatoryMonster.FindInDifficultyZoneIdRefreshIdIndex(c.sceneID+(p.Round-1)*2, zoneID, mp.ID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var out []*battleSprite
	for _, kv := range cfg.Monster {
		mc := s.tables.Monster.Get(kv.Key)
		if mc == nil {
			slog.Error("未找到怪物", "monsterPoint", mp.ID, "monster", kv.Key)
			continue
		}
		for i := int64(0); i < kv.Value; i++ {
			sp := s.spawnMonster(c, mc, teamDef, cfg.RefreshType, int32(mp.X), int32(mp.Y))
			out = append(out, sp)
		}
	}
	return out, nil
}

// purgatoryOnKillSprite ports PurgatoryBattleProcessor.onKillSprite: marks
// the requested sprites dead (no side filtering) with RebornTime=-1. DEF
// sprites drop either boostDrop + bossDrop random packs (plusFlag==1) or the
// monster's randomProduce packs and fixed produce; drops accumulate on the
// battle context.
func (s *Service) purgatoryOnKillSprite(ctx context.Context, c *battleContext, spriteIDs []int32) ([]*pb.PbKillSprite, error) {
	var pp *purgatoryParam
	if p, ok := c.extraParam.(*purgatoryParam); ok {
		pp = p
	}
	result := make([]*pb.PbKillSprite, 0, len(spriteIDs))
	for _, sid := range spriteIDs {
		sp := c.allSprites[sid]
		if sp == nil {
			continue
		}
		sp.Alive = false
		b := &pb.PbKillSprite{Id: sp.ID, RebornTime: -1}
		if sp.Side == teamDef {
			if pp != nil && pp.PlusFlag == 1 {
				cfg := s.tables.Purgatory.Get(c.sceneID)
				if cfg == nil {
					return nil, bizerr.New(bizerr.DesignNotFound)
				}
				dropList := make([]int32, 0, len(cfg.BoostDrop)+len(cfg.BossDrop))
				dropList = append(dropList, cfg.BoostDrop...)
				dropList = append(dropList, cfg.BossDrop...)
				for _, drop := range dropList {
					reward := s.randomRewardGroup(drop)
					if reward == nil {
						continue
					}
					b.Drops = append(b.Drops, &pb.PbItem{Item: reward.Item, Num: reward.Num})
					c.addDrop(reward.Item, reward.Num)
				}
			} else {
				mc := s.tables.Monster.Get(sp.Identity)
				if mc == nil {
					return nil, bizerr.New(bizerr.DesignNotFound)
				}
				if len(mc.RandomProduce) > 0 {
					for _, reward := range s.randomRewards(mc.RandomProduce) {
						b.Drops = append(b.Drops, &pb.PbItem{Item: reward.Item, Num: reward.Num})
						c.addDrop(reward.Item, reward.Num)
					}
				}
				if len(mc.Produce) > 0 && mc.Produce[0].Item > 0 {
					exp := mc.Produce[0]
					b.Drops = append(b.Drops, &pb.PbItem{Item: exp.Item, Num: exp.Num})
					c.addDrop(exp.Item, exp.Num)
				}
			}
		}
		result = append(result, b)
	}
	return result, nil
}

// checkPurgatoryBattleEnd ports PurgatoryBattleProcessor.checkBattleEnd.
//
// Faithful quirk: Java never sets BattleContext.startTime for Purgatory, so
// startTime is 0 and `useTime > endTime` (now - 0 > time*1000) is effectively
// always true; the end check therefore returns FAIL on the first check. The
// logic below is ported verbatim.
func (s *Service) checkPurgatoryBattleEnd(ctx context.Context, c *battleContext) (*pb.PbBattleEndData, error) {
	atkAllDead := isTeamAllDeadNoReborn(c.atkTeam)
	p, err := s.getPurgatoryEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	cfg := s.tables.PurgatoryMonster.FindInDifficultyZoneIdRefreshIdIndex(c.sceneID+(p.Round-1)*2, c.currZoneID, 1)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	useTime := time.Now().UnixMilli() - c.startTime
	endTime := c.startTime + int64(cfg.Time)*1000
	bt := s.tables.BattleType.Get(BattleTypePurgatory)
	if bt == nil || len(bt.FreeTicket) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	ticket := bt.FreeTicket[0]
	if atkAllDead || useTime > endTime {
		if _, err := s.ThingCostCause(ctx, c.playerID, []design.Item{{Item: ticket.Item, Num: 1}},
			NoticeSilent, GameCausePurgatoryChallenge, ""); err != nil {
			return nil, err
		}
		s.removePurgatoryContext(c.playerID)
		s.returnToMainlineScene(c.playerID)
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_FAIL}, nil
	}
	if !isTeamAllDeadNoReborn(c.defTeam) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_BATTLING}, nil
	}
	pcfg := s.tables.Purgatory.Get(c.sceneID)
	if pcfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	zones := s.tables.SceneZone.ByScene(pcfg.SceneID)
	if c.currZoneID < int32(len(zones)) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_DEF_ALL_DEAD_NEXT}, nil
	}
	if _, err := s.ThingCostCause(ctx, c.playerID, []design.Item{{Item: ticket.Item, Num: 1}},
		NoticeSilent, GameCausePurgatoryChallenge, ""); err != nil {
		return nil, err
	}
	if pp, ok := c.extraParam.(*purgatoryParam); ok && pp != nil && pp.PlusFlag == 1 {
		if p.FreeTimes < 2 {
			p.FreeTimes++
		} else {
			p.PlusTimes--
		}
	}
	attrs := parsePurgatoryAttrs(p.AttrsJSON)
	attr, ok := attrs[c.sceneID]
	if !ok {
		a, err := s.purgatoryAttrByStash(ctx, pcfg.AttrStash)
		if err != nil {
			return nil, err
		}
		attr = *a
		attrs[c.sceneID] = attr
		p.AttrsJSON = encodePurgatoryAttrs(attrs)
	}
	if c.sceneID > p.Level {
		p.Level = c.sceneID
	}
	p.RefineTimes = 0
	if err := s.purgatories.Update(ctx, p); err != nil {
		return nil, err
	}
	dropKeys := make([]int32, 0, len(c.drops))
	for item := range c.drops {
		dropKeys = append(dropKeys, item)
	}
	sort.Slice(dropKeys, func(i, j int) bool { return dropKeys[i] < dropKeys[j] })
	rewardItems := make([]design.Item, 0, len(dropKeys))
	for _, item := range dropKeys {
		rewardItems = append(rewardItems, design.Item{Item: item, Num: c.drops[item]})
	}
	receipt, err := s.ThingAddCause(ctx, c.playerID, rewardItems, NoticeSilent, GameCausePurgatoryPass, "")
	if err != nil {
		return nil, err
	}
	eventbus.Post(ctx, s.events, PurgatoryLevelEvent{Pid: c.playerID, Level: p.Level})
	s.removePurgatoryContext(c.playerID)
	s.returnToMainlineScene(c.playerID)
	result := &pb.PbPurgatoryBattleResult{
		Level:    c.sceneID,
		MaxLevel: p.Level,
		Attr:     &pb.PbAttr{AttrId: attr.AttrID, Value: attr.Value},
	}
	for _, d := range receipt.details {
		result.Rewards = append(result.Rewards, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
	}
	data, _ := proto.Marshal(result)
	return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_WIN, Data: data}, nil
}

// settlePurgatorySystem ports PurgatorySystemService.runInSchedule +
// DungeonSystemService.settle. Java PurgatoryTimer is disabled
// (//@Component), so this is not scheduled; kept faithful for completeness.
func (s *Service) settlePurgatorySystem(ctx context.Context, entity *store.PurgatorySystem) error {
	if !time.Now().After(entity.NextResetTime) {
		return nil
	}
	bt := s.tables.BattleType.Get(BattleTypePurgatory)
	if bt == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	nextReset, err := s.shopResetTimeByOpening(ctx, 7, time.Now())
	if err != nil {
		return err
	}
	rankers, err := s.allRankers(ctx, 5)
	if err != nil {
		return err
	}
	rankMails := make([]*store.Mail, 0, len(rankers))
	for i, ranker := range rankers {
		rank := int32(i + 1)
		rewards := s.tables.PurgatoryRank.GetRankReward(rank)
		mail, err := s.newMail(ctx, ranker.EntityID, MailTemplatePurgatoryRankFinish, nil,
			mailArgsOf(ranker.EntityID, rank), rewards, GameCausePurgatoryRankFinish)
		if err != nil {
			return err
		}
		rankMails = append(rankMails, mail)
	}
	if err := s.sendMails(ctx, rankMails, NoticeNormal); err != nil {
		return err
	}
	if err := s.clearRankTop(ctx, 5); err != nil {
		return err
	}
	backLevel := s.tables.BattleConst.Int("purgatory_break_level")
	for _, ranker := range rankers {
		score := ranker.Score - backLevel
		if score <= 0 {
			continue
		}
		if err := s.updateRank(ctx, 5, ranker.EntityID, score, 0); err != nil {
			return err
		}
	}
	entity.Round++
	entity.NextResetTime = nextReset
	return s.purgatorySystems.Update(ctx, entity)
}

// rankPurgatoryListen ports PurgatoryRankService.listen(PurgatoryLevelEvent).
func (s *Service) rankPurgatoryListen(ctx context.Context, e PurgatoryLevelEvent) {
	p, err := s.getPurgatoryEntity(ctx, e.Pid)
	if err != nil {
		slog.Error("rank purgatory load failed", "playerID", e.Pid, "err", err)
		return
	}
	if p.Level < e.Level {
		if err := s.updateRank(ctx, 5, e.Pid, int64(e.Level), 0); err != nil {
			slog.Error("rank update failed", "rankType", 5, "playerID", e.Pid, "err", err)
		}
	}
}
