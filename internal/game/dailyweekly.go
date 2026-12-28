package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// DailyWeeklyEnum values (module.dailyWeekly.constant.DailyWeeklyEnum).
const (
	dailyWeeklyDaily  int32 = 1
	dailyWeeklyWeekly int32 = 2
)

// ---------- task list JSON ----------

// parseTaskList decodes the JSON list of Task{id,process,status} stored in
// daily_task.daily_tasks / weekly_task.weekly_tasks.
func parseTaskList(raw string) []taskData {
	if raw == "" {
		return []taskData{}
	}
	var out []taskData
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []taskData{}
	}
	if out == nil {
		return []taskData{}
	}
	return out
}

// ---------- time helpers (TimeSetting / DateTimeUtil) ----------

// theDayOTime ports TimeSetting.theDayOTime: 05:00 of the game day of t (times
// before 05:00 belong to the previous day).
func theDayOTime(t time.Time) time.Time {
	loc := t.Location()
	y, m, d := t.Date()
	five := time.Date(y, m, d, dayResetHour, 0, 0, 0, loc)
	if t.Before(five) {
		five = five.Add(-24 * time.Hour)
	}
	return five
}

// sameGameDay ports PlayerHandler.login's
// LocalDateTimeUtil.isSameDay(timeSetting.theDayOTime(lastLogin), now): the
// date of the 05:00-labelled game day of lastLogin compared with the raw local
// date of now (note: Java compares against LocalDateTimeUtil.now(), not
// theDayOTime(now)).
func sameGameDay(lastLogin, now time.Time) bool {
	ld := theDayOTime(lastLogin)
	ly, lm, lday := ld.Date()
	ny, nm, nday := now.Date()
	return ly == ny && lm == nm && lday == nday
}

// nextWeekMondayOTime ports TimeSetting.nextWeekMondayOTime
// (DateTimeUtil.nextWeekMondayZeroMillis + 05:00). It reproduces Java
// Calendar's WEEK_OF_YEAR resolution (firstDayOfWeek=Sunday,
// minimalDaysInFirstWeek=1, calendar YEAR = Year(now)):
//   - thisWeek = cal.get(WEEK_OF_YEAR): the Sunday-start week containing now
//     counted from the week containing Jan 1 of Year(now); days of the last
//     week of December that already belong to week 1 of the next year report
//     WEEK_OF_YEAR=1 while YEAR stays Year(now);
//   - cal.set(WEEK_OF_YEAR, thisWeek) + cal.set(DAY_OF_WEEK, MONDAY) resolves
//     inside Year(now), so for that boundary week "this week Monday" lands in
//     January of Year(now) and nextWeekMondayOTime is a past date.
//
// Example (Java-verified): 2026-12-27/28 -> 2026-01-05 05:00:00, because
// Dec 27-31 2026 belong to week 1 of 2027 while the Calendar year is 2026.
func nextWeekMondayOTime(now time.Time) time.Time {
	loc := now.Location()
	now = now.In(loc)
	y := now.Year()
	// Sunday on/before Jan 1 of y (start of week 1 of y with minDays=1).
	jan1 := time.Date(y, 1, 1, 0, 0, 0, 0, loc)
	week1Start := jan1.AddDate(0, 0, -int(jan1.Weekday()))
	var monday time.Time
	// Sunday-start week containing Jan 1 of y+1.
	nextJan1 := time.Date(y+1, 1, 1, 0, 0, 0, 0, loc)
	nextWeek1Start := nextJan1.AddDate(0, 0, -int(nextJan1.Weekday()))
	if !now.Before(nextWeek1Start) {
		// WEEK_OF_YEAR=1 with YEAR=y -> Monday of week 1 of y.
		monday = week1Start.AddDate(0, 0, 1)
	} else {
		ny, nm, nd := now.Date()
		zero := time.Date(ny, nm, nd, 0, 0, 0, 0, loc)
		sundayStart := zero.AddDate(0, 0, -int(zero.Weekday()))
		monday = sundayStart.AddDate(0, 0, 1)
	}
	return monday.AddDate(0, 0, 7).Add(time.Duration(dayResetHour) * time.Hour)
}

