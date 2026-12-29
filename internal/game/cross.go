package game

import (
	"context"
	"errors"
	"log/slog"
	"strconv"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/crossclient"
	"github.com/YaoQiFeng-96/blyx-go/internal/pbmap"
	"github.com/YaoQiFeng-96/blyx-go/internal/protocol"
)

var _ crossclient.Handler = (*Service)(nil)

func (s *Service) resolveGameTips(code int32) string {
	if s.tables != nil && s.tables.LanguageTips != nil {
		lang := s.cfg.Language
		if lang == "" {
			lang = "cn"
		}
		if text, ok := s.tables.LanguageTips.Lookup(lang, strconv.Itoa(int(code))); ok {
			return text
		}
	}
	return bizerr.New(code).Text()
}

func (s *Service) tipsFromErr(err error) *pb.TipsMessage {
	var be *bizerr.Error
	if errors.As(err, &be) {
		text := ""
		if custom, ok := be.CustomText(); ok {
			text = custom
		} else {
			text = s.resolveGameTips(be.Code)
		}
		return &pb.TipsMessage{Code: be.Code, Params: be.Params, DevTips: text}
	}
	slog.Error("cross handler failed", "err", err)
	return &pb.TipsMessage{Code: bizerr.RequestFailed, DevTips: s.resolveGameTips(bizerr.RequestFailed)}
}

func (s *Service) sendTipsToPlayer(playerID int64, msgID int32, err error) {
	tips := s.tipsFromErr(err)
	raw, _ := proto.Marshal(tips)
	s.sendRawToPlayer(playerID, msgID, protocol.TipsProtoID, raw)
}

// HandlePlayerCross ports CrossHandler.playerCross + PlayerCrossMessage.
func (s *Service) HandlePlayerCross(protoID int32, playerID int64, msgID int32, data []byte) {
	ctx := context.Background()
	switch protoID {
	case int32(pb.ArenaResumeInfoRpcResponse_ID):
		rpc := &pb.ArenaResumeInfoRpcResponse{}
		if err := proto.Unmarshal(data, rpc); err != nil {
			s.sendTipsToPlayer(playerID, msgID, err)
			return
		}
		unlock := s.lockPlayer(playerID)
		resp, err := s.handleArenaResumeInfoResponse(ctx, playerID, rpc)
		unlock()
		s.sendCrossResponse(playerID, msgID, resp, err)
	case int32(pb.ArenaInfoRpcResponse_ID):
		rpc := &pb.ArenaInfoRpcResponse{}
		if err := proto.Unmarshal(data, rpc); err != nil {
			s.sendTipsToPlayer(playerID, msgID, err)
			return
		}
		unlock := s.lockPlayer(playerID)
		resp, err := s.handleArenaInfoResponse(ctx, playerID, rpc)
		unlock()
		s.sendCrossResponse(playerID, msgID, resp, err)
	case int32(pb.ArenaRefreshRpcResponse_ID):
		rpc := &pb.ArenaRefreshRpcResponse{}
		if err := proto.Unmarshal(data, rpc); err != nil {
			s.sendTipsToPlayer(playerID, msgID, err)
			return
		}
		unlock := s.lockPlayer(playerID)
		resp, err := s.handleArenaRefreshResponse(ctx, playerID, rpc)
		unlock()
		s.sendCrossResponse(playerID, msgID, resp, err)
	case int32(pb.ArenaChallengeRobotRpcResponse_ID):
		rpc := &pb.ArenaChallengeRobotRpcResponse{}
		if err := proto.Unmarshal(data, rpc); err != nil {
			s.sendTipsToPlayer(playerID, msgID, err)
			return
		}
		unlock := s.lockPlayer(playerID)
		resp, err := s.handleArenaChallengeRobotResponse(ctx, playerID, rpc)
		unlock()
		s.sendCrossResponse(playerID, msgID, resp, err)
	case int32(pb.ChatChannelInfoResponse_ID):
		rpc := &pb.ChatChannelInfoResponse{}
		if err := proto.Unmarshal(data, rpc); err != nil {
			s.sendTipsToPlayer(playerID, msgID, err)
			return
		}
		unlock := s.lockPlayer(playerID)
		cd := s.getChatCd(ctx, playerID, rpc.GetChannel())
		unlock()
		resp := &pb.ChatChannelInfoResponse{
			Channel:   rpc.GetChannel(),
			TargetId:  rpc.GetTargetId(),
			ChatDatas: rpc.GetChatDatas(),
			ChatCd:    cd,
		}
		s.sendCrossResponse(playerID, msgID, resp, nil)
	case int32(pb.TipsMessage_ID):
		// @PlayerCrossCmd crossTips(long, TipsMessage) echoes the TipsMessage.
		tips := &pb.TipsMessage{}
		if err := proto.Unmarshal(data, tips); err != nil {
			return
		}
		s.sendCrossResponse(playerID, msgID, tips, nil)
	default:
		// PlayerCrossCmdRegister.fastResponse: write wrapper.data under
		// wrapper.proto_id and wrapper.id.
		s.sendRawToPlayer(playerID, msgID, protoID, data)
	}
}

func (s *Service) sendCrossResponse(playerID int64, msgID int32, resp proto.Message, err error) {
	if err != nil {
		s.sendTipsToPlayer(playerID, msgID, err)
		return
	}
	if resp == nil {
		return
	}
	protoID, ok := pbmap.ProtoID(resp)
	if !ok {
		slog.Error("cross response missing proto id", "type", resp)
		return
	}
	raw, err := proto.Marshal(resp)
	if err != nil {
		return
	}
	s.sendRawToPlayer(playerID, msgID, protoID, raw)
}

