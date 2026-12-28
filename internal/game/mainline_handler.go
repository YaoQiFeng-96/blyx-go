package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"time"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
)

// ---------- helpers ----------

// parseOpeningMap decodes a mainline_scene opening_* JSON column
// ({"<id>":{"id":..,"payProgess":{..}}}) into a map keyed by opening id.
func parseOpeningMap(raw string) map[int32]*sceneOpening {
	out := map[int32]*sceneOpening{}
	if raw == "" {
		return out
	}
	var tmp map[string]*sceneOpening
	if err := json.Unmarshal([]byte(raw), &tmp); err != nil {
		return out
	}
	for k, v := range tmp {
		if v == nil {
			continue
		}
		id, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		if v.PayProgess == nil {
			v.PayProgess = map[string]int64{}
		}
		out[int32(id)] = v
	}
	return out
}

// sceneOpeningOf ports MainlineScene.getOpeningFog/Teleport/Npc: lazily create
// the opening entry with id set.
func sceneOpeningOf(m map[int32]*sceneOpening, id int32) *sceneOpening {
	o := m[id]
	if o == nil {
		o = &sceneOpening{ID: id, PayProgess: map[string]int64{}}
		m[id] = o
	}
	return o
}

func encodeOpeningMap(m map[int32]*sceneOpening) string {
	if m == nil {
		return "{}"
	}
	return encodeJSON(m, "{}")
}

// buildPbThingReceipt ports PbHelper.build(RewardReceipt).
func buildPbThingReceipt(r *thingReceipt) *pb.PbThingReceipt {
	out := &pb.PbThingReceipt{}
	if r == nil {
		return out
	}
	for _, d := range r.details {
		out.Things = append(out.Things, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
	}
	return out
}

func buildPbTreasureBox(b treasureBox) *pb.PbTreasureBox {
	return &pb.PbTreasureBox{DisappearTime: b.DisappearTime, BoxType: b.BoxType, BoxArg: b.BoxArg}
}

// mainlineContext returns the current battle context when the player is in a
// MAINLINE battle (Java BaseBattleProcessor.getCurrContext + battleType check).
func (s *Service) mainlineContext(pid int64) *battleContext {
	c := s.getCurrBattleContext(pid)
	if c == nil || c.battleType != BattleTypeMainline {
		return nil
	}
	return c
}

// checkAndPushNewFunctions ports OpenFunctionService.checkAndPushNewFunctions.
func (s *Service) checkAndPushNewFunctions(ctx context.Context, pid int64) {
	d, err := s.loadOpenFunction(ctx, pid)
	if err != nil {
		slog.Error("checkAndPushNewFunctions: load failed", "playerID", pid, "err", err)
		return
	}
	newIDs, err := s.checkAndGetNewFunctions(ctx, pid, d)
	if err != nil {
		slog.Error("checkAndPushNewFunctions failed", "playerID", pid, "err", err)
		return
	}
	for _, id := range s.filterFunctionByDevice("", newIDs) {
		s.pushToPlayer(pid, &pb.OpenFunctionMessage{OpenFunctionId: id})
	}
}

// ---------- MainlineHandler ----------

// MainlineFogOpen ports MainlineHandler.fogOpen (400004).
func (s *Service) MainlineFogOpen(ctx context.Context, pid int64, fogID int32) (*pb.MainlineFogOpenResponse, error) {
	bc := s.mainlineContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	scene, err := s.getMainlineSceneOrThrow(ctx, pid, bc.sceneID)
	if err != nil {
		return nil, err
	}
	fogs := parseInt32List(jsonOr(scene.FogsJSON, "[]"))
	if contains32(fogs, fogID) {
		return nil, bizerr.New(bizerr.FogOpened)
	}
	cfg := s.tables.SceneFog.Get(bc.sceneID, fogID)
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
	if player.Level < cfg.OpenLevel {
		return nil, bizerr.New(bizerr.FogLevelLimit)
	}
	openings := parseOpeningMap(jsonOr(scene.OpeningFogsJSON, "{}"))
	opening := sceneOpeningOf(openings, fogID)
	canOpen, err := s.checkSceneOpening(ctx, pid, opening, cfg.OpenCosts)
	if err != nil {
		return nil, err
	}
	if canOpen {
		delete(openings, fogID)
		fogs = append(fogs, fogID)
	}
	scene.FogsJSON = encodeJSON(fogs, "[]")
	scene.OpeningFogsJSON = encodeOpeningMap(openings)
	if err := s.mainlineScenes.Update(ctx, scene); err != nil {
		return nil, err
	}
	if canOpen {
		// FogOpenEvent is posted after the scene update so listeners (rank fog count) observe the opened fog.
		eventbus.Post(ctx, s.events, FogOpenEvent{PlayerID: pid, SceneID: bc.sceneID, FogID: fogID})
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskBuildingCleansing, []int32{fogID}, 1)})
	}
	resp := &pb.MainlineFogOpenResponse{}
	if canOpen {
		resp.UnlockFog = fogID
	} else {
		resp.OpeningFog = buildPbSceneOpening(opening)
	}
	return resp, nil
}

