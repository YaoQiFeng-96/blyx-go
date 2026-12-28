package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// EquipAttr mirrors Java module.equip.struct.EquipAttr (sub_attrs JSON entry).
type EquipAttr struct {
	ID     int32 `json:"id"`
	AttrID int32 `json:"attrId"`
	Value  int64 `json:"value"`
}

// equipCapacityLimit is the literal 200 of Java EquipStorer.doAdd; the
// tryAdd check uses BattleConst.equip_capacity_limit (also 200).
const equipCapacityLimit = 200

// equipEnumCodes mirrors Java EquipEnum.values() codes (MAIN_WEAPON..PLACEHOLDER).
const equipEnumPlaceholder int32 = 9

func parseEquipSubAttrs(raw string) []EquipAttr {
	var out []EquipAttr
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func encodeEquipSubAttrs(attrs []EquipAttr) string {
	if attrs == nil {
		attrs = []EquipAttr{}
	}
	b, err := json.Marshal(attrs)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func parseEquipWearing(raw string) map[int32]int64 {
	out := map[int32]int64{}
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func encodeEquipWearing(m map[int32]int64) string {
	if len(m) == 0 {
		return "{}"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func sortedEquipWearingValues(m map[int32]int64) []int64 {
	slots := make([]int32, 0, len(m))
	for slot := range m {
		slots = append(slots, slot)
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i] < slots[j] })
	out := make([]int64, 0, len(slots))
	for _, slot := range slots {
		if id := m[slot]; id > 0 {
			out = append(out, id)
		}
	}
	return out
}

// getEquipEntity ports EquipService.getEntity(pid, id): asserts existence.
func (s *Service) getEquipEntity(ctx context.Context, pid, id int64) (*store.Equip, error) {
	e, err := s.equips.GetByPidAndID(ctx, pid, id)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, bizerr.New(bizerr.EquipDataError, fmt.Sprint(id))
	}
	return e, nil
}

func (s *Service) listEquips(ctx context.Context, pid int64) ([]*store.Equip, error) {
	return s.equips.ListByPid(ctx, pid)
}

// getEquipWearEntity ports EquipWearService.getEntity/createWhenNull.
func (s *Service) getEquipWearEntity(ctx context.Context, pid int64) (*store.EquipWear, error) {
	w, err := s.equipWears.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if w != nil {
		w.WearingJSON = jsonOr(w.WearingJSON, "{}")
		return w, nil
	}
	w = &store.EquipWear{Pid: pid, WearingJSON: "{}"}
	if err := s.equipWears.Insert(ctx, w); err != nil {
		if store.IsDuplicateKey(err) {
			return s.equipWears.Get(ctx, pid)
		}
		return nil, err
	}
	return w, nil
}

// buildPbEquip ports EquipService.build.
func buildPbEquip(e *store.Equip) *pb.PbEquip {
	out := &pb.PbEquip{
		Id:       e.ID,
		Identity: e.Identity,
		Lock:     e.Lock,
		Wear:     e.Wear,
		Appraise: e.Appraise,
		Score:    e.Score,
	}
	for _, a := range parseEquipSubAttrs(e.SubAttrsJSON) {
		out.SubAttrs = append(out.SubAttrs, &pb.PbEquipAttr{Id: a.ID, AttrId: a.AttrID, Value: a.Value})
	}
	return out
}

// analyzeEquipSubAttr ports EquipService.analyzeEquipSubAttr: quality -> sub
// attr count from BattleConst.equip_attr_numbr ("3#2|4#3|5#4").
func (s *Service) analyzeEquipSubAttr(quality int32) int {
	for _, kv := range s.tables.BattleConst.Keyvs("equip_attr_numbr") {
		if kv.Key == quality {
			return int(kv.Value)
		}
	}
	return 0
}

// randomDropStash ports DropUtil.randomDrop(List<EquipattrStashConfig>): weighted by weight.
func randomDropStash(list []*design.EquipattrStashRow) *design.EquipattrStashRow {
	if len(list) == 0 {
		return nil
	}
	total := 0
	for _, r := range list {
		total += int(r.Weight)
	}
	if total <= 0 {
		return nil
	}
	r := rand.IntN(total) + 1
	acc := 0
	for _, row := range list {
		acc += int(row.Weight)
		if r <= acc {
			if row.ID > 0 {
				return row
			}
			break
		}
	}
	return nil
}

// randomDropEquipRate ports DropUtil.randomDrop(EquipRateCache.all()): weighted by weight.
func randomDropEquipRate(list []*design.EquipRateRow) *design.EquipRateRow {
	if len(list) == 0 {
		return nil
	}
	total := 0
	for _, r := range list {
		total += int(r.Weight)
	}
	if total <= 0 {
		return nil
	}
	r := rand.IntN(total) + 1
	acc := 0
	for _, row := range list {
		acc += int(row.Weight)
		if r <= acc {
			if row.ID > 0 {
				return row
			}
			break
		}
	}
	return nil
}

// verifyEquip ports EquipService.verify: rolls num unique-type sub attrs from
// the stash (weighted), each value scaled by a random EquipRate range, and
// adds to the equip score.
func (s *Service) verifyEquip(equip *store.Equip, attrRep int32, num int) error {
	configList := s.tables.EquipattrStash.GetInStashCollector(attrRep)
	if configList == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	rateAll := s.tables.EquipRate.All()
	if len(rateAll) == 0 {
		return bizerr.New(bizerr.DesignNotFound)
	}
	subAttrs := parseEquipSubAttrs(equip.SubAttrsJSON)
	attrSet := map[int32]bool{}
	for i := 0; i < num; i++ {
		randomList := make([]*design.EquipattrStashRow, 0, len(configList))
		for _, cfg := range configList {
			if attrSet[cfg.Type] {
				continue
			}
			randomList = append(randomList, cfg)
		}
		cfg := randomDropStash(randomList)
		if cfg == nil {
			return bizerr.New(bizerr.DesignNotFound)
		}
		attrSet[cfg.Type] = true

		rateCfg := randomDropEquipRate(rateAll)
		if rateCfg == nil {
			return bizerr.New(bizerr.DesignNotFound)
		}
		attrRate := closeClose(rateCfg.AttrDown, rateCfg.AttrUp)
		value := int64(float32(cfg.Max) * (float32(attrRate) / 10000.0))
		subAttrs = append(subAttrs, EquipAttr{ID: cfg.ID, AttrID: cfg.Type, Value: value})

		rate := float32(value) * 1.0 / float32(cfg.Max)
		equip.Score += int64(float32(cfg.Score) * rate)
	}
	equip.SubAttrsJSON = encodeEquipSubAttrs(subAttrs)
	return nil
}

// createEquip ports EquipService.create: auto appraises equipment whose config
// does not require identification (appraise == 0).
func (s *Service) createEquip(ctx context.Context, pid int64, equipID int32) (*store.Equip, error) {
	cfg := s.tables.Equip.Get(equipID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	e := &store.Equip{
		Pid:          pid,
		Identity:     cfg.EquipID,
		Name:         cfg.Name,
		Score:        cfg.Score,
		SubAttrsJSON: "[]",
	}
	if cfg.Appraise == 0 {
		num := s.analyzeEquipSubAttr(cfg.Quality)
		if num > 0 && cfg.AttrRep > 0 {
			if err := s.verifyEquip(e, cfg.AttrRep, num); err != nil {
				return nil, err
			}
		}
		e.Appraise = true
	}
	return e, nil
}

// equipAttrSystem ports EquipAttrService (FightingScope.EQUIP): worn equipment
// sub attrs + base attrs + active suit bonuses, settled with settleBaseAttr.
type equipAttrSystem struct{}

func (equipAttrSystem) scope() fightingScope { return scopeEquip }

func (equipAttrSystem) calculateAttr(context.Context, *Service, *store.Hero, *pb.PbBattleAttr) {
}

func (equipAttrSystem) calculateTroopAttr(ctx context.Context, s *Service, playerID int64, out *pb.PbBattleAttr) {
	wear, err := s.getEquipWearEntity(ctx, playerID)
	if err != nil {
		slog.Error("equip attr: load equip_wear failed", "playerID", playerID, "err", err)
		return
	}
	wearing := parseEquipWearing(wear.WearingJSON)
	slots := make([]int32, 0, len(wearing))
	for slot := range wearing {
		slots = append(slots, slot)
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i] < slots[j] })
	suitNum := map[int32]int32{}
	for _, slot := range slots {
		equipID := wearing[slot]
		if equipID <= 0 {
			continue
		}
		equip, err := s.getEquipEntity(ctx, playerID, equipID)
		if err != nil {
			slog.Error("equip attr: load equip failed", "playerID", playerID, "equipID", equipID, "err", err)
			continue
		}
		for _, attr := range parseEquipSubAttrs(equip.SubAttrsJSON) {
			battleAttrAddByID(out, attr.AttrID, attr.Value)
		}
		cfg := s.tables.Equip.Get(equip.Identity)
		if cfg == nil {
			slog.Warn("equip attr: config not found", "identity", equip.Identity)
			continue
		}
		battleAttrAddKeyvs(out, cfg.Attrs)
		if cfg.SuitID > 0 {
			suitNum[cfg.SuitID]++
		}
	}
	suitIDs := make([]int32, 0, len(suitNum))
	for id := range suitNum {
		suitIDs = append(suitIDs, id)
	}
	sort.Slice(suitIDs, func(i, j int) bool { return suitIDs[i] < suitIDs[j] })
	for _, suitID := range suitIDs {
		for _, row := range s.tables.EquipSuitAttr.GetInSuitCollector(suitID) {
			if suitNum[suitID] < row.Num {
				continue
			}
			if row.HasAttr {
				battleAttrAddByID(out, row.Attr.Key, row.Attr.Value)
			}
		}
	}
	// 对基础属性进行结算
	settleBaseAttr(out)
}

// ---------- equip log ----------

// equipLogData mirrors GsonUtil.toJson(Equip) written into instance_data.
type equipLogData struct {
	ID       int64       `json:"id"`
	Pid      int64       `json:"pid"`
	Identity int32       `json:"identity"`
	Name     string      `json:"name"`
	Wear     bool        `json:"wear"`
	Lock     bool        `json:"lock"`
	Appraise bool        `json:"appraise"`
	Score    int64       `json:"score"`
	SubAttrs []EquipAttr `json:"subAttrs"`
}

func (s *Service) writeEquipLogs(ctx context.Context, pid int64, equips []*store.Equip, curr, delta int64, cause int32, remark string) {
	if s.equipLogs == nil || len(equips) == 0 {
		return
	}
	ownerName := ""
	if p, err := s.players.GetByID(ctx, pid); err == nil && p != nil {
		ownerName = p.Nick
	}
	now := time.Now()
	logs := make([]store.EquipLog, 0, len(equips))
	for _, e := range equips {
		subAttrs := parseEquipSubAttrs(e.SubAttrsJSON)
		if subAttrs == nil {
			subAttrs = []EquipAttr{}
		}
		raw, _ := json.Marshal(equipLogData{
			ID:       e.ID,
			Pid:      e.Pid,
			Identity: e.Identity,
			Name:     e.Name,
			Wear:     e.Wear,
			Lock:     e.Lock,
			Appraise: e.Appraise,
			Score:    e.Score,
			SubAttrs: subAttrs,
		})
		logs = append(logs, store.EquipLog{
			InstanceID:    e.ID,
			InstanceData:  string(raw),
			OwnerID:       pid,
			OwnerName:     ownerName,
			ThingID:       e.Identity,
			ThingName:     e.Name,
			Delta:         delta,
			Curr:          curr,
			GameCause:     cause,
			GameCauseText: gameCauseText(cause),
			Time:          now,
			Remark:        remark,
		})
	}
	if err := s.equipLogs.Insert(ctx, logs); err != nil {
		slog.Error("equip log insert failed", "playerID", pid, "err", err)
	}
}

// deleteEquips ports EquipService.deleteAll: deletes rows and writes delete logs.
func (s *Service) deleteEquips(ctx context.Context, pid int64, equips []*store.Equip, cause int32) error {
	for _, e := range equips {
		if err := s.equips.Delete(ctx, e.ID); err != nil {
			return err
		}
	}
	s.writeEquipLogs(ctx, pid, equips, 0, -1, cause, "")
	return nil
}

// ---------- equipStorer (ItemType.EQUIP, kind 300) ----------

// equipStorer ports EquipStorer: adding equipment creates instance rows;
// equipment beyond the 200 row limit is merged and mailed with
// MailTemplate.EQUIP_LIMIT (GameCause.EQUIP_BAG_LIMIT, NORMAL push).
type equipStorer struct{}

func (equipStorer) kind() int32     { return design.ItemKindEquip }
func (equipStorer) lackCode() int32 { return bizerr.RequestFailed }
func (equipStorer) getCount(context.Context, *Service, int64, int32) (int64, error) {
	return 0, fmt.Errorf("equip cannot be counted")
}
func (equipStorer) doCost(context.Context, *Service, int64, []design.Item) ([]thingDetail, error) {
	return nil, fmt.Errorf("equip cannot be cost")
}

// tryAdd ports EquipStorer.tryAdd: current equips + added count must not
// exceed BattleConst.equip_capacity_limit.
func (equipStorer) tryAdd(ctx context.Context, s *Service, pid int64, items []design.Item) (bool, error) {
	existing, err := s.listEquips(ctx, pid)
	if err != nil {
		return false, err
	}
	var sum int64
	for _, it := range items {
		sum += it.Num
	}
	limit := s.tables.BattleConst.Int("equip_capacity_limit")
	return int64(len(existing))+sum <= limit, nil
}

func (equipStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error) {
	existing, err := s.listEquips(ctx, pid)
	if err != nil {
		return nil, err
	}
	var inserted []*store.Equip
	var overflow []design.Item
	addNum := 0
	for _, it := range items {
		for i := int64(0); i < it.Num; i++ {
			if len(existing)+addNum >= equipCapacityLimit {
				overflow = append(overflow, design.Item{Item: it.Item, Num: 1})
				continue
			}
			e, err := s.createEquip(ctx, pid, it.Item)
			if err != nil {
				return nil, err
			}
			if err := s.equips.Insert(ctx, e); err != nil {
				return nil, err
			}
			addNum++
			inserted = append(inserted, e)
		}
	}
	if len(overflow) > 0 {
		// 超上限的装备发邮件
		mailRewards := mergeItems(overflow)
		if mail, err := s.newMail(ctx, pid, MailTemplateEquipLimit, nil, nil, mailRewards, GameCauseEquipBagLimit); err != nil {
			slog.Error("equip capacity overflow: build mail failed", "playerID", pid, "overflow", len(overflow), "err", err)
		} else if err := s.sendMail(ctx, mail, NoticeNormal); err != nil {
			slog.Error("equip capacity overflow: send mail failed", "playerID", pid, "overflow", len(overflow), "err", err)
		}
	}
	details := make([]thingDetail, 0, len(inserted))
	for _, e := range inserted {
		extra, _ := proto.Marshal(buildPbEquip(e))
		details = append(details, thingDetail{ThingID: e.Identity, Num: 1, Extra: extra})
	}
	s.writeEquipLogs(ctx, pid, inserted, 1, 1, cause, remark)
	return details, nil
}

// ---------- handlers ----------

// PushEquipWear ports EquipHandler.pushInfo (EquipWearInfoResponse 1200002).
func (s *Service) PushEquipWear(ctx context.Context, playerID int64) (proto.Message, error) {
	wear, err := s.getEquipWearEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	wearing := parseEquipWearing(wear.WearingJSON)
	f, err := s.getFormationEntity(ctx, playerID, BattleTypeMainline)
	if err != nil {
		return nil, err
	}
	return &pb.EquipWearInfoResponse{
		EquipId:       sortedEquipWearingValues(wearing),
		Fighting:      f.Fighting,
		EquipFighting: f.EquipFighting,
	}, nil
}

// EquipChange ports EquipHandler.change (1200003): wears an appraised equip of
// sufficient player level, swapping out any equip in the same slot.
func (s *Service) EquipChange(ctx context.Context, pid int64, equipID int64) (*pb.EquipChangeResponse, error) {
	equip, err := s.getEquipEntity(ctx, pid, equipID)
	if err != nil {
		return nil, err
	}
	if !equip.Appraise {
		return nil, bizerr.New(bizerr.EquipUnidentified)
	}
	cfg := s.tables.Equip.Get(equip.Identity)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	if player.Level < cfg.Level {
		return nil, bizerr.New(bizerr.EquipPlayerLevelLack)
	}
	wear, err := s.getEquipWearEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	wearing := parseEquipWearing(wear.WearingJSON)
	slot := cfg.Type
	if wearingEquipID := wearing[slot]; wearingEquipID > 0 {
		if wearingEquipID == equipID {
			return nil, bizerr.New(bizerr.EquipWearing)
		}
		old, err := s.getEquipEntity(ctx, pid, wearingEquipID)
		if err != nil {
			return nil, err
		}
		old.Wear = false
		if err := s.equips.Update(ctx, old); err != nil {
			return nil, err
		}
	}
	wearing[slot] = equipID
	equip.Wear = true
	if err := s.equips.Update(ctx, equip); err != nil {
		return nil, err
	}
	wear.WearingJSON = encodeEquipWearing(wearing)
	if err := s.equipWears.Update(ctx, wear); err != nil {
		return nil, err
	}
	if err := s.calculateAllHeroAttr(ctx, pid, GameCauseEquipChange); err != nil {
		return nil, err
	}
	// EquipWearChangEvent: WEAR_EQUIP
	eventbus.Post(ctx, s.events, EquipWearChangEvent{Pid: pid})
	s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOfDefault(TaskWearEquip)})
	f, err := s.getFormationEntity(ctx, pid, BattleTypeMainline)
	if err != nil {
		return nil, err
	}
	return &pb.EquipChangeResponse{
		EquipId:       equipID,
		Fighting:      f.Fighting,
		EquipFighting: f.EquipFighting,
	}, nil
}

