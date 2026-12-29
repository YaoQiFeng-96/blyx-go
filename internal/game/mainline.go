package game

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// sceneOpening mirrors Java module.mainline.struct.SceneOpening. The JSON
// field keeps the Java misspelling "payProgess".
type sceneOpening struct {
	ID         int32            `json:"id"`
	PayProgess map[string]int64 `json:"payProgess"`
}

// buildPbSceneOpening ports PbHelper.build(SceneOpening).
func buildPbSceneOpening(o *sceneOpening) *pb.PbSceneOpening {
	if o == nil {
		return &pb.PbSceneOpening{}
	}
	out := &pb.PbSceneOpening{Id: o.ID}
	keys := make([]string, 0, len(o.PayProgess))
	for k := range o.PayProgess {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, _ := strconv.Atoi(keys[i])
		b, _ := strconv.Atoi(keys[j])
		return a < b
	})
	for _, k := range keys {
		id, _ := strconv.Atoi(k)
		out.Pay = append(out.Pay, &pb.PbItem{Item: int32(id), Num: o.PayProgess[k]})
	}
	return out
}

// taskData mirrors org.gaming.prefab.task.Task (JSON: id, process, status).
type taskData struct {
	ID      int32 `json:"id"`
	Process int64 `json:"process"`
	Status  int32 `json:"status"`
}

// mainlinePlayerData is the parsed view of a mainline_player row.
type mainlinePlayerData struct {
	row      *store.MainlinePlayer
	curTask  taskData
	parallel map[int32]*taskData
	finish   map[int32]bool
}

func (m *mainlinePlayerData) task() *taskData                    { return &m.curTask }
func (m *mainlinePlayerData) parallelTasks() map[int32]*taskData { return m.parallel }

func parseTask(raw string) taskData {
	var t taskData
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &t)
	}
	return t
}

func parseTaskMap(raw string) map[int32]*taskData {
	out := map[int32]*taskData{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[int32]*taskData{}
	}
	for k, v := range out {
		if v == nil {
			delete(out, k)
		}
	}
	return out
}

func parseInt32List(raw string) []int32 {
	if raw == "" {
		return nil
	}
	var list []int32
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	return list
}