// ---------- entity access (PlayerOneToOneResetableService) ----------

func (s *Service) dailyWeeklyTaskConfigs(typ int32) ([]*design.DailyWeeklyTaskRow, error) {
	cfgs := s.tables.DailyWeeklyTask.Collector(typ)
	if cfgs == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	return cfgs, nil
}

func newTaskList(cfgs []*design.DailyWeeklyTaskRow) []taskData {
	tasks := make([]taskData, 0, len(cfgs))
	for _, c := range cfgs {
		tasks = append(tasks, taskData{ID: c.ID})
	}
	return tasks
}

// getDailyTaskEntity ports DailyTaskService.getEntity
// (PlayerOneToOneResetableService.getEntity): create the row when missing
// (createWhenNull: daily_time=now, tasks from DailyWeeklyTask type 1), then
// run doDailyReset when now > daily_time (advance to nextDayOTime, clear
// day_points/day_point_reward and rebuild the task list). Like login_sign, a
// freshly inserted row holds the in-memory now with sub-second precision, so
// the reset immediately advances daily_time to the next 05:00.
func (s *Service) getDailyTaskEntity(ctx context.Context, pid int64) (*store.DailyTask, []taskData, error) {
	row, err := s.dailyTasks.Get(ctx, pid)
	if err != nil {
		return nil, nil, err
	}
	now := time.Now()
	if row == nil {
		cfgs, err := s.dailyWeeklyTaskConfigs(dailyWeeklyDaily)
		if err != nil {
			return nil, nil, err
		}
		row = &store.DailyTask{
			Pid:                pid,
			DayPointRewardJSON: "[]",
			DailyTasksJSON:     encodeJSON(newTaskList(cfgs), "[]"),
			DailyTime:          now,
		}
		if err := s.dailyTasks.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, nil, err
			}
			if row, err = s.dailyTasks.Get(ctx, pid); err != nil {
				return nil, nil, err
			}
			if row == nil {
				return nil, nil, fmt.Errorf("daily_task row missing after duplicate insert")
			}
		}
	}
	tasks := parseTaskList(row.DailyTasksJSON)
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		cfgs, err := s.dailyWeeklyTaskConfigs(dailyWeeklyDaily)
		if err != nil {
			return nil, nil, err
		}
		row.DayPoints = 0
		row.DayPointRewardJSON = "[]"
		tasks = newTaskList(cfgs)
		row.DailyTasksJSON = encodeJSON(tasks, "[]")
		row.DailyTime = nextDayOTime(resetNow)
		if err := s.dailyTasks.Update(ctx, row); err != nil {
			return nil, nil, err
		}
	}
	return row, tasks, nil
}

