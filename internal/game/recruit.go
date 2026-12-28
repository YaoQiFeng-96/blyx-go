package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// Recruit module constants.
const (
	// recruitNum ports Common.RECRUIT_NUM.
	recruitNum int32 = 3
	// weightBase ports Common.WEIGHTBASE.
	weightBase int32 = 10000
	// recruitItemGold / recruitItemDiamond / recruitItemPoint are the
	// ItemType thing ids of GOLD / DIAMOND / RECRUIT_POINT.
	recruitItemGold    int32 = 1
	recruitItemDiamond int32 = 2
	recruitItemPoint   int32 = 8
	// openFunctionPub ports FunctionEnum.PUB (10012 神像).
	openFunctionPub int32 = 10012
	// buildingTypeGodEffigy ports BuildingType.GOD_EFFIGY (100 神像（酒馆）).
	buildingTypeGodEffigy int32 = 100
)

// RefreshType codes (Java module.recruit.constant.RefreshType).
const (
	RefreshTypeGiveUp        int32 = 1 // 放弃当前召唤
	RefreshTypeUseTicket     int32 = 2 // 使用刷新券
	RefreshTypeUseDiamond    int32 = 3 // 使用钻石
	RefreshTypeAdvertisement int32 = 4 // 广告免费刷新
	RefreshTypeCompleted     int32 = 5 // 抽完三个英雄
	RefreshTypeSystemRefresh int32 = 6 // 到达系统时间刷新
)

// isRefreshCountHand ports RefreshType.isCountHand (types 1..4).
func isRefreshCountHand(code int32) bool {
	return code >= RefreshTypeGiveUp && code <= RefreshTypeAdvertisement
}

// parseRefreshType ports RefreshType.valueOf: invalid codes yield
// ERROR_PARAM(code).
func parseRefreshType(code int32) (int32, bool) {
	switch code {
	case RefreshTypeGiveUp, RefreshTypeUseTicket, RefreshTypeUseDiamond,
		RefreshTypeAdvertisement, RefreshTypeCompleted, RefreshTypeSystemRefresh:
		return code, true
	}
	return 0, false
}

// recruitSlot mirrors module.recruit.struct.RecruitData (Gson field order:
// identity, fragment, weight, score, multiple, crit, take). It implements
// DropUtil.IDrop: dropId=identity, dropRate=weight.
type recruitSlot struct {
	Identity int32 `json:"identity"`
	Fragment int32 `json:"fragment"`
	Weight   int32 `json:"weight"`
	Score    int64 `json:"score"`
	Multiple int32 `json:"multiple"`
	Crit     bool  `json:"crit"`
	Take     bool  `json:"take"`
}

func parseRecruitSlots(raw string) []*recruitSlot {
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return nil
	}
	var out []*recruitSlot
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	res := make([]*recruitSlot, 0, len(out))
	for _, slot := range out {
		if slot != nil {
			res = append(res, slot)
		}
	}
	return res
}

