package game

import (
	"context"
	"log/slog"
	"sort"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

// TaskStatus values (org.gaming.prefab.task.TaskStatus).
const (
	taskUndo  int32 = 0
	taskDone  int32 = 1
	taskEmpty int32 = 2
)

// Task system types (PbTaskSystemType / module.task.TaskSystem).
const (
	taskSystemMainline     int32 = 1
	taskSystemDaily        int32 = 2
	taskSystemWeekly       int32 = 3
	taskSystemQRMB         int32 = 4
	taskSystemHDMB         int32 = 5
	taskSystemZhanLingGoal int32 = 6
	taskSystemAchievement  int32 = 7
)

// Task type identities (module.task.TaskType).
const (
	TaskKillMonster         = "KILL_MONSTER"
	TaskKillTypeMonster     = "KILL_TYPE_MONSTER"
	TaskLoginFirstEveryday  = "LOGIN_FIRST_EVERYDAY"
	TaskLogin               = "LOGIN"
	TaskCampSetup           = "CAMP_SETUP"
	TaskCampTime            = "CAMP_TIME"
	TaskRecruitRefresh      = "RECRUIT_REFRESH"
	TaskRecruitNum          = "RECRUIT_NUM"
	TaskHomeCollectionNum   = "HOME_COLLECTION_NUM"
	TaskHomeCollectionRes   = "HOME_COLLECTION_RESOURCE"
	TaskHeroUpLevel         = "HERO_UP_LEVEL"
	TaskHeroReachLevel      = "HERO_REACH_LEVEL"
	TaskTrainingCampUpLevel = "TRAININGCAMP_UP_LEVEL"
	TaskTreasureBoxOpen     = "TREASURE_BOX_OPEN"
	TaskRiftsClear          = "RIFTS_CLEAR"
	TaskUnlockBuildings     = "UNLOCK_BUILDINGS"
	TaskNpcInteraction      = "NPC_INTERACTION"
	TaskBuildingCleansing   = "BUILDING_CLEANSING"
	TaskBuildingTransmit    = "BUILDING_TRANSMIT"
	TaskCompleteDuplicate   = "COMPLETE_DUPLICATE"
	TaskFormationNum        = "FORMATION_NUM"
	TaskTowerChallengeNum   = "TOWER_CHALLENGE_NUM"
	TaskTowerChallengeTimes = "TOWER_CHALLENGE_TIMES"
	TaskTowerFloor          = "TOWER_FLOOR"
	TaskSalvageEquip        = "SALVAGE_EQUIP"
	TaskExchangeShop        = "EXCHANGE_SHOP"
	TaskHaveMine            = "HAVE_MINE"
	TaskHaveMeat            = "HAVE_MEAT"
	TaskHaveWood            = "HAVE_WOOD"
	TaskChallengeDungeons   = "CHALLENGE_DUNGEONS"
	TaskWearEquip           = "WEAR_EQUIP"
	TaskAccumulateRecharge  = "ACCUMULATE_RECHARGE"
	TaskRoleLevel           = "ROLE_LEVEL"
	TaskHaveItems           = "HAVE_ITEMS"
	TaskNumberOfDraws       = "NUMBER_OF_DRAWS"
	TaskFightingNum         = "FIGHTING_NUM"
	TaskTroopNum            = "TROOP_NUM"
	TaskShare               = "SHARE"
	TaskWatchAdv            = "WATCH_ADV"
)

// taskChange mirrors org.gaming.prefab.task.TaskChange.
type taskChange struct {
	Type       string
	Conditions []int32
	TargetNum  int64
}

// taskChangeOf ports TaskChange.of(type, conditions, num): num <= 0 means 1.
func taskChangeOf(typ string, conds []int32, num int64) taskChange {
	if num <= 0 {
		num = 1
	}
	if conds == nil {
		conds = []int32{}
	}
	return taskChange{Type: typ, Conditions: conds, TargetNum: num}
}

// taskChangeOfDefault ports TaskChange.of(type) (targetNum 1, no conditions).
func taskChangeOfDefault(typ string) taskChange {
	return taskChangeOf(typ, nil, 0)
}

// taskChangeZero ports TaskChange.ofZero(type) (targetNum 0, no conditions).
func taskChangeZero(typ string) taskChange {
	return taskChange{Type: typ, Conditions: []int32{}, TargetNum: 0}
}

// taskCheckFinish ports Task.checkFinish.
func taskCheckFinish(task *taskData, goal int64) {
	if task.Status == taskUndo && task.Process >= goal {
		task.Status = taskDone
	}
}

// taskConfigView is the ITaskConfig subset used by the task processors
// (identity=taskType, needConditions=taskParams, targetNum=taskTargetNum).
// Both the mainline and the daily/weekly task config rows map onto it.
type taskConfigView struct {
	TaskType      string
	TaskParams    []int64
	TaskTargetNum int64
}

func mainlineTaskView(cfg *design.MainlineTaskRow) taskConfigView {
	return taskConfigView{TaskType: cfg.TaskType, TaskParams: cfg.TaskParams, TaskTargetNum: cfg.TaskTargetNum}
}

func dailyWeeklyTaskView(cfg *design.DailyWeeklyTaskRow) taskConfigView {
	return taskConfigView{TaskType: cfg.TaskType, TaskParams: cfg.TaskParams, TaskTargetNum: cfg.TaskTargetNum}
}

func taskConfigParam(cfg taskConfigView, idx int) int64 {
	if idx < 0 || idx >= len(cfg.TaskParams) {
		return -1 << 62
	}
	return cfg.TaskParams[idx]
}

// taskProcessorHandle ports the AbstractTaskEventProcessor subclasses of all
// task types used by MainlineTask.csv and DailyWeeklyTask.csv. It reports
// whether the task changed.
func (s *Service) taskProcessorHandle(ctx context.Context, pid int64, task *taskData, ch taskChange, cfg taskConfigView) bool {
	if task.Status == taskDone || task.Status == taskEmpty {
		return false
	}
	switch cfg.TaskType {
	case TaskKillMonster, TaskHomeCollectionRes, TaskUnlockBuildings, TaskNpcInteraction,
		TaskBuildingCleansing, TaskBuildingTransmit, TaskCompleteDuplicate, TaskTowerChallengeTimes,
		TaskChallengeDungeons, TaskHaveItems, TaskNumberOfDraws:
		// ConditionsPlusTimesProcessor
		if len(ch.Conditions) > 0 && len(cfg.TaskParams) > 0 && int64(ch.Conditions[0]) == cfg.TaskParams[0] {
			task.Process += ch.TargetNum
			taskCheckFinish(task, cfg.TaskTargetNum)
			return true
		}
		return false
	case TaskKillTypeMonster:
		// KillMonsterTypeProcessor
		if len(ch.Conditions) > 0 && len(cfg.TaskParams) > 0 {
			mc := s.tables.Monster.Get(ch.Conditions[0])
			if mc == nil {
				slog.Warn("kill type monster task: monster not found", "monster", ch.Conditions[0])
				return false
			}
			if int64(mc.Type) == cfg.TaskParams[0] {
				task.Process += ch.TargetNum
				taskCheckFinish(task, cfg.TaskTargetNum)
				return true
			}
		}
		return false
	case TaskHomeCollectionNum:
		// HomeCollectionNumProcessor: only meat/wood/mine thing ids count
		if len(ch.Conditions) > 0 {
			c := ch.Conditions[0]
			if c == 5 || c == 4 || c == 6 {
				task.Process += ch.TargetNum
				taskCheckFinish(task, cfg.TaskTargetNum)
				return true
			}
		}
		return false
	case TaskLoginFirstEveryday, TaskLogin, TaskCampSetup, TaskCampTime, TaskRecruitRefresh, TaskRecruitNum,
		TaskHeroUpLevel, TaskTrainingCampUpLevel, TaskTreasureBoxOpen, TaskTowerChallengeNum, TaskSalvageEquip,
		TaskExchangeShop, TaskAccumulateRecharge, TaskShare, TaskWatchAdv:
		// SimpleCountNumProcessor
		task.Process += ch.TargetNum
		taskCheckFinish(task, cfg.TaskTargetNum)
		return true
	case TaskFormationNum, TaskRoleLevel, TaskFightingNum:
		// SimpleChangeNumProcessor
		if ch.TargetNum > task.Process {
			task.Process = ch.TargetNum
			taskCheckFinish(task, cfg.TaskTargetNum)
			return true
		}
		return false
	case TaskTowerFloor:
		// ConditionChangeNumProcessor
		if len(ch.Conditions) > 0 && len(cfg.TaskParams) > 0 && int64(ch.Conditions[0]) == cfg.TaskParams[0] {
			if ch.TargetNum > task.Process {
				task.Process = ch.TargetNum
				taskCheckFinish(task, cfg.TaskTargetNum)
				return true
			}
		}
		return false
	case TaskHaveMine, TaskHaveMeat, TaskHaveWood:
		// HaveMineNumProcessor / HaveMeatNumProcessor / HaveWoodNumProcessor
		h, err := s.getHomeEntity(ctx, pid)
		if err != nil || h == nil {
			return false
		}
		switch cfg.TaskType {
		case TaskHaveMine:
			task.Process = h.Mine
		case TaskHaveMeat:
			task.Process = h.Meat
		case TaskHaveWood:
			task.Process = h.Wood
		}
		taskCheckFinish(task, cfg.TaskTargetNum)
		return true
	case TaskHeroReachLevel:
		// HeroReachLevelProcessor
		heroes, err := s.heroes.ListByPid(ctx, pid)
		if err != nil {
			return false
		}
		need := taskConfigParam(cfg, 0)
		var num int64
		for _, h := range heroes {
			if int64(h.Level) >= need {
				num++
			}
		}
		if num > task.Process {
			task.Process = num
			taskCheckFinish(task, cfg.TaskTargetNum)
			return true
		}
		return false
	case TaskTroopNum:
		// TroopNumProcessor
		troopNum := int64(s.formationLimit(ctx, pid))
		if troopNum > task.Process {
			task.Process = troopNum
			taskCheckFinish(task, cfg.TaskTargetNum)
			return true
		}
		return false
	case TaskWearEquip:
		// WearEquipProcessor: number of worn equips (wearing values > 0)
		wear, err := s.getEquipWearEntity(ctx, pid)
		if err != nil {
			return false
		}
		var count int64
		for _, equipID := range parseEquipWearing(wear.WearingJSON) {
			if equipID > 0 {
				count++
			}
		}
		if count > task.Process {
			task.Process = count
			taskCheckFinish(task, cfg.TaskTargetNum)
			return true
		}
		return false
	}
	return false
}

// applyTaskChanges ports AbstractTaskSystem.listen + getTasks for the
// MAINLINE task container: applies changes in memory to mp and returns the
// tasks that changed.
func (s *Service) applyTaskChanges(ctx context.Context, pid int64, mp *mainlinePlayerData, changes []taskChange) []*taskData {
	if mp == nil || len(changes) == 0 {
		return nil
	}
	type wrapper struct {
		task *taskData
		cfg  taskConfigView
	}
	byType := map[string][]*wrapper{}
	var tasks []*taskData
	if mp.curTask.ID > 0 {
		tasks = append(tasks, &mp.curTask)
	}
	pids := make([]int32, 0, len(mp.parallel))
	for id := range mp.parallel {
		pids = append(pids, id)
	}
	sort.Slice(pids, func(i, j int) bool { return pids[i] < pids[j] })
	for _, id := range pids {
		if t := mp.parallel[id]; t != nil {
			tasks = append(tasks, t)
		}
	}
	for _, t := range tasks {
		if t.Status == taskDone || t.Status == taskEmpty {
			continue
		}
		cfg := s.tables.MainlineTask.Get(t.ID)
		if cfg == nil {
			continue
		}
		for _, ch := range changes {
			if cfg.TaskType == ch.Type {
				byType[ch.Type] = append(byType[ch.Type], &wrapper{task: t, cfg: mainlineTaskView(cfg)})
				break
			}
		}
	}
	var changed []*taskData
	for _, ch := range changes {
		wrappers := byType[ch.Type]
		for _, w := range wrappers {
			if s.taskProcessorHandle(ctx, pid, w.task, ch, w.cfg) {
				changed = append(changed, w.task)
			}
		}
	}
	return changed
}

// saveTaskFields serializes mp's task fields back into the row.
func saveTaskFields(mp *mainlinePlayerData) {
	mp.row.TaskJSON = encodeJSON(mp.curTask, `{"id":0,"process":0,"status":0}`)
	if mp.parallel == nil {
		mp.parallel = map[int32]*taskData{}
	}
	mp.row.ParallelTasksJSON = encodeJSON(mp.parallel, "{}")
	mp.row.FinishTasksJSON = encodeJSON(sortedIDs(mp.finish), "[]")
}

// persistTaskChanges ports PlayerTaskSystem.onChangeTask: save the entity, push
// PlayerTaskChangeMessage(1300001).
func (s *Service) persistTaskChanges(ctx context.Context, pid int64, mp *mainlinePlayerData, changed []*taskData) {
	if msg := s.persistTaskChangesMsg(ctx, pid, mp, changed); msg != nil {
		s.pushToPlayer(pid, msg)
	}
}

// persistTaskChangesMsg saves the mainline task changes and returns the
// PlayerTaskChangeMessage to push (nil when nothing changed or the save failed).
func (s *Service) persistTaskChangesMsg(ctx context.Context, pid int64, mp *mainlinePlayerData, changed []*taskData) *pb.PlayerTaskChangeMessage {
	if len(changed) == 0 {
		return nil
	}
	saveTaskFields(mp)
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		slog.Error("save mainline player task changes failed", "playerID", pid, "err", err)
		return nil
	}
	msg := &pb.PlayerTaskChangeMessage{}
	msg.TaskSystemType = taskSystemMainline
	for _, t := range changed {
		msg.Tasks = append(msg.Tasks, buildPbTask(*t))
	}
	return msg
}