// getWeeklyTaskEntity ports WeeklyTaskService.getEntity
// (PlayerOneToOneResetableService.getEntity): create the row when missing
// (createWhenNull: weekly_time=now, tasks from DailyWeeklyTask type 2), then
// run doWeeklyReset when now > weekly_time (advance to nextWeekMondayOTime,
// clear week_points/week_point_reward and rebuild the task list).
//
// NOTE: nextWeekMondayOTime reproduces the Java Calendar boundary quirk, so
// during the last Sunday-start week of December weekly_time can be a past
// date (see nextWeekMondayOTime) and every getEntity resets — exactly like
// the Java server.
func (s *Service) getWeeklyTaskEntity(ctx context.Context, pid int64) (*store.WeeklyTask, []taskData, error) {
	row, err := s.weeklyTasks.Get(ctx, pid)
	if err != nil {
		return nil, nil, err
	}
	now := time.Now()
	if row == nil {
		cfgs, err := s.dailyWeeklyTaskConfigs(dailyWeeklyWeekly)
		if err != nil {
			return nil, nil, err
		}
		row = &store.WeeklyTask{
			Pid:                 pid,
			WeekPointRewardJSON: "[]",
			WeeklyTasksJSON:     encodeJSON(newTaskList(cfgs), "[]"),
			WeeklyTime:          now,
		}
		if err := s.weeklyTasks.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, nil, err
			}
			if row, err = s.weeklyTasks.Get(ctx, pid); err != nil {
				return nil, nil, err
			}
			if row == nil {
				return nil, nil, fmt.Errorf("weekly_task row missing after duplicate insert")
			}
		}
	}
	tasks := parseTaskList(row.WeeklyTasksJSON)
	resetNow := time.Now()
	if resetNow.After(row.WeeklyTime) {
		cfgs, err := s.dailyWeeklyTaskConfigs(dailyWeeklyWeekly)
		if err != nil {
			return nil, nil, err
		}
		row.WeekPoints = 0
		row.WeekPointRewardJSON = "[]"
		tasks = newTaskList(cfgs)
		row.WeeklyTasksJSON = encodeJSON(tasks, "[]")
		row.WeeklyTime = nextWeekMondayOTime(resetNow)
		if err := s.weeklyTasks.Update(ctx, row); err != nil {
			return nil, nil, err
		}
	}
	return row, tasks, nil
}

// ---------- task systems (DailyTaskSystem / WeeklyTaskSystem) ----------

// applyContainerTaskChanges ports AbstractTaskSystem.listen + getTasks for a
// list of tasks whose configs live in DailyWeeklyTask.csv: for each change,
// every unfinished task whose config identity (taskType) matches is handled by
// the shared task processors. It returns the changed tasks in Java order
// (duplicates possible when several changes hit the same task, as in Java).
func (s *Service) applyContainerTaskChanges(ctx context.Context, pid int64, tasks []taskData, changes []taskChange) []*taskData {
	type wrapper struct {
		idx int
		cfg taskConfigView
	}
	byType := map[string][]wrapper{}
	for i := range tasks {
		t := &tasks[i]
		if t.Status == taskDone || t.Status == taskEmpty {
			continue
		}
		cfg := s.tables.DailyWeeklyTask.Get(t.ID)
		if cfg == nil {
			slog.Error("daily weekly task config not found", "playerID", pid, "taskID", t.ID)
			continue
		}
		for _, ch := range changes {
			if cfg.TaskType == ch.Type {
				byType[ch.Type] = append(byType[ch.Type], wrapper{idx: i, cfg: dailyWeeklyTaskView(cfg)})
				break
			}
		}
	}
	var changed []*taskData
	for _, ch := range changes {
		for _, w := range byType[ch.Type] {
			if s.taskProcessorHandle(ctx, pid, &tasks[w.idx], ch, w.cfg) {
				changed = append(changed, &tasks[w.idx])
			}
		}
	}
	return changed
}

// applyDailyTaskChanges applies an event's changes to the DAILY_TASK
// container, saves the row and returns the PlayerTaskChangeMessage (or nil
// when no task changed).
func (s *Service) applyDailyTaskChanges(ctx context.Context, pid int64, changes []taskChange) *pb.PlayerTaskChangeMessage {
	if len(changes) == 0 {
		return nil
	}
	row, tasks, err := s.getDailyTaskEntity(ctx, pid)
	if err != nil {
		slog.Error("load daily task for task event failed", "playerID", pid, "err", err)
		return nil
	}
	changed := s.applyContainerTaskChanges(ctx, pid, tasks, changes)
	if len(changed) == 0 {
		return nil
	}
	row.DailyTasksJSON = encodeJSON(tasks, "[]")
	if err := s.dailyTasks.Update(ctx, row); err != nil {
		slog.Error("save daily task changes failed", "playerID", pid, "err", err)
		return nil
	}
	msg := &pb.PlayerTaskChangeMessage{TaskSystemType: taskSystemDaily}
	for _, t := range changed {
		msg.Tasks = append(msg.Tasks, buildPbTask(*t))
	}
	return msg
}

