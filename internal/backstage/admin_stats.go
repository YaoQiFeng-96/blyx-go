package backstage

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	millisPerSecond = int64(1000)
	millisPerMinute = int64(60 * 1000)
	millisPerHour   = int64(60 * 60 * 1000)
	millisPerDay    = int64(24 * 60 * 60 * 1000)
)

func registerAdminStats(s *Server) {
	// ConsumeController
	s.registerAdminRoute("/consume/data.auth", "ConsumeController", s.handleConsumeData)

	// PlayerRemainController
	s.registerAdminRoute("/playerRemain/data.auth", "PlayerRemainController", s.handlePlayerRemainData)
	s.registerAdminRoute("/playerRemain/manual.auth", "PlayerRemainController", s.handlePlayerRemainManual)

	// PlayerPayRemainController
	s.registerAdminRoute("/playerPayRemain/data.auth", "PlayerPayRemainController", s.handlePlayerPayRemainData)
	s.registerAdminRoute("/playerPayRemain/manual.auth", "PlayerPayRemainController", s.handlePlayerPayRemainManual)

	// PlayerLTVController
	s.registerAdminRoute("/playerLtv/data.auth", "PlayerLTVController", s.handlePlayerLTVData)
	s.registerAdminRoute("/playerLtv/manual.auth", "PlayerLTVController", s.handlePlayerLTVManual)

	// PlayerCurrOnlineController
	s.registerAdminRoute("/playerCurrOnline/data.auth", "PlayerCurrOnlineController", s.handlePlayerCurrOnlineData)
	s.registerAdminRoute("/playerCurrOnline/forbid.auth", "PlayerCurrOnlineController", s.handlePlayerCurrOnlineForbid)
	s.registerAdminRoute("/playerCurrOnline/forcedOffLine.auth", "PlayerCurrOnlineController", s.handlePlayerCurrOnlineForcedOffline)

	// PlayerOnlineLogController / PlayerTimeLogController / PlayerScatterLogController
	s.registerAdminRoute("/playerOnlineLog/data.auth", "PlayerOnlineLogController", s.handlePlayerOnlineLogData)
	s.registerAdminRoute("/playerTimeLog/data.auth", "PlayerTimeLogController", s.handlePlayerTimeLogData)
	s.registerAdminRoute("/playerScatterLog/data.auth", "PlayerScatterLogController", s.handlePlayerScatterLogData)

	// ServerResumeController
	s.registerAdminRoute("/serverResume/data.auth", "ServerResumeController", s.handleServerResumeData)
}

func msToLocal(ms int64) time.Time {
	return time.UnixMilli(ms).In(time.Local)
}

func formatMs(ms int64, layout string) string {
	return msToLocal(ms).Format(layout)
}

func todayZeroMillis(now time.Time) int64 {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local).UnixMilli()
}

func tomorrowZeroMillis(now time.Time) int64 {
	return todayZeroMillis(now.AddDate(0, 0, 1))
}

func monthZeroMillis(now time.Time) int64 {
	y, m, _ := now.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, time.Local).UnixMilli()
}

func nextMonthZeroMillis(now time.Time) int64 {
	y, m, _ := now.Date()
	return time.Date(y, m+1, 1, 0, 0, 0, 0, time.Local).UnixMilli()
}

// ---- ConsumeController ----

type consumeLogVoJSON struct {
	Index        int     `json:"index"`
	GameCause    int64   `json:"gameCause"`
	GameCauseTxt string  `json:"gameCauseTxt"`
	ResourceType string  `json:"resourceType"`
	ConsumeType  int     `json:"consumeType"`
	PlayerNum    int32   `json:"playerNum"`
	CountNum     int32   `json:"countNum"`
	Total        int64   `json:"total"`
	Avg          float32 `json:"avg"`
	Weight       float32 `json:"weight"`
}

