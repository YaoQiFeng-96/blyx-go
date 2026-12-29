package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"sort"
	"strconv"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

// ServerCodePlayerNotFound is ServerResponseCode.PLAYER_NOT_FOUND.
const ServerCodePlayerNotFound int32 = 200001

// gsonTime formats a LocalDateTime the way GsonUtil.LocalDateTimeAdapter does
// ("yyyy-MM-dd HH:mm:ss", empty string when null).
func gsonTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// PlayerDetailForm mirrors pojo.xiugou.x1.pojo.module.player.form.PlayerDetailForm
// (Gson field order; LocalDateTime fields are strings via GsonUtil adapter).
type PlayerDetailForm struct {
	ID               int64  `json:"id"`
	OpenID           string `json:"openId"`
	ServerID         int32  `json:"serverId"`
	Nick             string `json:"nick"`
	Head             string `json:"head"`
	Sex              int32  `json:"sex"`
	Level            int32  `json:"level"`
	Exp              int64  `json:"exp"`
	Gold             int64  `json:"gold"`
	Diamond          int64  `json:"diamond"`
	NowFighting      int64  `json:"nowFighting"`
	HisMaxFighting   int64  `json:"hisMaxFighting"`
	ChangeNameNum    int32  `json:"changeNameNum"`
	Online           bool   `json:"online"`
	LastLoginTime    string `json:"lastLoginTime"`
	LastLogoutTime   string `json:"lastLogoutTime"`
	ForbidEndTime    string `json:"forbidEndTime"`
	DailyOnline      int32  `json:"dailyOnline"`
	RealTotalPay     int64  `json:"realTotalPay"`
	LoginIP          string `json:"loginIp"`
	LoginDeviceType  string `json:"loginDeviceType"`
	LoginDeviceID    string `json:"loginDeviceId"`
	LoginVersion     string `json:"loginVersion"`
	CreateIP         string `json:"createIp"`
	CreateDeviceType string `json:"createDeviceType"`
	CreateDeviceID   string `json:"createDeviceId"`
	CreateChannel    int32  `json:"createChannel"`
}

// HeroForm mirrors pojo.xiugou.x1.pojo.module.hero.HeroForm.
type HeroForm struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Quality  int32  `json:"quality"`
	Level    int32  `json:"level"`
	Num      int64  `json:"num"`
	Fighting int64  `json:"fighting"`
}

// BagForm mirrors pojo.xiugou.x1.pojo.module.bag.BagForm.
type BagForm struct {
	ItemID   int32  `json:"itemId"`
	ItemName string `json:"itemName"`
	HaveNum  int64  `json:"haveNum"`
}

// PlayerOnlineData / PlayerOnlineTable mirror
// pojo...player.form.PlayerOnlineTable.
type PlayerOnlineData struct {
	ID            int64  `json:"id"`
	Nick          string `json:"nick"`
	Level         int32  `json:"level"`
	Diamond       int64  `json:"diamond"`
	Gold          int64  `json:"gold"`
	LastLoginTime string `json:"lastLoginTime"`
	DailyOnline   int32  `json:"dailyOnline"`
}

type PlayerOnlineTable struct {
	Datas []PlayerOnlineData `json:"datas"`
}

// ForbidTable mirrors pojo...player.form.ForbidTable.
type ForbidTable struct {
	OpenIDs []string `json:"openIds"`
}

// GodFingerData / GodFingerTable mirror pojo...player.form.GodFingerTable.
type GodFingerData struct {
	PlayerID int64 `json:"playerId"`
	Money    int64 `json:"money"`
}

type GodFingerTable struct {
	Datas []GodFingerData `json:"datas"`
}