// applyWeeklyTaskChanges applies an event's changes to the WEEKLY_TASK
// container, saves the row and returns the PlayerTaskChangeMessage (or nil
// when no task changed).
func (s *Service) applyWeeklyTaskChanges(ctx context.Context, pid int64, changes []taskChange) *pb.PlayerTaskChangeMessage {
	if len(changes) == 0 {
		return nil
	}
	row, tasks, err := s.getWeeklyTaskEntity(ctx, pid)
	if err != nil {
		slog.Error("load weekly task for task event failed", "playerID", pid, "err", err)
		return nil
	}
	changed := s.applyContainerTaskChanges(ctx, pid, tasks, changes)
	if len(changed) == 0 {
		return nil
	}
	row.WeeklyTasksJSON = encodeJSON(tasks, "[]")
	if err := s.weeklyTasks.Update(ctx, row); err != nil {
		slog.Error("save weekly task changes failed", "playerID", pid, "err", err)
		return nil
	}
	msg := &pb.PlayerTaskChangeMessage{TaskSystemType: taskSystemWeekly}
	for _, t := range changed {
		msg.Tasks = append(msg.Tasks, buildPbTask(*t))
	}
	return msg
}

// ---------- DayPointStorer / WeekPointStorer (ItemType kinds 11 / 12) ----------

// dayPointStorer ports DayPointStorer (ItemType.DAY_POINT, thing id 101):
// adds to daily_task.day_points. Java also calls ZhanLingExpService.addExp
// (战令 module not migrated) and NumberThingStorer writes
// x1_4_log.day_point_log_YYYYMM (numeric resource log tables not migrated).
type dayPointStorer struct{}

func (dayPointStorer) kind() int32     { return design.ItemKindDayPoint }
func (dayPointStorer) lackCode() int32 { return bizerr.RequestFailed }
func (dayPointStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	row, _, err := s.getDailyTaskEntity(ctx, pid)
	if err != nil || row == nil {
		return 0, err
	}
	return row.DayPoints, nil
}
func (dayPointStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row, _, err := s.getDailyTaskEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	row.DayPoints += total
	if err := s.dailyTasks.Update(ctx, row); err != nil {
		return nil, err
	}
	// Java DayPointStorer.doAdd: zhanLingExpService.addExp(entityId, total)
	s.addZhanLingExp(ctx, pid, total)
	return detailsFromItems(items), nil
}
func (dayPointStorer) doCost(_ context.Context, _ *Service, _ int64, _ []design.Item) ([]thingDetail, error) {
	// Java: throw new UnsupportedOperationException("day point 日常活跃度 can't cost")
	return nil, fmt.Errorf("day point 日常活跃度 can't cost")
}

// weekPointStorer ports WeekPointStorer (ItemType.WEEK_POINT, thing id 102):
// adds to weekly_task.week_points. Same omissions as dayPointStorer
// (ZhanLingExpService.addExp, x1_4_log.week_point_log_YYYYMM).
type weekPointStorer struct{}

func (weekPointStorer) kind() int32     { return design.ItemKindWeekPoint }
func (weekPointStorer) lackCode() int32 { return bizerr.RequestFailed }
func (weekPointStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	row, _, err := s.getWeeklyTaskEntity(ctx, pid)
	if err != nil || row == nil {
		return 0, err
	}
	return row.WeekPoints, nil
}
func (weekPointStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row, _, err := s.getWeeklyTaskEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	row.WeekPoints += total
	if err := s.weeklyTasks.Update(ctx, row); err != nil {
		return nil, err
	}
	// Java WeekPointStorer.doAdd: zhanLingExpService.addExp(entityId, total)
	s.addZhanLingExp(ctx, pid, total)
	return detailsFromItems(items), nil
}
func (weekPointStorer) doCost(_ context.Context, _ *Service, _ int64, _ []design.Item) ([]thingDetail, error) {
	// Java: throw new UnsupportedOperationException("week point 周常活跃度 can't cost")
	return nil, fmt.Errorf("week point 周常活跃度 can't cost")
}