func (s *Server) handleConsumeData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	serverUID := formInt(form, "serverUid")
	if serverUID <= 0 {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	startSec := formInt64(form, "startTime")
	startTime := startSec * millisPerSecond
	now := time.Now()
	if startTime <= 0 {
		startTime = monthZeroMillis(now)
	}
	startStr := formatMs(startTime, "2006-01-02")
	endSec := formInt64(form, "endTime")
	endTime := endSec * millisPerSecond
	if endTime <= 0 {
		endTime = nextMonthZeroMillis(now)
	}
	endStr := formatMs(endTime, "2006-01-02")

	resourceType := formInt(form, "resourceType")
	var base string
	switch resourceType {
	case 1:
		base = "gold_log"
	case 2:
		base = "diamond_log"
	case 4:
		base = "wood_log"
	case 5:
		base = "meat_log"
	case 6:
		base = "mine_log"
	default:
		return adminErr(tipsConsumeTypeNotFound, "未找到对应的资源日志")
	}
	consumeType := formInt(form, "consumeType")
	consume := consumeType == 1

	ldb, err := s.logDBFor(ctx, int32(serverUID))
	if err != nil {
		return adminInternal("consume.logdb", err)
	}
	tables := make([]string, 0)
	seen := map[string]bool{}
	for t := startTime; t <= endTime; t += 20 * millisPerDay {
		table := base + "_" + formatMs(t, "200601")
		if seen[table] {
			continue
		}
		ok, err := logTableExists(ctx, ldb, table)
		if err != nil {
			return adminInternal("consume.tablecheck", err)
		}
		if ok {
			seen[table] = true
			tables = append(tables, table)
		}
	}
	sort.Strings(tables)
	rows, err := queryConsumeUnionRows(ctx, ldb, tables, startStr, endStr, consume)
	if err != nil {
		return adminInternal("consume.query", err)
	}
	causes, err := listAllGameCauses(ctx, s.store.db)
	if err != nil {
		return adminInternal("consume.causes", err)
	}
	out := make([]consumeLogVoJSON, 0, len(rows))
	var allTotal int64
	for i, row := range rows {
		allTotal += row.Total
		out = append(out, consumeLogVoJSON{
			Index:        i + 1,
			GameCause:    row.GameCause,
			GameCauseTxt: causes[row.GameCause],
			ResourceType: strconv.Itoa(resourceType),
			ConsumeType:  consumeType,
			PlayerNum:    row.PlayerNum,
			CountNum:     row.CountNum,
			Total:        row.Total,
			Avg:          float32(row.Total) / float32(row.PlayerNum),
		})
	}
	if allTotal != 0 {
		for i := range out {
			out[i].Weight = float32(out[i].Total) / float32(allTotal)
		}
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- player remain / pay remain / ltv shared helpers ----

type remainVoJSON struct {
	ServerUID  int64  `json:"serverUid"`
	ServerID   int32  `json:"serverId"`
	ServerName string `json:"serverName"`
	BornDate   string `json:"bornDate"`
	DayBase    int32  `json:"dayBase"`
	Day0       int32  `json:"day0"`
	Day1       int32  `json:"day1"`
	Day2       int32  `json:"day2"`
	Day3       int32  `json:"day3"`
	Day4       int32  `json:"day4"`
	Day5       int32  `json:"day5"`
	Day6       int32  `json:"day6"`
	Day7       int32  `json:"day7"`
	Day8       int32  `json:"day8"`
	Day9       int32  `json:"day9"`
	Day10      int32  `json:"day10"`
	Day11      int32  `json:"day11"`
	Day12      int32  `json:"day12"`
	Day13      int32  `json:"day13"`
	Day14      int32  `json:"day14"`
	Day30      int32  `json:"day30"`
	Day60      int32  `json:"day60"`
	Day90      int32  `json:"day90"`
}

func setRemainDay(vo *remainVoJSON, dayCount, player int32) {
	switch dayCount {
	case 0:
		vo.Day0 = player
		vo.DayBase = player
	case 1:
		vo.Day1 = player
	case 2:
		vo.Day2 = player
	case 3:
		vo.Day3 = player
	case 4:
		vo.Day4 = player
	case 5:
		vo.Day5 = player
	case 6:
		vo.Day6 = player
	case 7:
		vo.Day7 = player
	case 8:
		vo.Day8 = player
	case 9:
		vo.Day9 = player
	case 10:
		vo.Day10 = player
	case 11:
		vo.Day11 = player
	case 12:
		vo.Day12 = player
	case 13:
		vo.Day13 = player
	case 14:
		vo.Day14 = player
	case 30:
		vo.Day30 = player
	case 60:
		vo.Day60 = player
	case 90:
		vo.Day90 = player
	}
}

func sortRemainVos(out []remainVoJSON) {
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ServerUID != out[j].ServerUID {
			return out[i].ServerUID > out[j].ServerUID
		}
		return out[i].BornDate > out[j].BornDate
	})
}

func remainQueryRange(form url.Values) (startBorn string, endBorn string, startTimeMs int64, ok bool) {
	now := time.Now()
	startTime := formInt64(form, "startTime") * millisPerSecond
	if startTime == 0 {
		startTime = monthZeroMillis(now)
	}
	startBorn = formatMs(startTime, "20060102")
	if end := formInt64(form, "endTime"); end > 0 {
		endBorn = formatMs(end*millisPerSecond, "20060102")
	}
	return startBorn, endBorn, startTime, true
}