// MainlineTeleportOpen ports MainlineHandler.teleportOpen (400005).
func (s *Service) MainlineTeleportOpen(ctx context.Context, pid int64, teleportID int32) (*pb.MainlineTeleportOpenResponse, error) {
	bc := s.mainlineContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	scene, err := s.getMainlineSceneOrThrow(ctx, pid, bc.sceneID)
	if err != nil {
		return nil, err
	}
	teleports := parseInt32List(jsonOr(scene.TeleportsJSON, "[]"))
	if contains32(teleports, teleportID) {
		return nil, bizerr.New(bizerr.TeleportOpened)
	}
	cfg := s.tables.SceneTeleport.Get(bc.sceneID, teleportID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	openings := parseOpeningMap(jsonOr(scene.OpeningTeleportsJSON, "{}"))
	opening := sceneOpeningOf(openings, teleportID)
	canOpen, err := s.checkSceneOpening(ctx, pid, opening, cfg.OpenCosts)
	if err != nil {
		return nil, err
	}
	if canOpen {
		delete(openings, teleportID)
		teleports = append(teleports, teleportID)
		// BuildingTransmitEvent
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskBuildingTransmit, []int32{teleportID}, 1)})
	}
	scene.TeleportsJSON = encodeJSON(teleports, "[]")
	scene.OpeningTeleportsJSON = encodeOpeningMap(openings)
	if err := s.mainlineScenes.Update(ctx, scene); err != nil {
		return nil, err
	}
	resp := &pb.MainlineTeleportOpenResponse{}
	if canOpen {
		resp.UnlockTeleport = teleportID
	} else {
		resp.OpeningTeleport = buildPbSceneOpening(opening)
	}
	return resp, nil
}

// MainlineNpcOpen ports MainlineHandler.npcOpen (400006).
func (s *Service) MainlineNpcOpen(ctx context.Context, pid int64, npcID int32) (*pb.MainlineNpcOpenResponse, error) {
	bc := s.mainlineContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	scene, err := s.getMainlineSceneOrThrow(ctx, pid, bc.sceneID)
	if err != nil {
		return nil, err
	}
	npcs := parseInt32List(jsonOr(scene.NpcsJSON, "[]"))
	if contains32(npcs, npcID) {
		return nil, bizerr.New(bizerr.NpcOpened)
	}
	cfg := s.tables.SceneNpc.Get(bc.sceneID, npcID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	openings := parseOpeningMap(jsonOr(scene.OpeningNpcsJSON, "{}"))
	opening := sceneOpeningOf(openings, npcID)
	canOpen, err := s.checkSceneOpening(ctx, pid, opening, cfg.QuestCosts)
	if err != nil {
		return nil, err
	}
	var receipt *thingReceipt
	if canOpen {
		delete(openings, npcID)
		npcs = append(npcs, npcID)
		receipt, err = s.ThingAddCause(ctx, pid, cfg.FinishRewards, NoticeTips, GameCauseMainlineNpcOpen, "")
		if err != nil {
			return nil, err
		}
		for _, d := range receipt.details {
			itemCfg := s.tables.Item.Get(d.ThingID)
			if itemCfg != nil && itemCfg.Kind == design.ItemKindHero {
				// 尝试自动上阵
				s.tryAutoIntoFormations(ctx, bc, itemCfg.ID)
			}
		}
		// NpcInteractionEvent
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskNpcInteraction, []int32{npcID}, 1)})
	}
	scene.NpcsJSON = encodeJSON(npcs, "[]")
	scene.OpeningNpcsJSON = encodeOpeningMap(openings)
	if err := s.mainlineScenes.Update(ctx, scene); err != nil {
		return nil, err
	}
	resp := &pb.MainlineNpcOpenResponse{}
	if canOpen {
		resp.UnlockNpc = npcID
		resp.Receipt = buildPbThingReceipt(receipt)
	} else {
		resp.OpeningNpc = buildPbSceneOpening(opening)
	}
	return resp, nil
}

