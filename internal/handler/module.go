package handler

import (
	"context"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/game"
)

// RegisterModules registers the handlers of the migrated gameplay modules.
func RegisterModules(r *Registry, svc *game.Service) {
	// FormationHandler.save (1000003)
	r.Register(&pb.FormationSaveRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.FormationSaveRequest)
		f, err := svc.SaveFormation(context.Background(), ctx.Sess.PlayerID(), req.GetType(), req.GetMainHero(), req.GetPosList())
		if err != nil {
			return nil, err
		}
		return &pb.FormationSaveResponse{Formation: f}, nil
	})

	// OpenFunctionHandler.finishGuide (1100003)
	r.Register(&pb.FinishGuideRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.FinishGuideRequest)
		g, err := svc.FinishGuide(context.Background(), ctx.Sess.PlayerID(), req.GetGroup(), req.GetStep())
		if err != nil {
			return nil, err
		}
		return &pb.FinishGuideResponse{Guide: g}, nil
	})

	// HeroHandler.levelUp (700002)
	r.Register(&pb.HeroLevelUpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HeroLevelUpRequest)
		hero, err := svc.LevelUpHero(context.Background(), ctx.Sess.PlayerID(), req.GetIdentity())
		if err != nil {
			return nil, err
		}
		return &pb.HeroLevelUpResponse{Hero: hero}, nil
	})

	// HeroHandler.awaken (700004)
	r.Register(&pb.HeroAwakenRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HeroAwakenRequest)
		hero, err := svc.AwakenHero(context.Background(), ctx.Sess.PlayerID(), req.GetIdentity(), req.GetItems())
		if err != nil {
			return nil, err
		}
		return &pb.HeroAwakenResponse{Hero: hero}, nil
	})

	// HomeHandler.activate (1500002)
	r.Register(&pb.HomeBuildingActivateRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HomeBuildingActivateRequest)
		b, storeLv, producer, err := svc.HomeActivate(context.Background(), ctx.Sess.PlayerID(), req.GetBuildingId())
		if err != nil {
			return nil, err
		}
		return &pb.HomeBuildingActivateResponse{Building: b, StoreLv: storeLv, Producer: producer}, nil
	})

	// HomeHandler.levelUp (1500003)
	r.Register(&pb.HomeProducerLevelUpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HomeProducerLevelUpRequest)
		p, err := svc.HomeProducerLevelUp(context.Background(), ctx.Sess.PlayerID(), req.GetBuildingId())
		if err != nil {
			return nil, err
		}
		return &pb.HomeProducerLevelUpResponse{Producer: p}, nil
	})

	// HomeHandler.take (1500004)
	r.Register(&pb.HomeTakeProduceRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HomeTakeProduceRewardRequest)
		p, err := svc.HomeTake(context.Background(), ctx.Sess.PlayerID(), req.GetBuildingId())
		if err != nil {
			return nil, err
		}
		return &pb.HomeTakeProduceRewardResponse{Producer: p}, nil
	})
}