func (s *Server) handlePlayerRemainData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	channelID, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	startBorn, endBorn, _, _ := remainQueryRange(form)
	rows, err := queryPlayerRemainRows(ctx, s.store.db, channelID, formInt64(form, "serverUid"), startBorn, endBorn)
	if err != nil {
		return adminInternal("playerRemain.query", err)
	}
	out := make([]remainVoJSON, 0)
	idx := map[string]int{}
	for _, row := range rows {
		sv, err := getServerByID(ctx, s.store.db, int32(row.ServerUID))
		if err != nil {
			return adminInternal("playerRemain.server", err)
		}
		key := strconv.FormatInt(row.ServerUID, 10) + "_" + row.Born
		pos, ok := idx[key]
		if !ok {
			vo := remainVoJSON{ServerUID: row.ServerUID, BornDate: row.Born}
			if sv != nil {
				vo.ServerID = sv.ServerID
				vo.ServerName = sv.Name
			}
			out = append(out, vo)
			pos = len(out) - 1
			idx[key] = pos
		}
		setRemainDay(&out[pos], row.DayCount, row.Player)
	}
	sortRemainVos(out)
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

func (s *Server) handlePlayerPayRemainData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	channelID, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	startBorn, endBorn, _, _ := remainQueryRange(form)
	rows, err := queryPlayerPayRemainRows(ctx, s.store.db, channelID, formInt64(form, "serverUid"), startBorn, endBorn)
	if err != nil {
		return adminInternal("playerPayRemain.query", err)
	}
	out := make([]remainVoJSON, 0)
	idx := map[string]int{}
	for _, row := range rows {
		sv, err := getServerByID(ctx, s.store.db, int32(row.ServerUID))
		if err != nil {
			return adminInternal("playerPayRemain.server", err)
		}
		key := strconv.FormatInt(row.ServerUID, 10) + "_" + row.Born
		pos, ok := idx[key]
		if !ok {
			vo := remainVoJSON{ServerUID: row.ServerUID, BornDate: row.Born}
			if sv != nil {
				vo.ServerID = sv.ServerID
				vo.ServerName = sv.Name
			}
			out = append(out, vo)
			pos = len(out) - 1
			idx[key] = pos
		}
		setRemainDay(&out[pos], row.DayCount, row.Player)
	}
	sortRemainVos(out)
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- count remain / pay remain / ltv ----

func (s *Server) countRemain(ctx context.Context, dateTimeMs int64) error {
	dateTimeMs -= millisPerDay
	logTable := "player_login_log_" + formatMs(dateTimeMs, "200601")
	currYMD := formatMs(dateTimeMs, "2006-01-02")
	nextYMD := formatMs(dateTimeMs+millisPerDay, "2006-01-02")
	slog.Info(fmt.Sprintf("开始%s的留存统计", currYMD))
	channels, err := listChannels(ctx, s.store.db)
	if err != nil {
		return err
	}
	for _, ch := range channels {
		relations, err := listChannelServersByChannel(ctx, s.store.db, ch.ID)
		if err != nil {
			return err
		}
		remainList := make([]*dbPlayerRemain, 0)
		for _, rel := range relations {
			sv, err := getServerByID(ctx, s.store.db, rel.ServerUID)
			if err != nil {
				return err
			}
			if sv == nil {
				slog.Error(fmt.Sprintf("进行渠道%d-%s下服务器%d的留存统计中，未找到对应服务器", ch.ID, ch.Name, rel.ServerUID))
				continue
			}
			slog.Info(fmt.Sprintf("进行渠道%d-%s下服务器%d-%s的留存统计", ch.ID, ch.Name, sv.ID, sv.Name))
			ldb, err := s.logDBFor(ctx, sv.ID)
			if err != nil || ldb == nil {
				slog.Error(fmt.Sprintf("进行渠道%d-%s下服务器%d的留存统计中，未定义数据库连接信息", ch.ID, ch.Name, rel.ServerUID))
				continue
			}
			rows, err := queryLoginRemainRows(ctx, ldb, logTable, ch.ID, currYMD, nextYMD)
			if err != nil {
				slog.Error("统计留存发生异常", "err", err)
				continue
			}
			for _, r := range rows {
				remainList = append(remainList, &dbPlayerRemain{
					ChannelID: ch.ID, ServerUID: int64(sv.ID), Born: r.BornDate, DayCount: r.DayCount, Player: r.PlayerCount,
				})
			}
		}
		if err := upsertPlayerRemainRows(ctx, s.store.db, remainList); err != nil {
			slog.Error("更新留存数据异常", "err", err)
		}
	}
	slog.Info(fmt.Sprintf("完成%s的留存统计", currYMD))
	return nil
}