// emitTaskChanges loads every task container (MAINLINE, DAILY_TASK,
// WEEKLY_TASK — Java AbstractTaskSystem.listen subscribes to ITaskEvent for
// each task system) and applies an event's task changes. The pushes are sent
// to the online session.
func (s *Service) emitTaskChanges(ctx context.Context, pid int64, changes []taskChange) {
	if len(changes) == 0 {
		return
	}
	for _, msg := range s.collectTaskChangeMessages(ctx, pid, changes) {
		s.pushToPlayer(pid, msg)
	}
}

// emitTaskChangesOnPlayer applies an event's task changes to an already-loaded
// mainline player (so the caller's other in-memory changes are saved together),
// then applies them to the daily/weekly containers.
func (s *Service) emitTaskChangesOnPlayer(ctx context.Context, pid int64, mp *mainlinePlayerData, changes []taskChange) {
	changed := s.applyTaskChanges(ctx, pid, mp, changes)
	s.persistTaskChanges(ctx, pid, mp, changed)
	if msg := s.applyDailyTaskChanges(ctx, pid, changes); msg != nil {
		s.pushToPlayer(pid, msg)
	}
	if msg := s.applyWeeklyTaskChanges(ctx, pid, changes); msg != nil {
		s.pushToPlayer(pid, msg)
	}
	s.applyAchievementTaskChanges(ctx, pid, changes)
	for _, msg := range s.applyZhanLingGoalTaskChanges(ctx, pid, changes) {
		s.pushToPlayer(pid, msg)
	}
	for _, msg := range s.applyQiRiMuBiaoTaskChanges(ctx, pid, changes) {
		s.pushToPlayer(pid, msg)
	}
	for _, msg := range s.applyHuoDongMuBiaoTaskChanges(ctx, pid, changes) {
		s.pushToPlayer(pid, msg)
	}
}

