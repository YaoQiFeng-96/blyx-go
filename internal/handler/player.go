package handler

import (
	"context"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/game"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// RegisterPlayer registers the player module handlers
// (ports of com.xiugou.x1.game.server.module.player.PlayerHandler).
func RegisterPlayer(r *Registry, svc *game.Service) {
	r.Register(&pb.LoginRequest{}, false, func(ctx *Context) (proto.Message, error) {
		return handleLogin(ctx, svc)
	})
	r.Register(&pb.EasyLoginRequest{}, false, func(ctx *Context) (proto.Message, error) {
		return handleEasyLogin(ctx, svc)
	})
	r.Register(&pb.LogoutRequest{}, true, handleLogout)
	r.Register(&pb.HeartBeatRequest{}, true, handleHeartBeat)
	r.Register(&pb.ChangeNameRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return handleChangeName(ctx, svc)
	})
	r.Register(&pb.PlayerMoreInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return handleMoreInfo(ctx, svc)
	})
}

func handleLogin(ctx *Context, svc *game.Service) (proto.Message, error) {
	req := ctx.Req.Msg.(*pb.LoginRequest)
	deviceType := strings.ToUpper(req.GetDeviceType())
	ctx.Sess.SetDevice(deviceType, req.GetDeviceId())
	ctx.Sess.SetChannelData(req.GetChannelData())

	res, err := svc.Login(context.Background(), game.LoginInput{
		OpenID:      req.GetOpenId(),
		ServerID:    req.GetServerId(),
		DeviceType:  deviceType,
		DeviceID:    req.GetDeviceId(),
		ChannelID:   req.GetChannelId(),
		ChannelData: req.GetChannelData(),
		Reconnect:   req.GetReConnect(),
		RemoteIP:    ctx.Sess.RemoteIP(),
	})
	if err != nil {
		return nil, err
	}
	switch res.Status {
	case pb.LoginStatus_MAINTAIN:
		return &pb.LoginResponse{Status: pb.LoginStatus_MAINTAIN}, nil
	case pb.LoginStatus_FORBID:
		return &pb.LoginResponse{Status: pb.LoginStatus_FORBID, ForbindEndTime: res.ForbidEndTime}, nil
	case pb.LoginStatus_VIOLATION:
		return &pb.LoginResponse{Status: pb.LoginStatus_VIOLATION}, nil
	}

	p := res.Player
	ctx.RT.BindPlayer(ctx.Sess, p.ID, p.OpenID)

	// Java PlayerHandler.login(PlayerLoginMessage): the PlayerCreateEvent /
	// PlayerLoginEvent task-system pushes (PlayerTaskChangeMessage) come first,
	// then the BASE info of every module, then PlayerPushEndMessage.
	if len(res.Pushes) > 0 {
		ctx.AfterResponse(res.Pushes...)
	}
	ctx.AfterResponse(svc.PushMessages(context.Background(), game.PriorityBase, p.ID)...)
	ctx.AfterResponse(&pb.PlayerPushEndMessage{})
	return buildLoginResponse(svc, p, res.IsCreate, res.OpenDay), nil
}

func handleEasyLogin(ctx *Context, svc *game.Service) (proto.Message, error) {
	req := ctx.Req.Msg.(*pb.EasyLoginRequest)
	deviceType := strings.ToUpper(req.GetDeviceType())
	ctx.Sess.SetDevice(deviceType, "")

	res, err := svc.EasyLogin(context.Background(), req.GetServerId(), req.GetOpenId(), deviceType, ctx.Sess.RemoteIP())
	if err != nil {
		return nil, err
	}
	p := res.Player
	ctx.RT.BindPlayer(ctx.Sess, p.ID, p.OpenID)
	if len(res.Pushes) > 0 {
		ctx.AfterResponse(res.Pushes...)
	}
	ctx.AfterResponse(svc.PushMessages(context.Background(), game.PriorityBase, p.ID)...)
	ctx.AfterResponse(&pb.PlayerPushEndMessage{})
	return buildLoginResponse(svc, p, false, res.OpenDay), nil
}

// handleMoreInfo ports PlayerHandler.moreInfo: push DETAIL info of every
// module, then PlayerMoreInfoEndMessage.
func handleMoreInfo(ctx *Context, svc *game.Service) (proto.Message, error) {
	pid := ctx.Sess.PlayerID()
	ctx.AfterResponse(svc.PushMessages(context.Background(), game.PriorityDetail, pid)...)
	ctx.AfterResponse(&pb.PlayerMoreInfoEndMessage{})
	return &pb.PlayerMoreInfoResponse{}, nil
}

func buildLoginResponse(svc *game.Service, p *store.Player, isCreate bool, openDay int32) *pb.LoginResponse {
	now := time.Now()
	_, offsetSec := now.Zone()
	var createTime int64
	if !p.InsertTime.IsZero() {
		createTime = p.InsertTime.UnixMilli()
	}
	return &pb.LoginResponse{
		Status:          pb.LoginStatus_NORMAL,
		Pid:             p.ID,
		ServerTime:      now.UnixMilli(),
		OffsetUtc:       int64(offsetSec) * 1000,
		Nick:            p.Nick,
		Head:            p.Head,
		Exp:             p.Exp,
		Level:           p.Level,
		ChangeNameTimes: p.ChangeNameNum,
		VipLevel:        p.VipLevel,
		OpenDay:         openDay,
		OpenGm:          svc.Config().DebugMode,
		IsCreate:        isCreate,
		CreateTime:      createTime,
		VipExp:          p.VipExp,
	}
}

func handleLogout(ctx *Context) (proto.Message, error) {
	ctx.RT.RequestLogout(ctx.Sess, game.LogoutPlayerLogout)
	return nil, nil
}

func handleHeartBeat(ctx *Context) (proto.Message, error) {
	return &pb.HeartBeatResponse{ServerTime: time.Now().UnixMilli()}, nil
}

func handleChangeName(ctx *Context, svc *game.Service) (proto.Message, error) {
	req := ctx.Req.Msg.(*pb.ChangeNameRequest)
	p, err := svc.ChangeName(context.Background(), ctx.Sess.PlayerID(), req.GetNewName())
	if err != nil {
		return nil, err
	}
	return &pb.ChangeNameResponse{NewName: p.Nick, ChangeNameTimes: p.ChangeNameNum}, nil
}