// PlayerDetail ports PlayerApi.info/buildPlayerForm. found is false when the
// player row does not exist (game returns PLAYER_NOT_FOUND).
func (s *Service) PlayerDetail(ctx context.Context, playerID int64) (*PlayerDetailForm, bool, error) {
	p, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return nil, false, err
	}
	if p == nil {
		return nil, false, nil
	}
	formation, err := s.getFormationEntity(ctx, playerID, BattleTypeMainline)
	if err != nil {
		return nil, false, err
	}
	rechargePlayer, err := s.getRechargePlayerEntity(ctx, playerID)
	if err != nil {
		return nil, false, err
	}
	form := &PlayerDetailForm{
		ID:               p.ID,
		OpenID:           p.OpenID,
		ServerID:         p.ServerID,
		Nick:             p.Nick,
		Head:             p.Head,
		Sex:              p.Sex,
		Level:            p.Level,
		Exp:              p.Exp,
		Gold:             p.Gold,
		Diamond:          p.Diamond,
		NowFighting:      formation.Fighting,
		HisMaxFighting:   formation.MaxFighting,
		ChangeNameNum:    p.ChangeNameNum,
		Online:           p.Online,
		LastLoginTime:    gsonTime(p.LastLoginTime),
		LastLogoutTime:   gsonTime(p.LastLogoutTime),
		ForbidEndTime:    gsonTime(p.ForbidEndTime),
		DailyOnline:      p.DailyOnline,
		RealTotalPay:     rechargePlayer.RealTotalPay,
		LoginIP:          p.LoginIP,
		LoginDeviceType:  p.LoginDeviceType,
		LoginDeviceID:    p.LoginDeviceID,
		LoginVersion:     p.LoginVersion,
		CreateIP:         p.CreateIP,
		CreateDeviceType: p.CreateDeviceType,
		CreateDeviceID:   p.CreateDeviceID,
		CreateChannel:    p.CreateChannel,
	}
	return form, true, nil
}

// kickForbid tells the actor a forbid logout (Java PlayerForbidMessage →
// LogoutInternalMessage{FORBID, forbidEndTime}).
func (s *Service) kickForbid(ctx context.Context, playerID, forbidEndTime int64) {
	if s.forbidKicker != nil {
		s.forbidKicker(playerID, forbidEndTime)
		return
	}
	if s.kicker != nil {
		s.kicker(playerID, LogoutForbid)
		return
	}
	slog.Info("forbid kick skipped, kicker nil", "playerID", playerID)
}

// PlayerForbid ports PlayerApi.forbid + PlayerHandler.forbid.
func (s *Service) PlayerForbid(ctx context.Context, playerID, forbidEndTimeMs int64) (bool, error) {
	p, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return false, err
	}
	if p == nil {
		return false, nil
	}
	end := time.UnixMilli(forbidEndTimeMs).In(time.Local)
	p.ForbidEndTime = end
	if err := s.players.Update(ctx, p); err != nil {
		return true, err
	}
	if time.Now().Before(p.ForbidEndTime) && s.isPlayerOnline(playerID) {
		s.kickForbid(ctx, playerID, p.ForbidEndTime.UnixMilli())
	}
	return true, nil
}

// PlayerForbidList ports PlayerApi.forbidList + PlayerHandler.forbidList: the
// game forbid_list is replaced with openIds; online players whose openId is in
// the list are kicked with FORBID until 2099-12-31 23:59.
func (s *Service) PlayerForbidList(ctx context.Context, openIDs []string) error {
	slog.Info("收到封禁账号请求")
	for _, openID := range openIDs {
		slog.Info("封禁账号", "openId", openID)
	}
	if err := s.forbid.ReplaceAll(ctx, openIDs); err != nil {
		return err
	}
	if s.onlineLister == nil {
		return nil
	}
	forbidden := make(map[string]bool, len(openIDs))
	for _, openID := range openIDs {
		forbidden[openID] = true
	}
	endMs := time.Date(2099, 12, 31, 23, 59, 0, 0, time.Local).UnixMilli()
	for _, pid := range s.onlineLister() {
		p, err := s.players.GetByID(ctx, pid)
		if err != nil {
			slog.Error("forbidList: load online player failed", "playerID", pid, "err", err)
			continue
		}
		if p != nil && forbidden[p.OpenID] {
			s.kickForbid(ctx, pid, endMs)
		}
	}
	return nil
}

// PlayerHeroes ports PlayerApi.playerHeroData.
func (s *Service) PlayerHeroes(ctx context.Context, playerID int64) ([]HeroForm, bool, error) {
	p, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return nil, false, err
	}
	if p == nil {
		return nil, false, nil
	}
	heroes, err := s.heroes.ListByPid(ctx, playerID)
	if err != nil {
		return nil, true, err
	}
	out := make([]HeroForm, 0, len(heroes))
	for _, h := range heroes {
		var quality int32
		if cfg := s.tables.HeroType.Get(h.Identity); cfg != nil {
			quality = cfg.Quality
		}
		out = append(out, HeroForm{
			ID:       h.ID,
			Name:     h.Name,
			Quality:  quality,
			Level:    h.Level,
			Num:      h.Fragment,
			Fighting: h.Fighting,
		})
	}
	return out, true, nil
}