// collectTaskChangeMessages applies changes to the MAINLINE, DAILY_TASK,
// WEEKLY_TASK and ACHIEVEMENT containers (in that order) and returns the
// PlayerTaskChangeMessage pushes without sending them. The achievement system
// pushes nothing; its updates are persisted directly.
func (s *Service) collectTaskChangeMessages(ctx context.Context, pid int64, changes []taskChange) []proto.Message {
	var out []proto.Message
	if mp, err := s.loadMainlinePlayer(ctx, pid); err != nil {
		slog.Error("load mainline player for task event failed", "playerID", pid, "err", err)
	} else {
		changed := s.applyTaskChanges(ctx, pid, mp, changes)
		if msg := s.persistTaskChangesMsg(ctx, pid, mp, changed); msg != nil {
			out = append(out, msg)
		}
	}
	if msg := s.applyDailyTaskChanges(ctx, pid, changes); msg != nil {
		out = append(out, msg)
	}
	if msg := s.applyWeeklyTaskChanges(ctx, pid, changes); msg != nil {
		out = append(out, msg)
	}
	s.applyAchievementTaskChanges(ctx, pid, changes)
	out = append(out, s.applyZhanLingGoalTaskChanges(ctx, pid, changes)...)
	out = append(out, s.applyQiRiMuBiaoTaskChanges(ctx, pid, changes)...)
	out = append(out, s.applyHuoDongMuBiaoTaskChanges(ctx, pid, changes)...)
	return out
}