func parseSceneOpeningMap(raw string) []*sceneOpening {
	if raw == "" {
		return nil
	}
	var tmp map[string]*sceneOpening
	if err := json.Unmarshal([]byte(raw), &tmp); err != nil {
		return nil
	}
	out := make([]*sceneOpening, 0, len(tmp))
	for _, v := range tmp {
		if v != nil {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// newMainlinePlayerRow ports MainlinePlayerService.createWhenNull.
func (s *Service) newMainlinePlayerRow(playerID int64, now time.Time) *store.MainlinePlayer {
	row := &store.MainlinePlayer{
		Pid:               playerID,
		CurrScene:         1,
		DailyTime:         now,
		NextBoxTime:       now,
		CampProducesJSON:  "{}",
		BossTreasureJSON:  `{"boxType":0,"disappearTime":0,"boxArg":0}`,
		MapTreasureJSON:   `{"boxType":0,"disappearTime":0,"boxArg":0}`,
		TaskJSON:          `{"id":0,"process":0,"status":0}`,
		ParallelTasksJSON: "{}",
		FinishTasksJSON:   "[]",
	}
	parallel := map[int32]*taskData{}
	if first := s.tables.MainlineTask.FirstTask(); first != nil {
		row.TaskJSON = encodeJSON(taskData{ID: first.ID}, `{"id":0,"process":0,"status":0}`)
	}
	for _, cfg := range s.tables.MainlineTask.All() {
		if cfg.PreTask == 0 {
			continue
		}
		parallel[cfg.ID] = &taskData{ID: cfg.ID}
	}
	if len(parallel) > 0 {
		row.ParallelTasksJSON = encodeJSON(parallel, "{}")
	}
	return row
}

// loadMainlinePlayer ports MainlinePlayerService.getEntity: load the row,
// create it when missing, and run checkFixTask.
func (s *Service) loadMainlinePlayer(ctx context.Context, playerID int64) (*mainlinePlayerData, error) {
	row, err := s.mainlinePlayers.Get(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		now := time.Now()
		row = s.newMainlinePlayerRow(playerID, now)
		if err := s.mainlinePlayers.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.mainlinePlayers.Get(ctx, playerID); err != nil {
				return nil, err
			}
			if row == nil {
				row = s.newMainlinePlayerRow(playerID, now)
			}
		}
	}
	d := &mainlinePlayerData{
		row:      row,
		curTask:  parseTask(jsonOr(row.TaskJSON, `{"id":0,"process":0,"status":0}`)),
		parallel: parseTaskMap(jsonOr(row.ParallelTasksJSON, "{}")),
		finish:   map[int32]bool{},
	}
	for _, id := range parseInt32List(jsonOr(row.FinishTasksJSON, "[]")) {
		d.finish[id] = true
	}
	// PlayerOneToOneResetableService.getEntity: daily reset when now > daily_time
	if err := s.resetMainlineDailyIfNeeded(ctx, d); err != nil {
		return nil, err
	}
	if err := s.checkFixTask(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

// resetMainlineDailyIfNeeded ports PlayerOneToOneResetableService daily reset +
// MainlinePlayerService.doDailyReset: daily_time advances to nextDayOTime (next
// 05:00) and campTime/campAdvNum/killNum/treasureNum are cleared.
func (s *Service) resetMainlineDailyIfNeeded(ctx context.Context, d *mainlinePlayerData) error {
	now := time.Now()
	if !now.After(d.row.DailyTime) {
		return nil
	}
	d.row.DailyTime = nextDayOTime(now)
	d.row.CampTime = 0
	d.row.CampAdvNum = 0
	d.row.KillNum = 0
	d.row.TreasureNum = 0
	return s.mainlinePlayers.Update(ctx, d.row)
}

// checkFixTask ports MainlinePlayerService.checkFixTask: make sure every
// MainlineTask config is present in task / parallelTasks / finishTasks.
func (s *Service) checkFixTask(ctx context.Context, d *mainlinePlayerData) error {
	taskNum := len(d.parallel) + len(d.finish)
	if d.curTask.ID > 0 {
		taskNum++
	}
	all := s.tables.MainlineTask.All()
	if taskNum == len(all) {
		return nil
	}
	for _, cfg := range all {
		if d.finish[cfg.ID] || d.curTask.ID == cfg.ID {
			continue
		}
		if _, ok := d.parallel[cfg.ID]; ok {
			continue
		}
		d.parallel[cfg.ID] = &taskData{ID: cfg.ID}
	}
	d.row.ParallelTasksJSON = encodeJSON(d.parallel, "{}")
	return s.mainlinePlayers.Update(ctx, d.row)
}

// newMainlineScene ports MainlineSceneService.newScene.
func (s *Service) newMainlineScene(ctx context.Context, playerID int64, identity int32) (*store.MainlineScene, error) {
	existing, err := s.mainlineScenes.GetByPidAndIdentity(ctx, playerID, identity)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	sc := &store.MainlineScene{
		Pid:                  playerID,
		Identity:             identity,
		MaxStage:             1,
		CurrStage:            1,
		FirstStagesJSON:      "[]",
		TeleportsJSON:        "[]",
		OpeningTeleportsJSON: "{}",
		FogsJSON:             "[]",
		OpeningFogsJSON:      "{}",
		NpcsJSON:             "[]",
		OpeningNpcsJSON:      "{}",
		DungeonsJSON:         "[]",
		KillMonstersJSON:     "[]",
	}
	if err := s.mainlineScenes.Insert(ctx, sc); err != nil {
		if store.IsDuplicateKey(err) {
			return s.mainlineScenes.GetByPidAndIdentity(ctx, playerID, identity)
		}
		return nil, err
	}
	return sc, nil
}

// onPlayerCreate runs Java PlayerOneToOneService.createPlayerDatas (all
// one-to-one player rows) followed by the PlayerCreateEvent listeners ported
// so far:
//   - createPlayerDatas: player_detail, login_sign, privilege_boost, bag,
//     equip_wear, evil_furnace, hero_troop, home, open_function, training_camp,
//     p1005_xslb_player, privilege_normal, golden_pig, recharge_player,
//     first_recharge, day_recharge, recruit (mainline_player is created below too)
//   - HeroService.listen: grant battleConst hero_on_create, create the first
//     (MAINLINE) formation
//   - MainlineSceneService.listen: create the first scene and set curr_scene
func (s *Service) onPlayerCreate(ctx context.Context, playerID int64) error {
	// PlayerOneToOneService.createPlayerDatas runs before PlayerCreateEvent.
	if err := s.createPlayerOneToOneRows(ctx, playerID); err != nil {
		return err
	}
	if items := s.tables.BattleConst.Items("hero_on_create"); len(items) > 0 {
		if _, err := s.ThingAdd(ctx, playerID, items, NoticeNo); err != nil {
			return err
		}
	}
	if _, err := s.getFormationEntity(ctx, playerID, BattleTypeMainline); err != nil {
		return err
	}
	first := s.tables.MainlineScene.First()
	if first == nil {
		return nil
	}
	scene, err := s.newMainlineScene(ctx, playerID, first.ID)
	if err != nil {
		return err
	}
	mp, err := s.loadMainlinePlayer(ctx, playerID)
	if err != nil {
		return err
	}
	mp.row.CurrScene = scene.Identity
	return s.mainlinePlayers.Update(ctx, mp.row)
}

// createPlayerOneToOneRows ports PlayerOneToOneService.createPlayerDatas for
// the one-to-one services whose modules are migrated: each service's
// createWhenNull row is inserted at player create (instead of waiting for the
// first lazy getEntity). PlayerOneToOneResetableService rows
// (login_sign/p1005_xslb_player) are created through their getEntity which
// immediately runs the daily reset, matching Java's first getEntity after
// createPlayerDatas; mail_player mirrors createWhenNull + insert (read_time
// now, last_read_time 0 until the first onGet); daily_task/weekly_task go
// through their getEntity which inserts createWhenNull (daily_time/weekly_time
// now) and immediately runs the reset; achievement builds its task map from
// AchievementTask (all tasks unstarted); privilege_normal, golden_pig,
// recharge_player, first_recharge, day_recharge, recruit, village and purgatory
// go through their getEntity (createWhenNull + immediate daily reset like
// login_sign); tower likewise goes through getTowerEntity, dungeon goes
// through getDungeonEntity (createWhenNull + daily_time advance, empty
// doDailyReset). Rows of unmigrated modules (arena_player, p7_qi_ri_mu_biao,
// ...) are created when those modules are migrated.
// shop_player is a one-to-many (pid, shop_id) table created lazily by the
// ExchangeShop DETAIL push / exchange, not here.
func (s *Service) createPlayerOneToOneRows(ctx context.Context, playerID int64) error {
	if _, err := s.getPlayerDetailEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getLoginSignEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getPrivilegeNormalEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getGoldenPigEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getRechargePlayerEntity(ctx, playerID); err != nil {
		return err
	}
	if _, _, err := s.getFirstRechargeEntity(ctx, playerID); err != nil {
		return err
	}
	if _, _, err := s.getDayRechargeEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getRecruitEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getVillageEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getPurgatoryEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getTowerEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getDungeonEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getVipEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getBagEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getEquipWearEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getEvilFurnaceEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getHeroTroopEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getHomeEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.loadOpenFunction(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getTrainingCampEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getXslbPlayerEntity(ctx, playerID); err != nil {
		return err
	}
	if err := s.createMailPlayerRow(ctx, playerID); err != nil {
		return err
	}
	if _, _, err := s.getDailyTaskEntity(ctx, playerID); err != nil {
		return err
	}
	if _, _, err := s.getWeeklyTaskEntity(ctx, playerID); err != nil {
		return err
	}
	if _, _, _, err := s.getAchievementEntity(ctx, playerID); err != nil {
		return err
	}
	if _, err := s.getRankPlayerEntity(ctx, playerID); err != nil {
		return err
	}
	if err := s.createArenaPlayerRow(ctx, playerID); err != nil {
		return err
	}
	return nil
}

// ensureFirstMainlineScene ports MainlineSceneService.listen(PlayerLoginEvent):
// create the first scene if the player has none.
func (s *Service) ensureFirstMainlineScene(ctx context.Context, playerID int64) error {
	first := s.tables.MainlineScene.First()
	if first == nil {
		return nil
	}
	if _, err := s.newMainlineScene(ctx, playerID, first.ID); err != nil {
		return err
	}
	return nil
}

func buildPbTask(t taskData) *pb.PbTask {
	return &pb.PbTask{Id: t.ID, Progress: t.Process, Status: t.Status}
}

// buildPbMainlineScene ports MainlineSceneService.build.
func buildPbMainlineScene(sc *store.MainlineScene) *pb.PbMainlineScene {
	out := &pb.PbMainlineScene{
		SceneId:     sc.Identity,
		MaxStage:    sc.MaxStage,
		CurrStage:   sc.CurrStage,
		FirstStages: parseInt32List(jsonOr(sc.FirstStagesJSON, "[]")),
		Fogs:        parseInt32List(jsonOr(sc.FogsJSON, "[]")),
		Teleports:   parseInt32List(jsonOr(sc.TeleportsJSON, "[]")),
		Npcs:        parseInt32List(jsonOr(sc.NpcsJSON, "[]")),
		PortalX:     sc.PortalX,
		PortalY:     sc.PortalY,
		Dungeons:    parseInt32List(jsonOr(sc.DungeonsJSON, "[]")),
		OpenNext:    sc.OpenNext,
	}
	for _, o := range parseSceneOpeningMap(jsonOr(sc.OpeningTeleportsJSON, "{}")) {
		out.OpeningTeleports = append(out.OpeningTeleports, buildPbSceneOpening(o))
	}
	for _, o := range parseSceneOpeningMap(jsonOr(sc.OpeningFogsJSON, "{}")) {
		out.OpeningFogs = append(out.OpeningFogs, buildPbSceneOpening(o))
	}
	for _, o := range parseSceneOpeningMap(jsonOr(sc.OpeningNpcsJSON, "{}")) {
		out.OpeningNpcs = append(out.OpeningNpcs, buildPbSceneOpening(o))
	}
	return out
}

// PushMainline ports MainlineHandler.pushInfo.
func (s *Service) PushMainline(ctx context.Context, playerID int64) (proto.Message, error) {
	mp, err := s.loadMainlinePlayer(ctx, playerID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	mp.row.NextBoxTime = now.Add(time.Duration(s.tables.BattleConst.Int("mainline_box_time")) * time.Second)

	scenes, err := s.mainlineScenes.ListByPid(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if len(scenes) == 0 {
		if err := s.ensureFirstMainlineScene(ctx, playerID); err != nil {
			return nil, err
		}
		if scenes, err = s.mainlineScenes.ListByPid(ctx, playerID); err != nil {
			return nil, err
		}
	}
	// Java only mutates nextBoxTime on the cached entity; persist it so the
	// row stays in sync with the pushed value.
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}

	resp := &pb.MainlineInfoResponse{
		NextBoxTime: mp.row.NextBoxTime.UnixMilli(),
		CampAdvNum:  mp.row.CampAdvNum,
		Task:        buildPbTask(mp.curTask),
	}
	for _, sc := range scenes {
		resp.Scenes = append(resp.Scenes, buildPbMainlineScene(sc))
	}
	return resp, nil
}
