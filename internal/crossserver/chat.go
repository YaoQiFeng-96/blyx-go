package crossserver

import (
	"context"
	"log/slog"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

const chatChannelCross int32 = 2 // PbChatChannel.CROSS_CHAT

// chatChannelInfo ports cross ChatHandler.channelInfo (@PlayerCrossCmd).
func (s *Server) chatChannelInfo(gc *gameContext, playerID int64, req *pb.ChatChannelInfoRequest) (proto.Message, error) {
	var datas []*pb.PbChatData
	if req.GetChannel() == chatChannelCross {
		datas = s.getCrossChats(gc.id)
	}
	return &pb.ChatChannelInfoResponse{
		Channel:   req.GetChannel(),
		TargetId:  req.GetTargetId(),
		ChatDatas: datas,
	}, nil
}

// getChatQueue ports ChatingToCrossService.getChatQueue (keyed by cross group
// id; the game server id is mapped through gameToGroupMap).
func (s *Server) getChatQueue(gameServerID int32) []*pb.PbChatData {
	groupID := s.getCrossGroupID(gameServerID)
	q, ok := s.chatQueues[groupID]
	if !ok {
		q = []*pb.PbChatData{}
		s.chatQueues[groupID] = q
	}
	return q
}

func (s *Server) getCrossChats(gameServerID int32) []*pb.PbChatData {
	q := s.getChatQueue(gameServerID)
	out := make([]*pb.PbChatData, len(q))
	copy(out, q)
	return out
}

// chatTo ports cross ChatHandler.chatTo (@CrossCmd).
func (s *Server) chatTo(gc *gameContext, req *pb.ChatToRpcRequest) {
	if req.GetChannel() != chatChannelCross {
		return
	}
	s.crossChat(gc.id, req.GetChatData(), req.GetOriContent(), req.GetDoubt())
}

// crossChat ports ChatingToCrossService.chat.
func (s *Server) crossChat(gameServerID int32, chatData *pb.PbChatData, oriContent string, doubt bool) int64 {
	if chatData == nil {
		return 0
	}
	group := s.getCrossGroupByServer(gameServerID)
	if group == nil {
		slog.Error("cross chat: no cross group for server", "server", gameServerID)
		return 0
	}
	row := &store.ChatCross{
		SpeakerID:    chatData.GetSpeakerId(),
		SpeakerNick:  chatData.GetSpeakerNick(),
		Head:         chatData.GetHead(),
		Sex:          chatData.GetSex(),
		Content:      chatData.GetContent(),
		OriContent:   oriContent,
		Doubt:        doubt,
		Level:        chatData.GetLevel(),
		VipLevel:     chatData.GetVipLevel(),
		GroupID:      group.row.ID,
		GameServerID: gameServerID,
	}
	if err := s.chatCrossRepo.Insert(context.Background(), row); err != nil {
		slog.Error("cross chat insert failed", "err", err)
		return 0
	}
	pbChat := &pb.PbChatData{
		Id:          row.ID,
		SpeakerId:   row.SpeakerID,
		SpeakerNick: row.SpeakerNick,
		Head:        row.Head,
		Sex:         row.Sex,
		Content:     row.Content,
		VipLevel:    row.VipLevel,
		Level:       row.Level,
		Time:        row.InsertTime.UnixMilli(),
	}
	groupID := s.getCrossGroupID(gameServerID)
	queue := s.getChatQueue(gameServerID)
	queue = append(queue, pbChat)
	s.chatQueues[groupID] = queue

	msg := &pb.ChatToRpcResponse{
		Channel:  chatChannelCross,
		TargetId: int64(gameServerID),
		ChatData: pbChat,
		Doubt:    doubt,
	}
	if !doubt {
		// Java quirk: non-doubt messages are added to the history queue twice.
		queue = append(queue, pbChat)
		for len(queue) > 100 {
			queue = queue[1:]
		}
		s.chatQueues[groupID] = queue
		s.writeToServers(group.sortedServers(), int32(pb.ChatToRpcResponse_ID), msg)
	} else {
		// 可疑消息只推给发言者所在服务器
		s.writeToServer(gameServerID, int32(pb.ChatToRpcResponse_ID), msg)
	}
	return row.ID
}

// friendTest ports cross FriendHandler.test (@PlayerCrossCmd echo).
func (s *Server) friendTest(gc *gameContext, playerID int64, req *pb.FriendInfoRequest) (proto.Message, error) {
	return &pb.FriendInfoResponse{Id: req.GetId(), Nick: req.GetNick()}, nil
}
