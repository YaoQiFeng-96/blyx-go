package game

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// PrivilegeNormal privilege ids referenced by the model helpers
// (Java PrivilegeNormal.isEquipSalvageDouble/isDungeonDropDouble/
// canGetExpPool/isRecruitDiscount).
const (
	PrivilegeNormalRecruitDiscountID int32 = 2
	PrivilegeNormalEquipSalvageID    int32 = 3
)

// PrivilegeNormalItemExp is ItemType.EXP.getThingId() (RewardThing.of(3, pool)).
const PrivilegeNormalItemExp int32 = 3

// privilegeNormalData mirrors module.privilegenormal.struct.PrivilegeNormalData
// (Gson field order: id, rewarded, endTime).
type privilegeNormalData struct {
	Id       int32 `json:"id"`
	Rewarded bool  `json:"rewarded"`
	EndTime  int64 `json:"endTime"`
}

// parsePrivilegeNormalDatas parses the Gson map JSON column
// Map<Integer, PrivilegeNormalData>. Empty/"null" yields an empty map.
func parsePrivilegeNormalDatas(raw string) (map[int32]*privilegeNormalData, error) {
	out := map[int32]*privilegeNormalData{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = map[int32]*privilegeNormalData{}
	}
	return out, nil
}

// encodePrivilegeNormalDatas encodes the map in ascending numeric key order
// (Java HashMap<Integer,...> iteration order for small ids) with Gson's field
// order id/rewarded/endTime.
func encodePrivilegeNormalDatas(datas map[int32]*privilegeNormalData) string {
	if len(datas) == 0 {
		return "{}"
	}
	keys := make([]int32, 0, len(datas))
	for k := range datas {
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
		v := datas[k]
		if v == nil {
			b.WriteString("null")
			continue
		}
		vb, err := json.Marshal(v)
		if err != nil {
			// privilegeNormalData only has primitive fields; never fails.
			b.WriteString("null")
			continue
		}
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.String()
}

// getPrivilegeNormalEntity ports PrivilegeNormalService.getEntity
// (PlayerOneToOneResetableService + OneToOneService): create the row when
// missing (daily_time = now, exp_pool = 0, datas = {}), then run doDailyReset
// when now > daily_time (advance daily_time to nextDayOTime and clear every
// data.rewarded). As with login_sign, a freshly created row is immediately
// advanced/reset.
func (s *Service) getPrivilegeNormalEntity(ctx context.Context, pid int64) (*store.PrivilegeNormal, error) {
	row, err := s.privilegeNormals.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if row == nil {
		row = &store.PrivilegeNormal{Pid: pid, DailyTime: time.Now(), DatasJSON: "{}"}
		if err := s.privilegeNormals.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.privilegeNormals.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				row = &store.PrivilegeNormal{Pid: pid, DailyTime: time.Now(), DatasJSON: "{}"}
			}
		}
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		datas, err := parsePrivilegeNormalDatas(row.DatasJSON)
		if err != nil {
			return nil, err
		}
		row.DailyTime = nextDayOTime(resetNow)
		for _, d := range datas {
			if d != nil {
				d.Rewarded = false
			}
		}
		row.DatasJSON = encodePrivilegeNormalDatas(datas)
		if err := s.privilegeNormals.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// loadPrivilegeNormal loads the entity and its decoded datas map.
func (s *Service) loadPrivilegeNormal(ctx context.Context, pid int64) (*store.PrivilegeNormal, map[int32]*privilegeNormalData, error) {
	row, err := s.getPrivilegeNormalEntity(ctx, pid)
	if err != nil {
		return nil, nil, err
	}
	datas, err := parsePrivilegeNormalDatas(row.DatasJSON)
	if err != nil {
		return nil, nil, err
	}
	return row, datas, nil
}

// PrivilegeNormal.isEquipSalvageDouble / isDungeonDropDouble / canGetExpPool:
// datas.get(3) != null.
func privilegeNormalHasExpPoolPrivilege(datas map[int32]*privilegeNormalData) bool {
	return datas[PrivilegeNormalEquipSalvageID] != nil
}

// PrivilegeNormal.isRecruitDiscount: datas.get(2) != null && endTime > now.
func privilegeNormalIsRecruitDiscount(datas map[int32]*privilegeNormalData, nowMillis int64) bool {
	d := datas[PrivilegeNormalRecruitDiscountID]
	return d != nil && d.EndTime > nowMillis
}

// privilegeNormalIsEquipSalvageDouble ports PrivilegeNormal.isEquipSalvageDouble
// (Java EquipHandler.equipSalvage consults privilegeNormalService.getEntity).
func (s *Service) privilegeNormalIsEquipSalvageDouble(ctx context.Context, pid int64) (bool, error) {
	_, datas, err := s.loadPrivilegeNormal(ctx, pid)
	if err != nil {
		return false, err
	}
	return privilegeNormalHasExpPoolPrivilege(datas), nil
}

// privilegeNormalIsDungeonDropDouble ports PrivilegeNormal.isDungeonDropDouble
// (used by the dungeon module once migrated).
func (s *Service) privilegeNormalIsDungeonDropDouble(ctx context.Context, pid int64) (bool, error) {
	_, datas, err := s.loadPrivilegeNormal(ctx, pid)
	if err != nil {
		return false, err
	}
	return privilegeNormalHasExpPoolPrivilege(datas), nil
}

// privilegeNormalIsRecruitDiscount ports PrivilegeNormal.isRecruitDiscount
// (used by the recruit module once migrated).
func (s *Service) privilegeNormalIsRecruitDiscount(ctx context.Context, pid int64) (bool, error) {
	_, datas, err := s.loadPrivilegeNormal(ctx, pid)
	if err != nil {
		return false, err
	}
	return privilegeNormalIsRecruitDiscount(datas, time.Now().UnixMilli()), nil
}

// PushPrivilegeNormal ports PrivilegeNormalHandler.pushInfo (DETAIL priority):
// PrivilegeNormalInfoResponse with the exp_pool and every stored privilege
// data in ascending id order.
func (s *Service) PushPrivilegeNormal(ctx context.Context, playerID int64) (proto.Message, error) {
	row, datas, err := s.loadPrivilegeNormal(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.PrivilegeNormalInfoResponse{ExpPool: row.ExpPool}
	keys := make([]int32, 0, len(datas))
	for k := range datas {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, k := range keys {
		d := datas[k]
		if d == nil {
			return nil, fmt.Errorf("privilege normal data %d is null", k)
		}
		resp.Privileges = append(resp.Privileges, &pb.PbPrivilegeNormalData{
			Id:       d.Id,
			Rewarded: d.Rewarded,
			EndTime:  d.EndTime,
		})
	}
	return resp, nil
}

// PrivilegeNormalTakeReward ports PrivilegeNormalHandler.takeReward (3400002):
// the privilege must exist (NOT_OPEN), not be expired (NOT_OPEN), not be
// rewarded today (TOOK); mark rewarded and update before granting
// dailyRewards (NORMAL notice / GameCause.PRIVILEGE_NORMAL_DAILY).
func (s *Service) PrivilegeNormalTakeReward(ctx context.Context, pid int64, privilegeID int32) (*pb.PrivilegeNormalTakeRewardResponse, error) {
	row, datas, err := s.loadPrivilegeNormal(ctx, pid)
	if err != nil {
		return nil, err
	}
	data := datas[privilegeID]
	if data == nil {
		return nil, bizerr.New(bizerr.PrivilegeNormalNotOpen)
	}
	if !(data.EndTime == 0 || data.EndTime > time.Now().UnixMilli()) {
		return nil, bizerr.New(bizerr.PrivilegeNormalNotOpen)
	}
	if data.Rewarded {
		return nil, bizerr.New(bizerr.PrivilegeNormalTook)
	}
	cfg := s.tables.PrivilegeNormal.Get(data.Id)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	data.Rewarded = true
	row.DatasJSON = encodePrivilegeNormalDatas(datas)
	if err := s.privilegeNormals.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.DailyRewards, NoticeNormal, GameCausePrivilegeNormalDaily, ""); err != nil {
		return nil, err
	}
	return &pb.PrivilegeNormalTakeRewardResponse{PrivilegeId: data.Id}, nil
}

// PrivilegeNormalTakeExp ports PrivilegeNormalHandler.takeExp (3400003):
// player must not be at max level (PLAYER_MAX_LV), the exp-pool privilege
// (datas[3]) must be open (NOT_OPEN), the pool must be full
// (>= battleConst privilege_normal_exp_pool_max, else EXP_NOT_FULL); grant
// RewardThing(EXP item 3, expPool) with NORMAL notice / GameCause.PRIVILEGE_NORMAL_EXP.
// The exp pool is not reset.
func (s *Service) PrivilegeNormalTakeExp(ctx context.Context, pid int64) (*pb.PrivilegeNormalTakeExpResponse, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	if int(p.Level) >= len(s.tables.PlayerLevel.All()) {
		return nil, bizerr.New(bizerr.PlayerMaxLv)
	}
	row, datas, err := s.loadPrivilegeNormal(ctx, pid)
	if err != nil {
		return nil, err
	}
	if !privilegeNormalHasExpPoolPrivilege(datas) {
		return nil, bizerr.New(bizerr.PrivilegeNormalNotOpen)
	}
	if row.ExpPool < s.tables.BattleConst.Int("privilege_normal_exp_pool_max") {
		return nil, bizerr.New(bizerr.PrivilegeNormalExpNotFull)
	}
	items := []design.Item{{Item: PrivilegeNormalItemExp, Num: row.ExpPool}}
	if _, err := s.ThingAddCause(ctx, pid, items, NoticeNormal, GameCausePrivilegeNormalExp, ""); err != nil {
		return nil, err
	}
	return &pb.PrivilegeNormalTakeExpResponse{ExpPool: row.ExpPool}, nil
}