// MainlineSetPortal ports MainlineHandler.setPortal (400007).
func (s *Service) MainlineSetPortal(ctx context.Context, pid int64, portalX, portalY int32) (*pb.MainlineSetPortalResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	scene, err := s.getMainlineSceneOrThrow(ctx, pid, mp.row.CurrScene)
	if err != nil {
		return nil, err
	}
	scene.PortalX = portalX
	scene.PortalY = portalY
	if err := s.mainlineScenes.Update(ctx, scene); err != nil {
		return nil, err
	}
	return &pb.MainlineSetPortalResponse{PortalX: scene.PortalX, PortalY: scene.PortalY}, nil
}

// MainlineUsePortal ports MainlineHandler.usePortal (400008).
func (s *Service) MainlineUsePortal(ctx context.Context, pid int64) (*pb.MainlineUsePortalResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	scene, err := s.getMainlineSceneOrThrow(ctx, pid, mp.row.CurrScene)
	if err != nil {
		return nil, err
	}
	px, py := scene.PortalX, scene.PortalY
	if px == 0 || py == 0 {
		return nil, bizerr.New(bizerr.MainlinePortalMiss)
	}
	scene.PortalX = 0
	scene.PortalY = 0
	if err := s.mainlineScenes.Update(ctx, scene); err != nil {
		return nil, err
	}
	return &pb.MainlineUsePortalResponse{PortalX: px, PortalY: py}, nil
}

// MainlineStartCamp ports MainlineHandler.startCamp (400016).
func (s *Service) MainlineStartCamp(ctx context.Context, pid int64) (*pb.MainlineStartCampResponse, error) {
	if s.mainlineContext(pid) == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	if mp.row.Camping {
		return nil, bizerr.New(bizerr.Camping)
	}
	mp.row.Camping = true
	mp.row.CampProducesJSON = "{}"
	mp.row.StartCampTime = time.Now().UnixMilli()
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	// CampSetupEvent
	s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOfDefault(TaskCampSetup)})
	return &pb.MainlineStartCampResponse{CampAdvEndTime: mp.row.CampAdvEndTime}, nil
}

// MainlineEndCamp ports MainlineHandler.endCamp (400017).
func (s *Service) MainlineEndCamp(ctx context.Context, pid int64) (*pb.MainlineEndCampResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	if !mp.row.Camping {
		return nil, bizerr.New(bizerr.NotCamping)
	}
	now := time.Now().UnixMilli()
	newCampTime := now - mp.row.StartCampTime
	mp.row.Camping = false
	mp.row.CampTime += newCampTime
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	minutes := newCampTime / (60 * 1000)
	if minutes > 0 {
		// CampTimeEvent
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskCampTime, nil, minutes)})
	}
	resp := &pb.MainlineEndCampResponse{CurrCampTime: newCampTime}
	produces := parseCampProduces(mp.row.CampProducesJSON)
	ids := make([]int32, 0, len(produces))
	for id := range produces {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		p := produces[id]
		resp.Things = append(resp.Things, &pb.PbThing{Identity: p.Item, Num: p.Num})
	}
	return resp, nil
}

