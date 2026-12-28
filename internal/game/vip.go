package game

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
)

// vipExpStorer ports PlayerVipExpStorer (ItemType.VIP, thing id 7): adds VIP
// exp to player.vip_exp, levels up against Vip.csv (level 0 needExp 60, ...),
// posts PlayerVipUpLevelEvent (XianShiLiBao ALL listener). The player_exp_log
// audit row is not migrated (like the other exp log).
type vipExpStorer struct{}

func (vipExpStorer) kind() int32     { return design.ItemKindVIP }
func (vipExpStorer) lackCode() int32 { return bizerr.RequestFailed }
func (vipExpStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil || p == nil {
		return 0, err
	}
	return p.VipExp, nil
}
func (vipExpStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	// Java: throw new UnsupportedOperationException("exp thing VIP经验 can't cost")
	return nil, fmt.Errorf("vip exp cannot be cost")
}
func (vipExpStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		total += it.Num
	}
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	oldLevel := p.VipLevel
	p.VipExp += total
	levelUp := false
	for cfg := s.tables.Vip.Get(p.VipLevel); cfg != nil && cfg.NeedExp > 0 && p.VipExp >= cfg.NeedExp; cfg = s.tables.Vip.Get(p.VipLevel) {
		p.VipLevel++
		p.VipExp -= cfg.NeedExp
		levelUp = true
	}
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	if !levelUp {
		return []thingDetail{{ThingID: 7, Num: total}}, nil
	}
	pbVipExp := &pb.PbPlayerVipExp{OldLevel: oldLevel, NewLevel: p.VipLevel, CurrExp: p.VipExp}
	eventbus.Post(ctx, s.events, PlayerVipUpLevelEvent{Player: p})
	extra, _ := proto.Marshal(pbVipExp)
	return []thingDetail{{ThingID: 7, Num: total, Extra: extra}}, nil
}