func (s *Server) countPayRemain(ctx context.Context, dateTimeMs int64) error {
	dateTimeMs -= millisPerDay
	logTable := "player_login_log_" + formatMs(dateTimeMs, "200601")
	currYMD := formatMs(dateTimeMs, "2006-01-02")
	nextYMD := formatMs(dateTimeMs+millisPerDay, "2006-01-02")
	slog.Info(fmt.Sprintf("开始%s的付费留存统计", currYMD))
	channels, err := listChannels(ctx, s.store.db)
	if err != nil {
		return err
	}
	for _, ch := range channels {
		relations, err := listChannelServersByChannel(ctx, s.store.db, ch.ID)
		if err != nil {
			return err
		}
		payRemainList := make([]*dbPlayerPayRemain, 0)
		for _, rel := range relations {
			sv, err := getServerByID(ctx, s.store.db, rel.ServerUID)
			if err != nil {
				return err
			}
			if sv == nil {
				slog.Error(fmt.Sprintf("进行渠道%d-%s下服务器%d的付费留存统计中，未找到对应服务器", ch.ID, ch.Name, rel.ServerUID))
				continue
			}
			slog.Info(fmt.Sprintf("进行渠道%d-%s下服务器%d-%s的付费留存统计", ch.ID, ch.Name, sv.ID, sv.Name))
			ldb, err := s.logDBFor(ctx, sv.ID)
			if err != nil || ldb == nil {
				slog.Error(fmt.Sprintf("进行渠道%d-%s下服务器%d的付费留存统计中，未定义数据库连接信息", ch.ID, ch.Name, rel.ServerUID))
				continue
			}
			baseRows, err := queryBornPayCountRows(ctx, ldb, ch.ID, currYMD, nextYMD)
			if err != nil {
				slog.Error("统计付费留存发生异常", "err", err)
				continue
			}
			baseMap := map[string]int32{}
			for _, b := range baseRows {
				baseMap[b.BornDate] = b.PlayerCount
			}
			rows, err := queryPayRemainCountRows(ctx, ldb, logTable, ch.ID, currYMD, nextYMD)
			if err != nil {
				slog.Error(fmt.Sprintf("统计付费留存发生异常，%s", err.Error()))
				continue
			}
			for _, r := range rows {
				player := r.PlayerCount
				if r.DayCount == 0 {
					player = baseMap[r.BornDate]
				}
				payRemainList = append(payRemainList, &dbPlayerPayRemain{
					ChannelID: ch.ID, ServerUID: int64(sv.ID), Born: r.BornDate, DayCount: r.DayCount, Player: player,
				})
			}
		}
		if err := upsertPlayerPayRemainRows(ctx, s.store.db, payRemainList); err != nil {
			slog.Error("更新付费留存数据异常", "err", err)
		}
	}
	slog.Info(fmt.Sprintf("完成%s的付费留存统计", currYMD))
	return nil
}

func (s *Server) countLTVForServer(ctx context.Context, ch *dbChannel, serverUID int32, currYMD, nextYMD string) []*dbPlayerLTV {
	sv, err := getServerByID(ctx, s.store.db, serverUID)
	if err != nil {
		slog.Error("统计LTV查找服务器异常", "err", err)
		return nil
	}
	if sv == nil {
		slog.Error(fmt.Sprintf("进行渠道%d-%s下服务器%d的LTV统计中，未找到对应服务器", ch.ID, ch.Name, serverUID))
		return nil
	}
	slog.Info(fmt.Sprintf("进行渠道%d-%s下服务器%d-%s的LTV统计", ch.ID, ch.Name, sv.ID, sv.Name))
	ldb, err := s.logDBFor(ctx, sv.ID)
	if err != nil || ldb == nil {
		slog.Error(fmt.Sprintf("进行渠道%d-%s下服务器%d的LTV统计中，未定义数据库连接信息", ch.ID, ch.Name, serverUID))
		return nil
	}
	createMap, err := queryCreateCountRows(ctx, ldb, ch.ID, currYMD)
	if err != nil {
		slog.Error(fmt.Sprintf("统计付费留存发生异常，%s", err.Error()))
		return nil
	}
	rechargeRows, err := queryRechargeCountRows(ctx, ldb, ch.ID, currYMD, nextYMD)
	if err != nil {
		slog.Error(fmt.Sprintf("统计付费留存发生异常，%s", err.Error()))
		return nil
	}
	out := make([]*dbPlayerLTV, 0, len(rechargeRows)+1)
	keys := map[string]bool{}
	for _, r := range rechargeRows {
		out = append(out, &dbPlayerLTV{
			ChannelID: ch.ID, ServerUID: int64(sv.ID), Born: r.BornDate, DayCount: r.DayCount,
			Money: r.Money, PlayerCount: createMap[r.BornDate],
		})
		keys[fmt.Sprintf("%d_%s_%d", ch.ID, r.BornDate, r.DayCount)] = true
	}
	// currYMD is yyyy-MM-dd; convert to yyyyMMdd for the born key.
	bornDate := strings.ReplaceAll(currYMD, "-", "")
	currKey := fmt.Sprintf("%d_%s_0", ch.ID, bornDate)
	if !keys[currKey] {
		out = append(out, &dbPlayerLTV{
			ChannelID: ch.ID, ServerUID: int64(sv.ID), Born: bornDate, DayCount: 0,
			Money: 0, PlayerCount: createMap[bornDate],
		})
	}
	return out
}