func encodeRecruitSlots(slots []*recruitSlot) string {
	if len(slots) == 0 {
		return "[]"
	}
	b, err := json.Marshal(slots)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// parseRecruitDrawNums parses draw_nums (Gson Map<Integer,Integer> JSON).
func parseRecruitDrawNums(raw string) map[int32]int32 {
	out := map[int32]int32{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return map[int32]int32{}
	}
	if out == nil {
		out = map[int32]int32{}
	}
	return out
}

// encodeRecruitDrawNums encodes draw_nums with keys in ascending numeric order.
func encodeRecruitDrawNums(nums map[int32]int32) string {
	if len(nums) == 0 {
		return "{}"
	}
	keys := make([]int32, 0, len(nums))
	for k := range nums {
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
		b.WriteString(strconv.Itoa(int(nums[k])))
	}
	b.WriteByte('}')
	return b.String()
}

// getNextStage ports RecruitService.getNextStage: the next quality with
// upStageNum > 0 (or the first such quality when none follows).
func (s *Service) getNextStage(currStage int32) int32 {
	if next, ok := s.tables.HeroPrizedraw.GetInQualityIndex(currStage + 1); ok && next.UpStageNum > 0 {
		return next.Quality
	}
	for _, cfg := range s.tables.HeroPrizedraw.All() {
		if cfg.UpStageNum <= 0 {
			continue
		}
		return cfg.Quality
	}
	return 0
}

// buildRecruitSlot ports RecruitService.build(heroIdentity, useSpecialWeight,
// drawWeight).
func (s *Service) buildRecruitSlot(heroIdentity int32, useSpecialWeight bool, drawWeight int32) (*recruitSlot, error) {
	heroType := s.tables.HeroType.Get(heroIdentity)
	if heroType == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	prizedraw, ok := s.tables.HeroPrizedraw.GetInQualityIndex(heroType.Quality)
	if !ok {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	fragment := int32(0)
	switch len(prizedraw.Fragment) {
	case 0:
		// Java would IndexOutOfBounds; keep 0.
	case 1:
		fragment = prizedraw.Fragment[0]
	default:
		fragment = closeClose(prizedraw.Fragment[0], prizedraw.Fragment[1])
	}
	points := prizedraw.Points
	flag := closeClose(1, weightBase) <= int32(s.tables.BattleConst.Int("recruit_points_chance"))
	score := points
	if flag {
		score = points + points*3
	}
	weight := prizedraw.Weight
	if useSpecialWeight {
		weight = drawWeight
	}
	return &recruitSlot{
		Identity: heroIdentity,
		Fragment: fragment,
		Weight:   weight,
		Score:    score,
		Multiple: 1,
		Crit:     flag,
		Take:     false,
	}, nil
}

// firstSystemRefresh ports RecruitService.firstSystemRefresh: the initial
// hero pool from HeroRecruitSpecial id 0 (special weights).
func (s *Service) firstSystemRefresh() ([]*recruitSlot, error) {
	cfg, ok := s.tables.HeroRecruitSpecial.GetInIDIndex(0)
	if !ok {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	result := make([]*recruitSlot, 0, len(cfg.HeroPool))
	for _, kv := range cfg.HeroPool {
		slot, err := s.buildRecruitSlot(kv.Key, true, int32(kv.Value))
		if err != nil {
			return nil, err
		}
		result = append(result, slot)
	}
	return result, nil
}

// getRecruitEntity ports RecruitService.getEntity (PlayerOneToOneResetableService):
// create the row when missing (createWhenNull: recruit_data =
// firstSystemRefresh, stage = getNextStage(0), daily_time = now, draw_nums={}),
// then run doDailyReset when now > daily_time (advance daily_time to the next
// 05:00, discount_num=0, today_recruit=0). As with the other resetable tables a
// freshly created row is immediately advanced/reset.
func (s *Service) getRecruitEntity(ctx context.Context, pid int64) (*store.Recruit, error) {
	newRow := func() (*store.Recruit, error) {
		slots, err := s.firstSystemRefresh()
		if err != nil {
			return nil, err
		}
		return &store.Recruit{
			Pid:             pid,
			RecruitDataJSON: encodeRecruitSlots(slots),
			Stage:           s.getNextStage(0),
			DailyTime:       time.Now(),
			DrawNumsJSON:    "{}",
		}, nil
	}
	row, err := s.recruits.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if row == nil {
		row, err = newRow()
		if err != nil {
			return nil, err
		}
		if err := s.recruits.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.recruits.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				row, err = newRow()
				if err != nil {
					return nil, err
				}
			}
		}
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		row.DiscountNum = 0
		row.TodayRecruit = 0
		if err := s.recruits.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// getDrawRateConfig ports RecruitService.getDrawRateConfig: it filters into a
// local list honouring drawNumMin/drawNumMax, but returns the unfiltered
// cfgList of drawType 1 (faithful Java quirk).
func (s *Service) getDrawRateConfig(todayRecruit int32) []*design.DrawRateRow {
	cfgList, _ := s.tables.DrawRate.GetInDrawTypeCollector(1)
	_ = todayRecruit
	return cfgList
}

// randomDropDrawRate ports DropUtil.randomDrop(List<DrawRateConfig>) (IDrop:
// dropId=drawId, dropRate=weight).
func randomDropDrawRate(rows []*design.DrawRateRow) *design.DrawRateRow {
	if len(rows) == 0 {
		return nil
	}
	var total int32
	for _, r := range rows {
		total += r.Weight
	}
	pick := closeClose(1, total)
	var acc int32
	for _, r := range rows {
		acc += r.Weight
		if pick <= acc {
			if r.DrawID > 0 {
				return r
			}
			break
		}
	}
	return nil
}

// randomDropRecruitSlot ports DropUtil.randomDrop(List<RecruitData>).
func randomDropRecruitSlot(slots []*recruitSlot) *recruitSlot {
	if len(slots) == 0 {
		return nil
	}
	var total int32
	for _, sl := range slots {
		total += sl.Weight
	}
	pick := closeClose(1, total)
	var acc int32
	for _, sl := range slots {
		acc += sl.Weight
		if pick <= acc {
			if sl.Identity > 0 {
				return sl
			}
			break
		}
	}
	return nil
}

func resetSameGroupDrawNum(drawNums map[int32]int32, cfg *design.DrawRateRow, cfgList []*design.DrawRateRow) {
	if cfg.DrawMayme <= 0 && cfg.DrawMust <= 0 {
		return
	}
	for _, same := range cfgList {
		if same.Group == cfg.Group {
			drawNums[same.DrawID] = 0
		}
	}
}

// currentOpenedDay returns ServerInfoService.getOpenedDay().
func (s *Service) currentOpenedDay(ctx context.Context) (int32, error) {
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return 0, err
	}
	return s.openedDay(si, time.Now()), nil
}

// getNewRefreshHeroList ports RecruitService.getNewRefreshHeroList. It mutates
// rec (hand_refresh, stage, stage_num, stage_up_weight) and drawNums
// (resetSameGroupDrawNum).
func (s *Service) getNewRefreshHeroList(ctx context.Context, pid int64, rec *store.Recruit, drawNums map[int32]int32, refreshType int32) ([]*recruitSlot, error) {
	if isRefreshCountHand(refreshType) {
		rec.HandRefresh++
		if special, ok := s.tables.HeroRecruitSpecial.GetInIDIndex(rec.HandRefresh); ok {
			datas := make([]*recruitSlot, 0, len(special.HeroPool))
			for _, kv := range special.HeroPool {
				slot, err := s.buildRecruitSlot(kv.Key, true, int32(kv.Value))
				if err != nil {
					return nil, err
				}
				datas = append(datas, slot)
			}
			return datas, nil
		}
	}

	cfgList := s.getDrawRateConfig(rec.TodayRecruit)
	var resultList []*design.DrawRateRow
	outGroups := map[int32]bool{}
	openDay, err := s.currentOpenedDay(ctx)
	if err != nil {
		return nil, err
	}

	// 手动刷新各阶段的特殊触发
	if isRefreshCountHand(refreshType) && rec.StageUpWeight {
		var specialRandomList []*design.DrawRateRow
		for _, cfg := range cfgList {
			if cfg.OpenDay > openDay {
				continue
			}
			if cfg.Precondition == 1 {
				hero, err := s.getHeroEntity(ctx, pid, cfg.DrawID)
				if err != nil {
					return nil, err
				}
				if hero == nil {
					continue
				}
			}
			heroType := s.tables.HeroType.Get(cfg.DrawID)
			if heroType == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			if heroType.Quality == rec.Stage {
				specialRandomList = append(specialRandomList, cfg)
			}
		}
		if len(specialRandomList) > 0 {
			cfg := randomDropDrawRate(specialRandomList)
			if cfg != nil {
				resultList = append(resultList, cfg)
				outGroups[cfg.Group] = true
				resetSameGroupDrawNum(drawNums, cfg, cfgList)
			}
		}
		rec.StageUpWeight = false
		rec.Stage = s.getNextStage(rec.Stage)
		rec.StageNum = 0
	}

	var randomList, mustList []*design.DrawRateRow
	for len(resultList) < int(recruitNum) {
		randomList = nil
		mustList = nil
		for _, cfg := range cfgList {
			if cfg.OpenDay > openDay {
				continue
			}
			if outGroups[cfg.Group] {
				continue
			}
			if cfg.Precondition == 1 {
				hero, err := s.getHeroEntity(ctx, pid, cfg.DrawID)
				if err != nil {
					return nil, err
				}
				if hero == nil {
					continue
				}
			}
			if cfg.DrawMayme <= 0 {
				randomList = append(randomList, cfg)
			} else {
				drawNum := drawNums[cfg.DrawID]
				if drawNum >= cfg.DrawMayme {
					if cfg.DrawMust > 0 && drawNum >= cfg.DrawMust {
						mustList = append(mustList, cfg)
					} else {
						randomList = append(randomList, cfg)
					}
				}
			}
		}
		var drawedCfg *design.DrawRateRow
		if len(mustList) > 0 {
			drawedCfg = randomDropDrawRate(mustList)
		} else {
			drawedCfg = randomDropDrawRate(randomList)
		}
		if drawedCfg == nil {
			// Java would NPE here; stop instead of looping forever.
			break
		}
		resultList = append(resultList, drawedCfg)
		outGroups[drawedCfg.Group] = true
		resetSameGroupDrawNum(drawNums, drawedCfg, cfgList)
	}

	datas := make([]*recruitSlot, 0, len(resultList))
	for _, data := range resultList {
		slot, err := s.buildRecruitSlot(data.DrawID, false, 0)
		if err != nil {
			return nil, err
		}
		datas = append(datas, slot)
	}
	return datas, nil
}

// checkRecruitActive ports RecruitHandler.checkActive:
// Home.isBuildingOpen(BuildingType.GOD_EFFIGY) else RECRUIT_NOT_ACTIVATE.
func (s *Service) checkRecruitActive(ctx context.Context, pid int64) error {
	home, err := s.getHomeEntity(ctx, pid)
	if err != nil {
		return err
	}
	buildings := parseHomeBuildings(home.BuildingOpeningJSON)
	b := buildings[buildingTypeGodEffigy]
	if b == nil || !b.Active {
		return bizerr.New(bizerr.RecruitNotActivate)
	}
	return nil
}

// isFunctionEnabled ports OpenFunctionService.isFunctionEnabled.
func (s *Service) isFunctionEnabled(ctx context.Context, pid int64, functionID int32) (bool, error) {
	d, err := s.loadOpenFunction(ctx, pid)
	if err != nil {
		return false, err
	}
	return d.ids[functionID], nil
}

// buildPbRecruitSlot ports RecruitHandler.build(RecruitData).
func buildPbRecruitSlot(slot *recruitSlot) *pb.PbRecruitSlot {
	if slot == nil {
		return nil
	}
	take := int32(1)
	if slot.Take {
		take = 2
	}
	return &pb.PbRecruitSlot{
		Identity:      slot.Identity,
		Fragment:      slot.Fragment,
		Score:         slot.Score * int64(slot.Multiple),
		Take:          take,
		MultipleScore: slot.Crit,
	}
}

// RecruitInfo ports RecruitHandler.info (1600001).
func (s *Service) RecruitInfo(ctx context.Context, pid int64) (*pb.RecruitInfoResponse, error) {
	rec, err := s.getRecruitEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if rec.LastRefreshTime == 0 {
		enabled, err := s.isFunctionEnabled(ctx, pid, openFunctionPub)
		if err != nil {
			return nil, err
		}
		if enabled {
			rec.LastRefreshTime = time.Now().UnixMilli()
			if err := s.recruits.Update(ctx, rec); err != nil {
				return nil, err
			}
		}
	}
	resp := &pb.RecruitInfoResponse{
		Stage:        rec.Stage,
		StageNum:     rec.StageNum,
		RefreshTime:  rec.LastRefreshTime,
		DiscountNum:  rec.DiscountNum,
		AdFreeNum:    rec.AdFreeNum,
		Multiple:     rec.Multiple,
		TotalNum:     rec.RecruitNum,
		RecruitPoint: rec.Points,
	}
	for _, slot := range parseRecruitSlots(rec.RecruitDataJSON) {
		resp.Slots = append(resp.Slots, buildPbRecruitSlot(slot))
	}
	return resp, nil
}

// RecruitRefresh ports RecruitHandler.refresh (1600003).
func (s *Service) RecruitRefresh(ctx context.Context, pid int64, costType int32) (*pb.RecruitRefreshResponse, error) {
	refreshType, ok := parseRefreshType(costType)
	if !ok {
		return nil, bizerr.New(bizerr.ErrorParam, strconv.Itoa(int(costType)))
	}
	rec, err := s.getRecruitEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if err := s.checkRecruitActive(ctx, pid); err != nil {
		return nil, err
	}
	slots := parseRecruitSlots(rec.RecruitDataJSON)
	poolSize := 0
	for _, sl := range slots {
		if !sl.Take {
			poolSize++
		}
	}
	switch refreshType {
	case RefreshTypeGiveUp:
		if int32(poolSize) == recruitNum {
			return nil, bizerr.New(bizerr.RecruitRefreshWrong)
		}
	case RefreshTypeUseTicket:
		if int32(poolSize) != recruitNum {
			return nil, bizerr.New(bizerr.RecruitNoNeed)
		}
		if _, err := s.ThingCostCause(ctx, pid, s.tables.BattleConst.Items("recruit_ticket"), NoticeSilent, GameCauseRecruitRefresh, ""); err != nil {
			return nil, err
		}
	case RefreshTypeUseDiamond:
		if int32(poolSize) != recruitNum {
			return nil, bizerr.New(bizerr.RecruitNoNeed)
		}
		if _, err := s.ThingCostCause(ctx, pid, s.tables.BattleConst.Items("recruit_diamond"), NoticeSilent, GameCauseRecruitRefresh, ""); err != nil {
			return nil, err
		}
	case RefreshTypeAdvertisement:
		if int32(poolSize) != recruitNum {
			return nil, bizerr.New(bizerr.RecruitNoNeed)
		}
		if int64(rec.AdFreeNum) >= s.tables.BattleConst.Int("recruit_ad_refresh_times") {
			return nil, bizerr.New(bizerr.RecruitSeeAdEmpty)
		}
		rec.AdFreeNum++
	case RefreshTypeCompleted:
		if poolSize != 0 {
			return nil, bizerr.New(bizerr.RecruitRefreshWrong)
		}
	case RefreshTypeSystemRefresh:
		if time.Now().UnixMilli()-rec.LastRefreshTime < s.tables.BattleConst.Int("recruit_reset_time") {
			return nil, bizerr.New(bizerr.RecruitRefreshTypeWrong)
		}
	default:
		return nil, bizerr.New(bizerr.RecruitRefreshWrong)
	}
	drawNums := parseRecruitDrawNums(rec.DrawNumsJSON)
	refreshHeroList, err := s.getNewRefreshHeroList(ctx, pid, rec, drawNums, refreshType)
	if err != nil {
		return nil, err
	}
	rec.RecruitDataJSON = encodeRecruitSlots(refreshHeroList)
	rec.DrawNumsJSON = encodeRecruitDrawNums(drawNums)
	rec.LastRefreshTime = time.Now().UnixMilli()
	rec.Multiple = 1
	if err := s.recruits.Update(ctx, rec); err != nil {
		return nil, err
	}
	eventbus.Post(ctx, s.events, RecruitRefreshEvent{PlayerID: pid, RefreshType: refreshType})
	resp := &pb.RecruitRefreshResponse{
		RefreshTime: rec.LastRefreshTime,
		Multiple:    rec.Multiple,
		AdFreeNum:   rec.AdFreeNum,
		Stage:       rec.Stage,
		StageNum:    rec.StageNum,
	}
	for _, slot := range refreshHeroList {
		resp.Slots = append(resp.Slots, buildPbRecruitSlot(slot))
	}
	return resp, nil
}

// RecruitHero ports RecruitHandler.recruit (1600002).
func (s *Service) RecruitHero(ctx context.Context, pid int64, multiple int32) (*pb.RecruitHeroResponse, error) {
	rec, err := s.getRecruitEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if multiple > 1 && int64(rec.RecruitNum) < s.tables.BattleConst.Int("recruit_multiplicity") {
		return nil, bizerr.New(bizerr.RecruitOpenMultiple)
	}
	if err := s.checkRecruitActive(ctx, pid); err != nil {
		return nil, err
	}
	slots := parseRecruitSlots(rec.RecruitDataJSON)
	var pool []*recruitSlot
	for _, sl := range slots {
		if !sl.Take {
			pool = append(pool, sl)
		}
	}
	if len(pool) == 0 {
		return nil, bizerr.New(bizerr.RecruitPoolIsEmpty)
	}
	costDiamond := false
	if int32(len(pool)) < recruitNum {
		diamondCostNum := int32(s.tables.BattleConst.Int("recruit_second")) * rec.Multiple
		if len(pool) == 1 {
			diamondCostNum = int32(s.tables.BattleConst.Int("recruit_third")) * rec.Multiple
		}
		if rec.DiscountNum == 0 {
			diamondCostNum = int32(float32(diamondCostNum) * (float32(s.tables.BattleConst.Int("recruit_discount")) / 10000.0))
		}
		discount, err := s.privilegeNormalIsRecruitDiscount(ctx, pid)
		if err != nil {
			return nil, err
		}
		if discount {
			diamondCostNum = int32(float32(diamondCostNum) * (float32(s.tables.BattleConst.Int("privilege_normal_recruit_discount")) / 10000.0))
		}
		if _, err := s.ThingCostCause(ctx, pid, []design.Item{{Item: recruitItemDiamond, Num: int64(diamondCostNum)}}, NoticeSilent, GameCauseRecruit, ""); err != nil {
			return nil, err
		}
		if rec.DiscountNum == 0 {
			rec.DiscountNum = 1
		}
		costDiamond = true
	} else {
		if multiple < 1 {
			return nil, bizerr.New(bizerr.RecruitInitialMultipleWrong)
		}
		recruitGold := int32(s.tables.BattleConst.Int("recruit_gold")) * multiple
		if _, err := s.ThingCostCause(ctx, pid, []design.Item{{Item: recruitItemGold, Num: int64(recruitGold)}}, NoticeSilent, GameCauseRecruit, ""); err != nil {
			return nil, err
		}
		rec.Multiple = multiple
	}
	rec.RecruitNum++
	if !rec.StageUpWeight {
		prizedraw, ok := s.tables.HeroPrizedraw.GetInQualityIndex(rec.Stage)
		if !ok {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		rec.StageNum++
		if rec.StageNum >= prizedraw.UpStageNum {
			rec.StageUpWeight = true
		}
	}
	if len(pool) < int(recruitNum) {
		for _, sl := range pool {
			if sl.Weight > 0 {
				continue
			}
			heroType := s.tables.HeroType.Get(sl.Identity)
			if heroType == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			prizedraw, ok := s.tables.HeroPrizedraw.GetInQualityIndex(heroType.Quality)
			if !ok {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			sl.Weight = prizedraw.Weight
		}
	}
	picked := randomDropRecruitSlot(pool)
	if picked == nil {
		return nil, bizerr.New(bizerr.RecruitFail)
	}
	picked.Take = true
	rewards := []design.Item{
		{Item: picked.Identity, Num: int64(picked.Fragment) * int64(rec.Multiple)},
		{Item: recruitItemPoint, Num: picked.Score * int64(rec.Multiple)},
	}
	if _, err := s.ThingAddCause(ctx, pid, rewards, NoticeSilent, GameCauseRecruit, ""); err != nil {
		return nil, err
	}
	// The recruit point storer updated the row's points through its own load
	// (Java shared the cached entity); pick the persisted points up here.
	if fresh, ferr := s.getRecruitEntity(ctx, pid); ferr == nil && fresh != nil {
		rec.Points = fresh.Points
	}
	var count int64
	for _, sl := range slots {
		if sl.Take {
			count++
		}
	}
	magnification := int32(1)
	if count == 1 {
		magnification = int32(s.tables.BattleConst.Int("recruit_three_times"))
	} else if count == 2 {
		magnification = int32(s.tables.BattleConst.Int("recruit_five_times"))
	}
	for _, sl := range slots {
		if !sl.Take {
			sl.Multiple = magnification
		}
	}
	// 记录奖池机制的次数
	cfgList := s.tables.DrawRate.FindInDrawTypeCollector(1)
	openDay, err := s.currentOpenedDay(ctx)
	if err != nil {
		return nil, err
	}
	drawNums := parseRecruitDrawNums(rec.DrawNumsJSON)
	for _, cfg := range cfgList {
		if cfg.OpenDay > openDay {
			continue
		}
		if cfg.DrawMayme <= 0 {
			continue
		}
		drawNum := drawNums[cfg.DrawID]
		drawNums[cfg.DrawID] = drawNum + 1
	}
	rec.RecruitDataJSON = encodeRecruitSlots(slots)
	rec.DrawNumsJSON = encodeRecruitDrawNums(drawNums)
	if err := s.recruits.Update(ctx, rec); err != nil {
		return nil, err
	}
	eventbus.Post(ctx, s.events, RecruitNumEvent{PlayerID: pid, Multiple: multiple, CostDiamond: costDiamond})
	resp := &pb.RecruitHeroResponse{
		Multiple:     rec.Multiple,
		DiscountNum:  rec.DiscountNum,
		Stage:        rec.Stage,
		StageNum:     rec.StageNum,
		TotalNum:     rec.RecruitNum,
		RecruitPoint: rec.Points,
	}
	for _, sl := range slots {
		resp.Slot = append(resp.Slot, buildPbRecruitSlot(sl))
	}
	return resp, nil
}

// ---------- RecruitPointStorer (ItemType.RECRUIT_POINT, thing id 8) ----------

// recruitPointStorer ports RecruitPointStorer: adds/costs recruit.points and
// writes x1_4_log.recruit_points_log_YYYYMM.
type recruitPointStorer struct{}

func (recruitPointStorer) kind() int32     { return design.ItemKindRecruitPoint }
func (recruitPointStorer) lackCode() int32 { return bizerr.RecruitPointLack }

func (recruitPointStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	row, err := s.getRecruitEntity(ctx, pid)
	if err != nil || row == nil {
		return 0, err
	}
	return row.Points, nil
}

func (recruitPointStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error) {
	row, err := s.getRecruitEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row.Points += total
	if err := s.recruits.Update(ctx, row); err != nil {
		return nil, err
	}
	details := detailsFromItems(items)
	s.writeRecruitPointsLog(ctx, pid, details, 1, row.Points, cause, remark)
	return details, nil
}

func (st recruitPointStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	return st.doCostCause(ctx, s, pid, items, 0, "")
}

func (recruitPointStorer) doCostCause(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error) {
	row, err := s.getRecruitEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row.Points -= total
	if err := s.recruits.Update(ctx, row); err != nil {
		return nil, err
	}
	details := detailsFromItems(items)
	s.writeRecruitPointsLog(ctx, pid, details, -1, row.Points, cause, remark)
	return details, nil
}

// writeRecruitPointsLog ports NumberThingStorer.afterAdd/afterCost: one log
// row per detail with the post-change curr and the ItemType desc thing name.
func (s *Service) writeRecruitPointsLog(ctx context.Context, pid int64, details []thingDetail, sign int64, curr int64, cause int32, remark string) {
	if s.recruitPointsLogs == nil || len(details) == 0 {
		return
	}
	ownerName := ""
	if p, err := s.players.GetByID(ctx, pid); err == nil && p != nil {
		ownerName = p.Nick
	}
	now := time.Now()
	logs := make([]store.RecruitPointsLog, 0, len(details))
	for _, d := range details {
		logs = append(logs, store.RecruitPointsLog{
			OwnerID:       pid,
			OwnerName:     ownerName,
			ThingID:       d.ThingID,
			ThingName:     "招募积分",
			Delta:         sign * d.Num,
			Curr:          curr,
			GameCause:     cause,
			GameCauseText: gameCauseText(cause),
			Time:          now,
			Remark:        remark,
		})
	}
	if err := s.recruitPointsLogs.Insert(ctx, logs); err != nil {
		slog.Error("recruit points log insert failed", "playerID", pid, "err", err)
	}
}

// ---------- events ----------

// logRecruitPrizeDraw ports RecruitTimesLogger.listen(RecruitNumEvent).
func (s *Service) logRecruitPrizeDraw(ctx context.Context, e RecruitNumEvent) {
	if s.recruitPrizeDrawLogs == nil {
		return
	}
	now := time.Now()
	if err := s.recruitPrizeDrawLogs.Insert(ctx, &store.RecruitPrizeDrawLog{
		Pid:      e.PlayerID,
		Multiple: e.Multiple,
		Time:     now,
		DateStr:  now.Format("20060102"),
	}); err != nil {
		slog.Error("recruit prize draw log insert failed", "playerID", e.PlayerID, "err", err)
	}
}

// logRecruitRefresh ports RecruitTimesLogger.listen(RecruitRefreshEvent):
// GIVE_UP or countHand refreshes are logged.
func (s *Service) logRecruitRefresh(ctx context.Context, e RecruitRefreshEvent) {
	if e.RefreshType != RefreshTypeGiveUp && !isRefreshCountHand(e.RefreshType) {
		return
	}
	if s.recruitRefreshLogs == nil {
		return
	}
	now := time.Now()
	if err := s.recruitRefreshLogs.Insert(ctx, &store.RecruitRefreshLog{
		Pid:         e.PlayerID,
		Time:        now,
		RefreshType: e.RefreshType,
		DateStr:     now.Format("20060102"),
	}); err != nil {
		slog.Error("recruit refresh log insert failed", "playerID", e.PlayerID, "err", err)
	}
}

// registerRecruitEvents wires RecruitTimesLogger subscribers.
func (s *Service) registerRecruitEvents() {
	eventbus.Subscribe(s.events, func(ctx context.Context, e RecruitNumEvent) {
		s.logRecruitPrizeDraw(ctx, e)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e RecruitRefreshEvent) {
		s.logRecruitRefresh(ctx, e)
	})
}

// compile-time check that the recruit point storer implements the optional
// cause-aware cost interface.
var _ thingCauseCoster = recruitPointStorer{}
