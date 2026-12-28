package game

import (
	"context"

	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// getPlayerDetailEntity ports PlayerDetailService (PlayerOneToOneService):
// create the player_detail row when missing with an empty chat cooldown map.
// Java creates it in PlayerOneToOneService.createPlayerDatas on player create;
// chat services (not migrated yet) read it lazily via getEntity.
func (s *Service) getPlayerDetailEntity(ctx context.Context, pid int64) (*store.PlayerDetail, error) {
	d, err := s.playerDetails.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if d != nil {
		return d, nil
	}
	d = &store.PlayerDetail{Pid: pid, ChatCdsJSON: "{}"}
	if err := s.playerDetails.Insert(ctx, d); err != nil {
		if !store.IsDuplicateKey(err) {
			return nil, err
		}
		return s.playerDetails.Get(ctx, pid)
	}
	return d, nil
}