func (s *Server) countLTV(ctx context.Context, dateTimeMs int64) error {
	dateTimeMs -= millisPerDay
	currYMD := formatMs(dateTimeMs, "2006-01-02")
	nextYMD := formatMs(dateTimeMs+millisPerDay, "2006-01-02")
	slog.Info(fmt.Sprintf("开始%s的LTV统计", currYMD))
	channels, err := listChannels(ctx, s.store.db)
	if err != nil {
		return err
	}
	for _, ch := range channels {
		relations, err := listChannelServersByChannel(ctx, s.store.db, ch.ID)
		if err != nil {
			return err
		}
		ltvList := make([]*dbPlayerLTV, 0)
		for _, rel := range relations {
			ltvList = append(ltvList, s.countLTVForServer(ctx, ch, rel.ServerUID, currYMD, nextYMD)...)
		}
		if err := upsertPlayerLTVRows(ctx, s.store.db, ltvList); err != nil {
			slog.Error("更新LTV数据异常", "err", err)
		}
	}
	slog.Info(fmt.Sprintf("完成%s的LTV统计", currYMD))
	return nil
}

func (s *Server) handlePlayerRemainManual(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	if err := s.countRemain(ctx, time.Now().UnixMilli()); err != nil {
		return adminInternal("playerRemain.manual", err)
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handlePlayerPayRemainManual(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	if err := s.countPayRemain(ctx, time.Now().UnixMilli()); err != nil {
		return adminInternal("playerPayRemain.manual", err)
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- PlayerLTV ----

type playerLtvVoJSON struct {
	ServerUID   int64  `json:"serverUid"`
	ServerID    int32  `json:"serverId"`
	ServerName  string `json:"serverName"`
	BornDate    string `json:"bornDate"`
	PlayerCount int32  `json:"playerCount"`
	Day0        int64  `json:"day0"`
	Day1        int64  `json:"day1"`
	Day2        int64  `json:"day2"`
	Day3        int64  `json:"day3"`
	Day4        int64  `json:"day4"`
	Day5        int64  `json:"day5"`
	Day6        int64  `json:"day6"`
	Day7        int64  `json:"day7"`
	Day8        int64  `json:"day8"`
	Day9        int64  `json:"day9"`
	Day10       int64  `json:"day10"`
	Day11       int64  `json:"day11"`
	Day12       int64  `json:"day12"`
	Day13       int64  `json:"day13"`
	Day14       int64  `json:"day14"`
	Day30       int64  `json:"day30"`
	Day60       int64  `json:"day60"`
	Day90       int64  `json:"day90"`
}

func addLTVMoney(vo *playerLtvVoJSON, dayCount int32, money int64) {
	if dayCount <= 0 {
		vo.Day0 += money
	}
	if dayCount <= 1 {
		vo.Day1 += money
	}
	if dayCount <= 2 {
		vo.Day2 += money
	}
	if dayCount <= 3 {
		vo.Day3 += money
	}
	if dayCount <= 4 {
		vo.Day4 += money
	}
	if dayCount <= 5 {
		vo.Day5 += money
	}
	if dayCount <= 6 {
		vo.Day6 += money
	}
	if dayCount <= 7 {
		vo.Day7 += money
	}
	if dayCount <= 8 {
		vo.Day8 += money
	}
	if dayCount <= 9 {
		vo.Day9 += money
	}
	if dayCount <= 10 {
		vo.Day10 += money
	}
	if dayCount <= 11 {
		vo.Day11 += money
	}
	if dayCount <= 12 {
		vo.Day12 += money
	}
	if dayCount <= 13 {
		vo.Day13 += money
	}
	if dayCount <= 14 {
		vo.Day14 += money
	}
	if dayCount <= 30 {
		vo.Day30 += money
	}
	if dayCount <= 60 {
		vo.Day60 += money
	}
	if dayCount <= 90 {
		vo.Day90 += money
	}
}

func (s *Server) handlePlayerLTVData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	channelID, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	now := time.Now()
	startTime := formInt64(form, "startTime") * millisPerSecond
	if startTime == 0 {
		startTime = monthZeroMillis(now)
	}
	startBorn := formatMs(startTime, "20060102")
	endBorn := ""
	if end := formInt64(form, "endTime") * millisPerSecond; end > 0 {
		endBorn = formatMs(end, "20060102")
	}
	rows, err := queryPlayerLTVRows(ctx, s.store.db, channelID, formInt64(form, "serverUid"), startBorn, endBorn)
	if err != nil {
		return adminInternal("playerLtv.query", err)
	}
	byServer := map[int64][]*dbPlayerLTV{}
	order := make([]int64, 0)
	for _, row := range rows {
		if _, ok := byServer[row.ServerUID]; !ok {
			order = append(order, row.ServerUID)
		}
		byServer[row.ServerUID] = append(byServer[row.ServerUID], row)
	}
	out := make([]playerLtvVoJSON, 0, len(order))
	for _, serverUID := range order {
		ltvList := byServer[serverUID]
		sort.SliceStable(ltvList, func(i, j int) bool {
			if ltvList[i].Born != ltvList[j].Born {
				return ltvList[i].Born < ltvList[j].Born
			}
			return ltvList[i].DayCount > ltvList[j].DayCount
		})
		vo := playerLtvVoJSON{ServerUID: serverUID}
		sv, err := getServerByID(ctx, s.store.db, int32(serverUID))
		if err != nil {
			return adminInternal("playerLtv.server", err)
		}
		if sv != nil {
			vo.ServerID = sv.ServerID
			vo.ServerName = sv.Name
		}
		for _, row := range ltvList {
			if row.PlayerCount > vo.PlayerCount {
				vo.BornDate = row.Born
				vo.PlayerCount = row.PlayerCount
			}
			addLTVMoney(&vo, row.DayCount, row.Money)
		}
		out = append(out, vo)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ServerUID != out[j].ServerUID {
			return out[i].ServerUID > out[j].ServerUID
		}
		return out[i].BornDate > out[j].BornDate
	})
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

func (s *Server) handlePlayerLTVManual(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	command := formString(form, "command")
	parts := strings.Split(command, "_")
	if len(parts) < 3 {
		return adminErr(100004, "(╯‵□′)╯︵┻━┻")
	}
	channelID, err1 := strconv.ParseInt(parts[0], 10, 64)
	serverUID, err2 := strconv.ParseInt(parts[1], 10, 64)
	dayBefore, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return adminErr(100004, "(╯‵□′)╯︵┻━┻")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	ch, err := getChannel(ctx, s.store.db, channelID)
	if err != nil || ch == nil {
		return adminErr(100004, "(╯‵□′)╯︵┻━┻")
	}
	now := time.Now()
	baseTime := now.AddDate(0, 0, -dayBefore)
	baseMs := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), baseTime.Hour(), baseTime.Minute(), baseTime.Second(), baseTime.Nanosecond(), time.Local).UnixMilli()
	result := make([]*dbPlayerLTV, 0)
	for i := 0; i < dayBefore; i++ {
		dateMs := baseMs + millisPerDay*int64(i)
		currYMD := formatMs(dateMs, "2006-01-02")
		nextYMD := formatMs(dateMs+millisPerDay, "2006-01-02")
		list := s.countLTVForServer(ctx, ch, int32(serverUID), currYMD, nextYMD)
		slog.Info(fmt.Sprintf("重算服务器%d时间%s的LTV数据", serverUID, currYMD))
		result = append(result, list...)
	}
	if err := upsertPlayerLTVRows(ctx, s.store.db, result); err != nil {
		return adminErr(100004, "(╯‵□′)╯︵┻━┻")
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- PlayerCurrOnline ----

type playerOnlineJSON struct {
	ID            int64  `json:"id"`
	Nick          string `json:"nick"`
	Level         int32  `json:"level"`
	Diamond       int64  `json:"diamond"`
	Gold          int64  `json:"gold"`
	LastLoginTime *int64 `json:"lastLoginTime"`
	DailyOnline   int32  `json:"dailyOnline"`
}

type gameOnlineData struct {
	ID            int64  `json:"id"`
	Nick          string `json:"nick"`
	Level         int32  `json:"level"`
	Diamond       int64  `json:"diamond"`
	Gold          int64  `json:"gold"`
	LastLoginTime string `json:"lastLoginTime"`
	DailyOnline   int32  `json:"dailyOnline"`
}

type gameOnlineTable struct {
	Datas []gameOnlineData `json:"datas"`
}

func (s *Server) handlePlayerCurrOnlineData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	serverUID := formInt64(form, "serverUid")
	sv, err := getServerByID(ctx, s.store.db, int32(serverUID))
	if err != nil {
		return adminInternal("playerCurrOnline.server", err)
	}
	out := make([]playerOnlineJSON, 0)
	if sv != nil {
		resp := x1FormPost(sv, "/playerApi/onlines", map[string]string{})
		if resp != nil && resp.Code == 0 {
			var table gameOnlineTable
			raw := strings.TrimSpace(resp.Data)
			if raw != "" && raw != "null" {
				if err := json.Unmarshal([]byte(raw), &table); err == nil {
					for _, d := range table.Datas {
						t, err := gsonParseTime(d.LastLoginTime)
						if err != nil {
							t = time.Now()
						}
						ms := t.UnixMilli()
						out = append(out, playerOnlineJSON{
							ID: d.ID, Nick: d.Nick, Level: d.Level, Diamond: d.Diamond, Gold: d.Gold,
							LastLoginTime: &ms, DailyOnline: d.DailyOnline,
						})
					}
				}
			}
		}
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

func (s *Server) handlePlayerCurrOnlineForbid(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	playerID := formInt64(form, "playerId")
	forbidEndTime := formInt64(form, "forbidEndTime")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("playerCurrOnline.forbid.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("playerCurrOnline.forbid.server", err)
	}
	if sv == nil {
		return adminInternal("playerCurrOnline.forbid.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	resp := x1FormPost(sv, "/playerApi/forbid", map[string]string{
		"playerId":      strconv.FormatInt(playerID, 10),
		"forbidEndTime": strconv.FormatInt(forbidEndTime, 10),
	})
	if resp == nil || resp.Code != 0 {
		return adminErr(tipsPlayerForbidFail, "玩家封号失败")
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handlePlayerCurrOnlineForcedOffline(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	playerID := formInt64(form, "playerId")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("playerCurrOnline.forcedOffline.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("playerCurrOnline.forcedOffline.server", err)
	}
	if sv == nil {
		return adminInternal("playerCurrOnline.forcedOffline.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	resp := x1FormPost(sv, "/playerApi/forcedOffline", map[string]string{"playerId": strconv.FormatInt(playerID, 10)})
	if resp == nil || resp.Code != 0 {
		return adminErr(tipsPlayerForcedOfflineFail, "玩家强制下线失败")
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- PlayerOnlineLog ----

type playerOnlineVoJSON struct {
	Period       int32  `json:"period"`
	PeriodText   string `json:"periodText"`
	OnlineNum    int32  `json:"onlineNum"`
	NewOnlineNum int32  `json:"newOnlineNum"`
}

func parseServerUIDList(form url.Values) []int32 {
	raw := formList(form, "serverUids")
	out := make([]int32, 0, len(raw))
	for _, s := range raw {
		if n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32); err == nil {
			out = append(out, int32(n))
		}
	}
	return out
}

func (s *Server) handlePlayerOnlineLogData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	now := time.Now()
	timeSec := formInt64(form, "time")
	ms := timeSec * millisPerSecond
	if ms <= 0 {
		ms = now.UnixMilli()
	}
	dateStr := formatMs(ms, "2006-01-02")
	agg := map[int32]*playerOnlineVoJSON{}
	for _, uid := range parseServerUIDList(form) {
		sv, err := getServerByID(ctx, s.store.db, uid)
		if err != nil {
			return adminInternal("playerOnlineLog.server", err)
		}
		if sv == nil {
			continue
		}
		ldb, err := s.logDBFor(ctx, uid)
		if err != nil || ldb == nil {
			continue
		}
		rows, err := queryPlayerOnlineLogRows(ctx, ldb, dateStr)
		if err != nil {
			continue
		}
		for _, row := range rows {
			vo, ok := agg[row.TimePeriod]
			if !ok {
				vo = &playerOnlineVoJSON{Period: row.TimePeriod}
				agg[row.TimePeriod] = vo
			}
			vo.OnlineNum += row.OnlineNum
			vo.NewOnlineNum += row.NewOnlineNum
		}
	}
	out := make([]playerOnlineVoJSON, 0, len(agg))
	todayZero := todayZeroMillis(now)
	for _, vo := range agg {
		vo.PeriodText = formatMs(todayZero+int64(vo.Period)*30*millisPerMinute, "15:04")
		out = append(out, *vo)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Period < out[j].Period })
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- PlayerTimeLog ----

type playerTimeVoJSON struct {
	TimePeriod string `json:"timePeriod"`
	MinOnline  int32  `json:"minOnline"`
	MaxOnline  int32  `json:"maxOnline"`
	CreateNum  int32  `json:"createNum"`
	LoginNum   int32  `json:"loginNum"`
}

func (s *Server) handlePlayerTimeLogData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	now := time.Now()
	timeSec := formInt64(form, "time")
	ms := timeSec * millisPerSecond
	if ms <= 0 {
		ms = now.UnixMilli()
	}
	dateStr := formatMs(ms, "2006-01-02")
	agg := map[string]*playerTimeVoJSON{}
	for _, uid := range parseServerUIDList(form) {
		sv, err := getServerByID(ctx, s.store.db, uid)
		if err != nil {
			return adminInternal("playerTimeLog.server", err)
		}
		if sv == nil {
			continue
		}
		ldb, err := s.logDBFor(ctx, uid)
		if err != nil || ldb == nil {
			continue
		}
		rows, err := queryPlayerTimeLogRows(ctx, ldb, dateStr)
		if err != nil {
			continue
		}
		for _, row := range rows {
			vo, ok := agg[row.TimePeriod]
			if !ok {
				vo = &playerTimeVoJSON{TimePeriod: dateStr + " " + row.TimePeriod}
				agg[row.TimePeriod] = vo
			}
			vo.CreateNum += row.CreateNum
			vo.LoginNum += row.LoginNum
			vo.MaxOnline += row.MaxOnline
			vo.MinOnline += row.MinOnline
		}
	}
	out := make([]playerTimeVoJSON, 0, len(agg))
	for _, vo := range agg {
		out = append(out, *vo)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].TimePeriod < out[j].TimePeriod })
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- PlayerScatterLog ----

type playerScatterVoJSON struct {
	Date           int32  `json:"date"`
	TimePeriod     int32  `json:"timePeriod"`
	TimePeriodText string `json:"timePeriodText"`
	OnlineNum      int32  `json:"onlineNum"`
	OnlineBase     int32  `json:"onlineBase"`
}

func (s *Server) handlePlayerScatterLogData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	now := time.Now()
	startMs := formInt64(form, "startTime") * millisPerSecond
	if startMs <= 0 {
		startMs = now.UnixMilli() - millisPerDay
	}
	endMs := formInt64(form, "endTime") * millisPerSecond
	if endMs <= 0 {
		endMs = now.UnixMilli()
	}
	startDate := formatMs(startMs, "20060102")
	endDate := formatMs(endMs, "20060102")
	agg := map[string]*playerScatterVoJSON{}
	for _, uid := range parseServerUIDList(form) {
		sv, err := getServerByID(ctx, s.store.db, uid)
		if err != nil {
			return adminInternal("playerScatterLog.server", err)
		}
		if sv == nil {
			continue
		}
		ldb, err := s.logDBFor(ctx, uid)
		if err != nil || ldb == nil {
			continue
		}
		rows, err := queryPlayerScatterLogRows(ctx, ldb, startDate, endDate)
		if err != nil {
			continue
		}
		for _, row := range rows {
			key := fmt.Sprintf("%d_%d", row.Date, row.TimePeriod)
			vo, ok := agg[key]
			if !ok {
				vo = &playerScatterVoJSON{Date: row.Date, TimePeriod: row.TimePeriod}
				agg[key] = vo
			}
			vo.TimePeriodText = row.TimePeriodText
			vo.OnlineNum += row.OnlineNum
			vo.OnlineBase += row.OnlineBase
		}
	}
	out := make([]playerScatterVoJSON, 0, len(agg))
	for _, vo := range agg {
		out = append(out, *vo)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		return out[i].TimePeriod < out[j].TimePeriod
	})
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- ServerResume ----

type serverResumeJSON struct {
	InsertTime         *int64 `json:"insertTime"`
	UpdateTime         *int64 `json:"updateTime"`
	ID                 int64  `json:"id"`
	DateStr            string `json:"dateStr"`
	PlayerNum          int64  `json:"playerNum"`
	NewPlayerNum       int64  `json:"newPlayerNum"`
	LoginPlayerNum     int64  `json:"loginPlayerNum"`
	LoginNum           int64  `json:"loginNum"`
	OldLoginNum        int64  `json:"oldLoginNum"`
	RechargeNum        int64  `json:"rechargeNum"`
	RechargePlayerNum  int64  `json:"rechargePlayerNum"`
	RechargeForDiamond int64  `json:"rechargeForDiamond"`
}

func (s *Server) handleServerResumeData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	serverUID := formInt64(form, "serverUid")
	sv, err := getServerByID(ctx, s.store.db, int32(serverUID))
	if err != nil {
		return adminInternal("serverResume.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	ldb, err := s.logDBFor(ctx, int32(serverUID))
	if err != nil {
		return adminInternal("serverResume.logdb", err)
	}
	startDate := ""
	if ms := formInt64(form, "startTime") * millisPerSecond; ms > 0 {
		startDate = formatMs(ms, "20060102")
	}
	endDate := ""
	if ms := formInt64(form, "endTime") * millisPerSecond; ms > 0 {
		endDate = formatMs(ms, "20060102")
	}
	rows, err := queryServerResumeRows(ctx, ldb, startDate, endDate)
	if err != nil {
		return adminInternal("serverResume.query", err)
	}
	out := make([]serverResumeJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, serverResumeJSON{
			InsertTime: msPtr(row.InsertTime), UpdateTime: msPtr(row.UpdateTime), ID: row.ID, DateStr: row.DateStr,
			PlayerNum: row.PlayerNum, NewPlayerNum: row.NewPlayerNum, LoginPlayerNum: row.LoginPlayerNum, LoginNum: row.LoginNum,
			OldLoginNum: row.OldLoginNum, RechargeNum: row.RechargeNum, RechargePlayerNum: row.RechargePlayerNum,
			RechargeForDiamond: row.RechargeForDiamond,
		})
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}