// EquipVerify ports EquipHandler.verify (1200004): appraises sub attrs.
func (s *Service) EquipVerify(ctx context.Context, pid int64, equipID int64) (*pb.EquipVerifyResponse, error) {
	equip, err := s.getEquipEntity(ctx, pid, equipID)
	if err != nil {
		return nil, err
	}
	if equip.Appraise {
		return nil, bizerr.New(bizerr.EquipIdentified)
	}
	cfg := s.tables.Equip.Get(equip.Identity)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	num := s.analyzeEquipSubAttr(cfg.Quality)
	if num <= 0 {
		return nil, bizerr.New(bizerr.EquipNoRequiredIdentified)
	}
	if err := s.verifyEquip(equip, cfg.AttrRep, num); err != nil {
		return nil, err
	}
	equip.Appraise = true
	if err := s.equips.Update(ctx, equip); err != nil {
		return nil, err
	}
	return &pb.EquipVerifyResponse{PbEquip: buildPbEquip(equip)}, nil
}

// EquipLock ports EquipHandler.lock (1200005): toggles the lock flag.
func (s *Service) EquipLock(ctx context.Context, pid int64, equipID int64) (*pb.EquipLockResponse, error) {
	equip, err := s.getEquipEntity(ctx, pid, equipID)
	if err != nil {
		return nil, err
	}
	equip.Lock = !equip.Lock
	if err := s.equips.Update(ctx, equip); err != nil {
		return nil, err
	}
	return &pb.EquipLockResponse{EquipId: equip.ID, Lock: equip.Lock}, nil
}

