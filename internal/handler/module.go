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
}