// HandleCross ports @CrossCmd handlers called from cross (top-level wrappers).
func (s *Service) HandleCross(protoID int32, data []byte) {
	switch protoID {
	case int32(pb.ChatToRpcResponse_ID):
		// Game ChatHandler.chatTo(@CrossCmd, ChatToRpcResponse) is in chat.go.
		s.handleCrossChatToRpcResponse(data)
	case int32(pb.ArenaSeasonSettleRpcMessage_ID):
		msg := &pb.ArenaSeasonSettleRpcMessage{}
		if err := proto.Unmarshal(data, msg); err != nil {
			slog.Warn("arena season settle unmarshal failed", "err", err)
			return
		}
		s.arenaSeasonSettle(msg)
	case int32(pb.ArenaDailySettleRpcMessage_ID):
		msg := &pb.ArenaDailySettleRpcMessage{}
		if err := proto.Unmarshal(data, msg); err != nil {
			slog.Warn("arena daily settle unmarshal failed", "err", err)
			return
		}
		s.arenaDailySettle(msg)
	default:
		slog.Debug("cross HandleCross unknown proto", "proto", protoID)
	}
}

// HandleTips ports CrossHandler.tips (@CrossCmd TipsMessage): only logs.
func (s *Service) HandleTips(tips *pb.TipsMessage) {
	slog.Error("cross tips", "code", tips.GetCode(), "params", tips.GetParams(), "tips", tips.GetDevTips())
}

// HandleToOtherRequest ports CrossHandler.jump(PlayerToOtherRequestWrapper) +
// PlayerToOtherRequestMessage.
func (s *Service) HandleToOtherRequest(fromPlayerID int64, fromServerID int32, toPlayerID int64, toServerID int32, msgID int32, protoID int32, data []byte) {
	ctx := context.Background()
	switch protoID {
	case int32(pb.ArenaChallengeFighterRpcRequest_ID):
		req := &pb.ArenaChallengeFighterRpcRequest{}
		if err := proto.Unmarshal(data, req); err != nil {
			s.sendJumpError(toPlayerID, toServerID, fromPlayerID, fromServerID, msgID, protoID, err)
			return
		}
		resp, err := s.arenaHandleToOtherChallengeRequest(ctx, toPlayerID)
		if err != nil {
			s.sendJumpError(toPlayerID, toServerID, fromPlayerID, fromServerID, msgID, protoID, err)
			return
		}
		if s.cross != nil {
			s.cross.JumpResponse(toPlayerID, toServerID, fromPlayerID, fromServerID, msgID, protoID, resp)
		}
	default:
		slog.Warn("unknown PlayerToOtherRequestCmd proto", "proto", protoID)
		err := bizerr.New(bizerr.RequestFailed)
		s.sendJumpError(toPlayerID, toServerID, fromPlayerID, fromServerID, msgID, protoID, err)
	}
}

func (s *Service) sendJumpError(fromPlayerID int64, fromServerID int32, toPlayerID int64, toServerID int32, msgID int32, protoID int32, err error) {
	tips := s.tipsFromErr(err)
	if s.cross != nil {
		// PlayerToOtherRequestMessage.onException: jumpResponse(target, origin,
		// TipsMessage.Proto.ID, tips), wrapper id = target currMsgId (msgID).
		s.cross.JumpResponse(fromPlayerID, fromServerID, toPlayerID, toServerID, msgID, protocol.TipsProtoID, tips)
	}
}

// HandleToOtherResponse ports CrossHandler.jump(PlayerToOtherResponseWrapper)
// + PlayerToOtherResponseMessage.
func (s *Service) HandleToOtherResponse(fromPlayerID int64, fromServerID int32, toPlayerID int64, toServerID int32, msgID int32, protoID int32, data []byte) {
	ctx := context.Background()
	switch protoID {
	case int32(pb.ArenaChallengeFighterRpcResponse_ID):
		rpc := &pb.ArenaChallengeFighterRpcResponse{}
		if err := proto.Unmarshal(data, rpc); err != nil {
			s.sendTipsToPlayerWithID(toPlayerID, protoID, err)
			return
		}
		unlock := s.lockPlayer(toPlayerID)
		resp, err := s.handleArenaChallengeFighterResponse(ctx, toPlayerID, rpc)
		unlock()
		if err != nil {
			s.sendTipsToPlayerWithID(toPlayerID, protoID, err)
			return
		}
		raw, err := proto.Marshal(resp)
		if err != nil {
			return
		}
		// Java quirk: PlayerToOtherResponseMessage.onResponse writes under
		// wrapper.protoId (3810007), not the response message's own proto id.
		s.sendRawToPlayer(toPlayerID, msgID, protoID, raw)
	case protocol.TipsProtoID:
		// @PlayerToOtherResponseCmd jumpTips echoes the TipsMessage.
		s.sendRawToPlayer(toPlayerID, msgID, protocol.TipsProtoID, data)
	default:
		s.sendRawToPlayer(toPlayerID, msgID, protoID, data)
	}
}

// sendTipsToPlayerWithID ports the Java PlayerToOtherResponseMessage.onException
// bug: playerContext.write(TipsMessage.ID, tips, wrapper.getProtoId()) uses the
// proto id as the wrapper message id.
func (s *Service) sendTipsToPlayerWithID(playerID int64, wrongMsgID int32, err error) {
	tips := s.tipsFromErr(err)
	raw, _ := proto.Marshal(tips)
	s.sendRawToPlayer(playerID, wrongMsgID, protocol.TipsProtoID, raw)
}