// ---------- DailyWeeklyHandler ----------

// PushDailyWeekly ports DailyWeeklyHandler.pushInfo (DETAIL priority):
// DailyWeeklyInfoResponse(1400001).
func (s *Service) PushDailyWeekly(ctx context.Context, playerID int64) (proto.Message, error) {
	day, dayTasks, err := s.getDailyTaskEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	week, weekTasks, err := s.getWeeklyTaskEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.DailyWeeklyInfoResponse{
		DayPoints:       int32(day.DayPoints),
		WeekPoints:      int32(week.WeekPoints),
		DayPointReward:  parseInt32List(jsonOr(day.DayPointRewardJSON, "[]")),
		WeekPointReward: parseInt32List(jsonOr(week.WeekPointRewardJSON, "[]")),
		DailyResetTime:  day.DailyTime.UnixMilli(),
		WeeklyResetTime: week.WeeklyTime.UnixMilli(),
	}
	for _, t := range dayTasks {
		resp.DailyTasks = append(resp.DailyTasks, buildPbTask(t))
	}
	for _, t := range weekTasks {
		resp.WeeklyTasks = append(resp.WeeklyTasks, buildPbTask(t))
	}
	return resp, nil
}

// DailyWeeklyReward ports DailyWeeklyHandler.dailyWeeklyReward: grants every
// DONE task reward of the chosen type (type == 1 daily, anything else weekly),
// marks those tasks EMPTY (claimed) and returns the updated tasks + points.
// The points in the response are read after the reward add because DAY_POINT /
// WEEK_POINT reward items go through their storers and increase the counters
// (Java shares the cached entity with the storer).
func (s *Service) DailyWeeklyReward(ctx context.Context, pid int64, typ int32) (*pb.DailyWeeklyRewardResponse, error) {
	if typ == dailyWeeklyDaily {
		return s.dailyWeeklyRewardDaily(ctx, pid)
	}
	return s.dailyWeeklyRewardWeekly(ctx, pid)
}

func (s *Service) dailyWeeklyRewardDaily(ctx context.Context, pid int64) (*pb.DailyWeeklyRewardResponse, error) {
	row, tasks, err := s.getDailyTaskEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var rewardList []design.Item
	resp := &pb.DailyWeeklyRewardResponse{Type: dailyWeeklyDaily}
	for i := range tasks {
		t := &tasks[i]
		if t.Status != taskDone {
			continue
		}
		cfg := s.tables.DailyWeeklyTask.Get(t.ID)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		rewardList = append(rewardList, cfg.RewardPoints...)
		t.Status = taskEmpty
		resp.Tasks = append(resp.Tasks, buildPbTask(*t))
	}
	row.DailyTasksJSON = encodeJSON(tasks, "[]")
	if err := s.dailyTasks.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseDailyWeeklyTask, ""); err != nil {
		return nil, err
	}
	resp.Points = int32(row.DayPoints)
	if fresh, err := s.dailyTasks.Get(ctx, pid); err == nil && fresh != nil {
		resp.Points = int32(fresh.DayPoints)
	}
	return resp, nil
}