// PlayerBag ports PlayerApi.playerBagData.
func (s *Service) PlayerBag(ctx context.Context, playerID int64) ([]BagForm, error) {
	bag, err := s.getBagEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	grids := map[int32]*itemGrid{}
	if bag != nil {
		_ = json.Unmarshal([]byte(bag.IDGridMapJSON), &grids)
	}
	ids := make([]int32, 0, len(grids))
	for id := range grids {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]BagForm, 0, len(ids))
	for _, id := range ids {
		g := grids[id]
		if g == nil {
			continue
		}
		var name string
		if cfg := s.tables.Item.Get(g.ItemID); cfg != nil {
			name = cfg.Name
		}
		out = append(out, BagForm{ItemID: g.ItemID, ItemName: name, HaveNum: g.Num})
	}
	return out, nil
}

// PlayerOnlines ports PlayerApi.onlines.
func (s *Service) PlayerOnlines(ctx context.Context) (*PlayerOnlineTable, error) {
	table := &PlayerOnlineTable{Datas: make([]PlayerOnlineData, 0)}
	if s.onlineLister == nil {
		return table, nil
	}
	for _, pid := range s.onlineLister() {
		p, err := s.players.GetByID(ctx, pid)
		if err != nil {
			return nil, err
		}
		if p == nil {
			continue
		}
		table.Datas = append(table.Datas, PlayerOnlineData{
			ID:            p.ID,
			Nick:          p.Nick,
			Level:         p.Level,
			Diamond:       p.Diamond,
			Gold:          p.Gold,
			LastLoginTime: gsonTime(p.LastLoginTime),
			DailyOnline:   p.DailyOnline,
		})
	}
	return table, nil
}

// PlayerForcedOffline ports PlayerApi.forcedOffline.
func (s *Service) PlayerForcedOffline(ctx context.Context, playerID int64) {
	if !s.isPlayerOnline(playerID) {
		return
	}
	if s.kicker == nil {
		slog.Info("forcedOffline kick skipped, kicker nil", "playerID", playerID)
		return
	}
	s.kicker(playerID, LogoutForcedOffline)
}

// PlayerForceChangeName ports PlayerApi.forceChangeName: when the nick hits a
// sensitive word it is replaced by "违规名字<7 digits>" and a
// FORCE_CHANGE_NAME mail with item 2000009 x1 is inserted.
func (s *Service) PlayerForceChangeName(ctx context.Context, playerID int64) error {
	p, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return err
	}
	if p == nil {
		return nil
	}
	if _, ok := s.sensitive.has(p.Nick); !ok {
		return nil
	}
	p.Nick = "违规名字" + strconv.Itoa(1000000+rand.IntN(9000000))
	if err := s.players.Update(ctx, p); err != nil {
		return err
	}
	m, err := s.newMail(ctx, p.ID, MailTemplateForceChangeName, nil, nil,
		[]design.Item{{Item: 2000009, Num: 1}}, GameCauseForceChangeName)
	if err != nil {
		return err
	}
	return s.mailsRepo.Insert(ctx, m)
}

// GodFingerSendGift ports GodFingerApi.sendGift + BagHandler.godFinger: each
// entry adds money x item Common.VOUCHER (2000011) with GameCause.GOD_FINGER.
func (s *Service) GodFingerSendGift(ctx context.Context, datas []GodFingerData) error {
	slog.Info("收到金手指请求")
	for _, data := range datas {
		slog.Info("发放玩家金手指奖励", "playerID", data.PlayerID)
		p, err := s.players.GetByID(ctx, data.PlayerID)
		if err != nil {
			return err
		}
		if p == nil {
			slog.Error("未找到服务器下ID为" + strconv.FormatInt(data.PlayerID, 10) + "的玩家数据")
			continue
		}
		if _, err := s.ThingAddCause(ctx, data.PlayerID,
			[]design.Item{{Item: 2000011, Num: data.Money}}, NoticeNormal, GameCauseGodFinger, ""); err != nil {
			slog.Error("发放金手指奖励失败", "playerID", data.PlayerID, "err", err)
		}
	}
	return nil
}