// MainlineOpenCampAdv ports MainlineHandler.openCampAdv (400019).
func (s *Service) MainlineOpenCampAdv(ctx context.Context, pid int64) (*pb.MainlineOpenCampAdvResponse, error) {
	if s.mainlineContext(pid) == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	if !mp.row.Camping {
		return nil, bizerr.New(bizerr.NotCamping)
	}
	now := time.Now().UnixMilli()
	if mp.row.CampAdvEndTime >= now {
		return nil, bizerr.New(bizerr.CampAdvNotEnd)
	}
	if mp.row.CampAdvNum >= int32(s.tables.BattleConst.Int("camp_adv_max_num")) {
		return nil, bizerr.New(bizerr.CampAdvNoNum)
	}
	mp.row.CampAdvNum++
	mp.row.CampAdvEndTime = now + s.tables.BattleConst.Int("camp_adv_time")*1000
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	// MainlineCampAdvEvent
	s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOfDefault(TaskWatchAdv)})
	return &pb.MainlineOpenCampAdvResponse{
		CampAdvEndTime: mp.row.CampAdvEndTime,
		CampAdvNum:     mp.row.CampAdvNum,
	}, nil
}

// MainlineHarvest ports MainlineHandler.harvest (400010).
func (s *Service) MainlineHarvest(ctx context.Context, pid int64, zoneID, harvestID int32) (*pb.MainlineHarvestResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	if bc.battleType != BattleTypeMainline {
		return nil, bizerr.New(bizerr.MainlineCanHarvest)
	}
	var harvest *harvestThing
	if zone := bc.zoneMap[zoneID]; zone != nil {
		harvest = zone.Harvests[harvestID]
	}
	if harvest == nil {
		return nil, bizerr.New(bizerr.MainlineNoHarvest)
	}
	now := time.Now().UnixMilli()
	if now < harvest.RebornTime {
		return nil, bizerr.New(bizerr.MainlineHarvested)
	}
	cfg := s.tables.Harvest.Get(harvest.Identity)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	harvest.RebornTime = now + int64(cfg.RefreshTime)*1000
	if len(cfg.Produce) > 0 {
		reward := cfg.Produce[0]
		if _, err := s.ThingAddCause(ctx, pid, []design.Item{reward}, NoticeSilent, GameCauseMainlineHarvest, ""); err != nil {
			return nil, err
		}
		// HomeCollectionResourceEvent
		conds := []int32{reward.Item}
		s.emitTaskChanges(ctx, pid, []taskChange{
			taskChangeOf(TaskHomeCollectionRes, conds, reward.Num),
			taskChangeOf(TaskHomeCollectionNum, conds, reward.Num),
		})
	}
	return &pb.MainlineHarvestResponse{
		ZoneId:     zoneID,
		HarvestId:  harvest.ID,
		RebornTime: harvest.RebornTime,
	}, nil
}

// MainlineTaskReward ports MainlineHandler.taskReward (400011).
func (s *Service) MainlineTaskReward(ctx context.Context, pid int64) (*pb.MainlineTaskRewardResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	oldTask := mp.curTask
	if oldTask.ID == 0 {
		return nil, bizerr.New(bizerr.MainlineTaskAllFin)
	}
	if oldTask.Status != taskDone {
		return nil, bizerr.New(bizerr.MainlineTaskUnfin)
	}
	cfg := s.tables.MainlineTask.Get(oldTask.ID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	nextCfg := s.tables.MainlineTask.FindByPreTask(oldTask.ID)
	if nextCfg != nil {
		nextTask := mp.parallel[nextCfg.ID]
		delete(mp.parallel, nextCfg.ID)
		if nextTask == nil {
			return nil, bizerr.New(bizerr.MainlineTaskError, fmt.Sprint(nextCfg.ID))
		}
		if nextCfg.Parallel == 1 {
			mp.curTask = *nextTask
		} else {
			mp.curTask = taskData{ID: nextCfg.ID}
		}
		s.checkMainlineTask(ctx, pid, &mp.curTask)
	} else {
		// 主线任务全部完成
		mp.curTask = taskData{ID: 0}
	}
	mp.finish[oldTask.ID] = true
	saveTaskFields(mp)
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Rewards, NoticeTips, GameCauseMainlineFinTask, ""); err != nil {
		return nil, err
	}
	s.checkAndPushNewFunctions(ctx, pid)
	// ThingAdd 可能触发 HAVE_* 任务事件改写了任务数据，重新读取最新任务
	if fresh, err := s.mainlinePlayers.Get(ctx, pid); err == nil && fresh != nil {
		mp.curTask = parseTask(jsonOr(fresh.TaskJSON, `{"id":0,"process":0,"status":0}`))
	}
	return &pb.MainlineTaskRewardResponse{Task: buildPbTask(mp.curTask)}, nil
}