// reloadTaskFields refreshes mp's task data from the DB (Go holds copies where
// Java shares one JVM-cached entity).
func (s *Service) reloadTaskFields(ctx context.Context, mp *mainlinePlayerData) {
	fresh, err := s.mainlinePlayers.Get(ctx, mp.row.Pid)
	if err != nil || fresh == nil {
		return
	}
	mp.row.TaskJSON = fresh.TaskJSON
	mp.row.ParallelTasksJSON = fresh.ParallelTasksJSON
	mp.row.FinishTasksJSON = fresh.FinishTasksJSON
	mp.curTask = parseTask(jsonOr(fresh.TaskJSON, `{"id":0,"process":0,"status":0}`))
	mp.parallel = parseTaskMap(jsonOr(fresh.ParallelTasksJSON, "{}"))
	mp.finish = map[int32]bool{}
	for _, id := range parseInt32List(jsonOr(fresh.FinishTasksJSON, "[]")) {
		mp.finish[id] = true
	}
}

// checkMainlineTask ports MainlineTaskSystem.check: re-evaluates the special
// HAVE_MINE / HAVE_MEAT / HAVE_WOOD tasks (in memory only, no push).
func (s *Service) checkMainlineTask(ctx context.Context, pid int64, task *taskData) {
	if task.Status == taskDone || task.Status == taskEmpty {
		return
	}
	cfg := s.tables.MainlineTask.Get(task.ID)
	if cfg == nil {
		return
	}
	if cfg.TaskType != TaskHaveMine && cfg.TaskType != TaskHaveMeat && cfg.TaskType != TaskHaveWood {
		return
	}
	s.taskProcessorHandle(ctx, pid, task, taskChangeZero(cfg.TaskType), mainlineTaskView(cfg))
}