func (s *Service) dailyWeeklyRewardWeekly(ctx context.Context, pid int64) (*pb.DailyWeeklyRewardResponse, error) {
	row, tasks, err := s.getWeeklyTaskEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var rewardList []design.Item
	resp := &pb.DailyWeeklyRewardResponse{Type: dailyWeeklyWeekly}
	for i := range tasks {
		t := &tasks[i]
		if t.Status != taskDone {
			continue
		}
		cfg := s.tables.DailyWeeklyTask.Get(t.ID)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		rewardList = append(rewardList, cfg.RewardPoints...)
		t.Status = taskEmpty
		resp.Tasks = append(resp.Tasks, buildPbTask(*t))
	}
	row.WeeklyTasksJSON = encodeJSON(tasks, "[]")
	if err := s.weeklyTasks.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseDailyWeeklyTask, ""); err != nil {
		return nil, err
	}
	resp.Points = int32(row.WeekPoints)
	if fresh, err := s.weeklyTasks.Get(ctx, pid); err == nil && fresh != nil {
		resp.Points = int32(fresh.WeekPoints)
	}
	return resp, nil
}

// DailyWeeklyBox ports DailyWeeklyHandler.dailyWeeklyBox: claims every unclaimed
// activity gift box of the chosen type (type == 1 daily, anything else weekly)
// whose points requirement is met, up to the first unreachable box in file
// order, adds the rewards with GameCause.DAILY_WEEKLY_ACTIVE_BOX_REWARD
// (NoticeNormal) and returns the claimed box rewardNums.
func (s *Service) DailyWeeklyBox(ctx context.Context, pid int64, typ int32) (*pb.DailyWeeklyBoxResponse, error) {
	if typ == dailyWeeklyDaily {
		return s.dailyWeeklyBoxDaily(ctx, pid)
	}
	return s.dailyWeeklyBoxWeekly(ctx, pid)
}

func (s *Service) dailyWeeklyBoxDaily(ctx context.Context, pid int64) (*pb.DailyWeeklyBoxResponse, error) {
	row, _, err := s.getDailyTaskEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	rewards := parseInt32List(jsonOr(row.DayPointRewardJSON, "[]"))
	points := row.DayPoints
	resp := &pb.DailyWeeklyBoxResponse{Type: dailyWeeklyDaily}
	boxCfgs := s.tables.DailyWeeklyGiftBox.Collector(dailyWeeklyDaily)
	if boxCfgs == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var rewardList []design.Item
	for _, cfg := range boxCfgs {
		if int64(cfg.Points) > points {
			break
		}
		if containsInt32(rewards, cfg.RewardNum) {
			continue
		}
		rewardList = append(rewardList, cfg.Rewards...)
		rewards = append(rewards, cfg.RewardNum)
		resp.BoxNums = append(resp.BoxNums, cfg.RewardNum)
	}
	row.DayPointRewardJSON = encodeJSON(rewards, "[]")
	if err := s.dailyTasks.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseDailyWeeklyActiveBoxReward, ""); err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) dailyWeeklyBoxWeekly(ctx context.Context, pid int64) (*pb.DailyWeeklyBoxResponse, error) {
	row, _, err := s.getWeeklyTaskEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	rewards := parseInt32List(jsonOr(row.WeekPointRewardJSON, "[]"))
	points := row.WeekPoints
	resp := &pb.DailyWeeklyBoxResponse{Type: dailyWeeklyWeekly}
	boxCfgs := s.tables.DailyWeeklyGiftBox.Collector(dailyWeeklyWeekly)
	if boxCfgs == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var rewardList []design.Item
	for _, cfg := range boxCfgs {
		if int64(cfg.Points) > points {
			break
		}
		if containsInt32(rewards, cfg.RewardNum) {
			continue
		}
		rewardList = append(rewardList, cfg.Rewards...)
		rewards = append(rewards, cfg.RewardNum)
		resp.BoxNums = append(resp.BoxNums, cfg.RewardNum)
	}
	row.WeekPointRewardJSON = encodeJSON(rewards, "[]")
	if err := s.weeklyTasks.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseDailyWeeklyActiveBoxReward, ""); err != nil {
		return nil, err
	}
	return resp, nil
}