// equipSalvage ports EquipHandler.equipSalvage: salvages the eligible equips
// (not worn, not locked, appraised) and returns their ids.
func (s *Service) equipSalvage(ctx context.Context, pid int64, equipIDs []int64) ([]int64, error) {
	var rewardList []design.Item
	var equips []*store.Equip
	returnList := make([]int64, 0)
	for _, id := range equipIDs {
		equip, err := s.getEquipEntity(ctx, pid, id)
		if err != nil {
			return nil, err
		}
		if equip.Wear || equip.Lock || !equip.Appraise {
			continue
		}
		cfg := s.tables.Equip.Get(equip.Identity)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		rewardList = append(rewardList, cfg.SmeltReward...)
		equips = append(equips, equip)
		returnList = append(returnList, id)
	}
	if len(equips) == 0 {
		return returnList, nil
	}
	// Java: privilegeNormalService.getEntity(playerId).isEquipSalvageDouble()
	// -> ThingUtil.multiplyReward(list, float) (Math.ceil per item).
	salvageDouble, err := s.privilegeNormalIsEquipSalvageDouble(ctx, pid)
	if err != nil {
		return nil, err
	}
	if salvageDouble {
		multiple := float32(s.tables.BattleConst.Float("privilege_normal_equip_salvage"))
		for i := range rewardList {
			rewardList[i].Num = int64(math.Ceil(float64(float32(rewardList[i].Num) * multiple)))
		}
	}
	if err := s.deleteEquips(ctx, pid, equips, GameCauseEquipSalvage); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeTips, GameCauseEquipSalvage, ""); err != nil {
		return nil, err
	}
	// SalvageEquipEvent: SALVAGE_EQUIP
	s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskSalvageEquip, nil, int64(len(returnList)))})
	return returnList, nil
}