// MainlineBoxInfo ports MainlineHandler.boxInfo (400013).
func (s *Service) MainlineBoxInfo(ctx context.Context, pid int64, boxType int32) (*pb.MainlineBoxInfoResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	resp := &pb.MainlineBoxInfoResponse{
		LeftBoxNum: int32(s.tables.BattleConst.Int("mainline_box_max_num")) - mp.row.TreasureNum,
	}
	switch boxType {
	case 1:
		resp.TreasureBox = buildPbTreasureBox(parseTreasureBox(mp.row.BossTreasureJSON))
	case 2:
		resp.TreasureBox = buildPbTreasureBox(parseTreasureBox(mp.row.MapTreasureJSON))
	}
	return resp, nil
}

// MainlineTakeBox ports MainlineHandler.takeBox (400014).
func (s *Service) MainlineTakeBox(ctx context.Context, pid int64, boxType int32, watchAd bool) (*pb.MainlineTakeBoxResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	var rawPtr *string
	switch boxType {
	case 1:
		rawPtr = &mp.row.BossTreasureJSON
	case 2:
		rawPtr = &mp.row.MapTreasureJSON
	default:
		return nil, bizerr.New(bizerr.MainlineNoTypeBox)
	}
	box := parseTreasureBox(*rawPtr)
	if box.BoxType <= 0 {
		return nil, bizerr.New(bizerr.MainlineNoTypeBox)
	}
	now := time.Now().UnixMilli()
	if box.DisappearTime <= now {
		return nil, bizerr.New(bizerr.MainlineBoxTimeout)
	}
	var rewards []design.Item
	if box.BoxType == 1 {
		cfg := s.tables.MainlineTreasureBox.GetBossBox(box.BoxArg)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		rewards = s.randomRewards(cfg.Reward)
	} else {
		cfg := s.tables.MainlineTreasureBox.GetTimeBox(box.BoxArg)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		rewards = s.randomRewards(cfg.Reward)
	}
	if watchAd {
		for i := range rewards {
			rewards[i].Num = multiplyRewardInt(rewards[i].Num, 2)
		}
	}
	box.BoxType = 0
	box.DisappearTime = 0
	box.BoxArg = 0
	*rawPtr = encodeJSON(box, `{"boxType":0,"disappearTime":0,"boxArg":0}`)
	mp.row.TreasureNum++
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	watchAdRemark := "WatchAd:false"
	if watchAd {
		watchAdRemark = "WatchAd:true"
	}
	if _, err := s.ThingAddCause(ctx, pid, rewards, NoticeTips, GameCauseMainlineBox, watchAdRemark); err != nil {
		return nil, err
	}
	// MainlineOpenBoxEvent
	changes := []taskChange{taskChangeOfDefault(TaskTreasureBoxOpen)}
	if watchAd {
		changes = append(changes, taskChangeOfDefault(TaskWatchAdv))
	}
	s.emitTaskChanges(ctx, pid, changes)
	return &pb.MainlineTakeBoxResponse{}, nil
}

// MainlineRefreshBox ports MainlineHandler.refreshBox (400015).
func (s *Service) MainlineRefreshBox(ctx context.Context, pid int64) (*pb.MainlineRefreshBoxResponse, error) {
	bc := s.mainlineContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if !mp.row.NextBoxTime.Before(now) {
		return nil, bizerr.New(bizerr.MainlineBoxNotRefresh)
	}
	if mp.row.TreasureNum >= int32(s.tables.BattleConst.Int("mainline_box_max_num")) {
		return &pb.MainlineRefreshBoxResponse{
			NextBoxTime: mp.row.DailyTime.UnixMilli(),
			HasBox:      false,
		}, nil
	}
	cfg := s.tables.MainlineTreasureBox.GetTimeBox(bc.currZoneID)
	if cfg == nil {
		return &pb.MainlineRefreshBoxResponse{
			NextBoxTime: mp.row.NextBoxTime.UnixMilli(),
			HasBox:      false,
		}, nil
	}
	box := treasureBox{
		BoxType:       2,
		DisappearTime: now.UnixMilli() + s.tables.BattleConst.Int("mainline_box_time")*1000,
		BoxArg:        bc.currZoneID,
	}
	mp.row.MapTreasureJSON = encodeJSON(box, `{"boxType":0,"disappearTime":0,"boxArg":0}`)
	mp.row.NextBoxTime = now.Add(time.Duration(s.tables.BattleConst.Int("mainline_box_time")) * time.Second)
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	return &pb.MainlineRefreshBoxResponse{
		NextBoxTime: mp.row.NextBoxTime.UnixMilli(),
		HasBox:      true,
	}, nil
}

// MainlineChallengeBoss ports MainlineHandler.challengeBoss (400018): dot log
// only.
func (s *Service) MainlineChallengeBoss(ctx context.Context, pid int64, bossID int32) (*pb.MainlineChallengeBossResponse, error) {
	if mc := s.tables.Monster.Get(bossID); mc != nil && mc.Type == 3 {
		slog.Info("mainlineboss challenge", "playerID", pid, "bossID", bossID, "bossLevel", mc.Level)
	}
	return &pb.MainlineChallengeBossResponse{}, nil
}

// MainlineKillNum ports MainlineHandler.killNum (400020).
func (s *Service) MainlineKillNum(ctx context.Context, pid int64) (*pb.MainlineKillMonsterNumResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	return &pb.MainlineKillMonsterNumResponse{KillNum: mp.row.KillNum}, nil
}