// EquipSalvage ports EquipHandler.salvage (1200007).
func (s *Service) EquipSalvage(ctx context.Context, pid int64, equipID int64) (*pb.EquipSalvageResponse, error) {
	list, err := s.equipSalvage(ctx, pid, []int64{equipID})
	if err != nil {
		return nil, err
	}
	resp := &pb.EquipSalvageResponse{}
	if len(list) > 0 {
		resp.EquipId = equipID
	}
	return resp, nil
}

// EquipBatchSalvage ports EquipHandler.batchSalvage (1200008).
func (s *Service) EquipBatchSalvage(ctx context.Context, pid int64, equipIDs []int64) (*pb.EquipBatchSalvageResponse, error) {
	list, err := s.equipSalvage(ctx, pid, equipIDs)
	if err != nil {
		return nil, err
	}
	return &pb.EquipBatchSalvageResponse{Equips: list}, nil
}

// EquipOneClick ports EquipHandler.oneClick (1200006): for each equip slot
// (1..9) wears the highest-score non-worn equip when it beats the worn one.
func (s *Service) EquipOneClick(ctx context.Context, pid int64) (*pb.EquipOneClickResponse, error) {
	equips, err := s.listEquips(ctx, pid)
	if err != nil {
		return nil, err
	}
	wear, err := s.getEquipWearEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	wearing := parseEquipWearing(wear.WearingJSON)
	hasChange := false
	for code := int32(1); code <= equipEnumPlaceholder; code++ {
		var best *store.Equip
		for _, e := range equips {
			if e.Wear {
				continue
			}
			cfg := s.tables.Equip.Get(e.Identity)
			if cfg == nil || cfg.Type != code {
				continue
			}
			if best == nil || e.Score > best.Score {
				best = e
			}
		}
		if best == nil {
			continue
		}
		if wearingEquipID := wearing[code]; wearingEquipID > 0 {
			worn, err := s.getEquipEntity(ctx, pid, wearingEquipID)
			if err != nil {
				return nil, err
			}
			if worn.Score >= best.Score {
				continue
			}
			worn.Wear = false
			if err := s.equips.Update(ctx, worn); err != nil {
				return nil, err
			}
		}
		best.Wear = true
		wearing[code] = best.ID
		if err := s.equips.Update(ctx, best); err != nil {
			return nil, err
		}
		hasChange = true
	}
	if !hasChange {
		return &pb.EquipOneClickResponse{}, nil
	}
	wear.WearingJSON = encodeEquipWearing(wearing)
	if err := s.equipWears.Update(ctx, wear); err != nil {
		return nil, err
	}
	if err := s.calculateAllHeroAttr(ctx, pid, GameCauseEquipChange); err != nil {
		return nil, err
	}
	// EquipWearChangEvent: WEAR_EQUIP
	eventbus.Post(ctx, s.events, EquipWearChangEvent{Pid: pid})
	s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOfDefault(TaskWearEquip)})
	f, err := s.getFormationEntity(ctx, pid, BattleTypeMainline)
	if err != nil {
		return nil, err
	}
	return &pb.EquipOneClickResponse{
		EquipId:       sortedEquipWearingValues(wearing),
		Fighting:      f.Fighting,
		EquipFighting: f.EquipFighting,
	}, nil
}