// MainlineTakeHangReward ports MainlineHandler.takeHangReward (400022).
func (s *Service) MainlineTakeHangReward(ctx context.Context, pid int64) (*pb.MainlineTakeHangRewardResponse, error) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	if !mp.row.HangOpened || mp.row.HangBossID <= 0 || !mp.row.HasHangReward {
		return &pb.MainlineTakeHangRewardResponse{}, nil
	}
	now := time.Now().UnixMilli()
	hangTime := now - mp.row.HangStartTime
	hangMinute := hangTime / (60 * 1000)
	if hangMinute <= 0 {
		return &pb.MainlineTakeHangRewardResponse{}, nil
	}
	if maxDur := s.tables.BattleConst.Int("offline_duration_time"); hangMinute > maxDur {
		hangMinute = maxDur
	}
	cfgList := s.tables.OfflineBenefits.GetInMonsterCollector(mp.row.HangBossID)
	monsterCfg := s.tables.Monster.Get(mp.row.HangBossID)
	if monsterCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	// Java: float factor = player.getLevel() / monsterCfg.getLevel(); (int division)
	var factor float32
	if monsterCfg.Level != 0 {
		factor = float32(player.Level / monsterCfg.Level)
	}
	if factor > 1 {
		factor = 1
	}
	perMinute := int32(s.tables.BattleConst.Int("per_minute_monster"))
	var rewardList []design.Item
	for _, cfgRow := range cfgList {
		eachNum := cfgRow.Min + (cfgRow.Max-cfgRow.Min)*factor
		if cfgRow.Item == 3 { // ItemType.EXP thing id
			countMinute := hangMinute
			for _, expLimitCfg := range s.tables.ExpLimit.All() {
				if countMinute <= 0 {
					break
				}
				var leftMonsterNum int32
				if expLimitCfg.LimitMax <= 0 {
					leftMonsterNum = math.MaxInt32
				} else {
					leftMonsterNum = expLimitCfg.LimitMax - mp.row.KillNum
				}
				if leftMonsterNum <= 0 {
					continue
				}
				if perMinute <= 0 {
					continue
				}
				needMinute := leftMonsterNum / perMinute
				var useMinute int64
				if int64(needMinute) >= countMinute {
					useMinute = countMinute
				} else {
					useMinute = int64(needMinute)
				}
				if cfgRow.Time <= 0 {
					continue
				}
				multiple := float32(useMinute) / float32(cfgRow.Time)
				rewardNum := int64(eachNum * multiple)
				rewardNum = int64(float32(rewardNum) * expLimitCfg.ExpAdd)
				if rewardNum <= 0 {
					continue
				}
				rewardList = append(rewardList, design.Item{Item: cfgRow.Item, Num: rewardNum})
				mp.row.KillNum += int32(int64(perMinute) * useMinute)
				countMinute -= useMinute
			}
		} else {
			if cfgRow.Time <= 0 {
				continue
			}
			multiple := float32(hangMinute) / float32(cfgRow.Time)
			rewardNum := int64(eachNum * multiple)
			if rewardNum <= 0 {
				continue
			}
			rewardList = append(rewardList, design.Item{Item: cfgRow.Item, Num: rewardNum})
		}
	}
	mp.row.HangStartTime = now
	mp.row.HasHangReward = false
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	receipt, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseMainlineHang, "")
	if err != nil {
		return nil, err
	}
	return &pb.MainlineTakeHangRewardResponse{
		HangTime: hangTime,
		Receipt:  buildPbThingReceipt(receipt),
	}, nil
}

// MainlineTimeBoxFaraway ports MainlineHandler.timeBoxFaraway (400023).
func (s *Service) MainlineTimeBoxFaraway(ctx context.Context, pid int64) (*pb.MainlineTimeBoxFarawayResponse, error) {
	if s.mainlineContext(pid) == nil {
		return nil, bizerr.New(bizerr.NotInMainline)
	}
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if !mp.row.NextBoxTime.Before(now) {
		return nil, bizerr.New(bizerr.MainlineBoxNotRefresh)
	}
	box := parseTreasureBox(mp.row.MapTreasureJSON)
	if box.BoxType > 0 {
		box.BoxType = 0
		box.DisappearTime = 0
		box.BoxArg = 0
		mp.row.MapTreasureJSON = encodeJSON(box, `{"boxType":0,"disappearTime":0,"boxArg":0}`)
		mp.row.NextBoxTime = now.Add(10 * time.Second)
		if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
			return nil, err
		}
	}
	return &pb.MainlineTimeBoxFarawayResponse{NextBoxTime: mp.row.NextBoxTime.UnixMilli()}, nil
}

// onMainlineLogout ports MainlinePlayerService.listen(PlayerLogoutEvent):
// settle camping time and arm the offline hang reward.
func (s *Service) onMainlineLogout(ctx context.Context, pid int64) {
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		slog.Error("mainline logout listener failed", "playerID", pid, "err", err)
		return
	}
	needUpdate := false
	var campMinutes int64
	if mp.row.Camping {
		now := time.Now().UnixMilli()
		newCampTime := now - mp.row.StartCampTime
		mp.row.Camping = false
		mp.row.CampTime += newCampTime
		mp.row.CampProducesJSON = "{}"
		needUpdate = true
		campMinutes = newCampTime / (60 * 1000)
	}
	if mp.row.HangOpened {
		mp.row.HangStartTime = time.Now().UnixMilli()
		mp.row.HasHangReward = true
		needUpdate = true
	}
	if needUpdate {
		if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
			slog.Error("mainline logout update failed", "playerID", pid, "err", err)
		}
	}
	if campMinutes > 0 {
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskCampTime, nil, campMinutes)})
	}
}
