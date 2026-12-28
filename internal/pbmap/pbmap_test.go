package pbmap

import (
	"testing"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
)

func TestProtoID(t *testing.T) {
	cases := []struct {
		name string
		msg  proto.Message
		want int32
		ok   bool
	}{
		{"LoginRequest", &pb.LoginRequest{}, 200001, true},
		{"LoginResponse", &pb.LoginResponse{}, 200001, true},
		{"LogoutRequest", &pb.LogoutRequest{}, 200003, true},
		{"LogoutMessage", &pb.LogoutMessage{}, 200004, true},
		{"HeartBeatRequest", &pb.HeartBeatRequest{}, 200005, true},
		{"HeartBeatResponse", &pb.HeartBeatResponse{}, 200005, true},
		{"ChangeNameRequest", &pb.ChangeNameRequest{}, 200006, true},
		{"ChangeNameResponse", &pb.ChangeNameResponse{}, 200006, true},
		{"PlayerPushEndMessage", &pb.PlayerPushEndMessage{}, 200008, true},
		{"EasyLoginRequest", &pb.EasyLoginRequest{}, 200013, true},
		{"TipsMessage", &pb.TipsMessage{}, 100001, true},
		{"MessageWrapper", &pb.MessageWrapper{}, 0, false},
	}
	for _, c := range cases {
		got, ok := ProtoID(c.msg)
		if ok != c.ok || got != c.want {
			t.Errorf("%s: ProtoID = (%d, %v), want (%d, %v)", c.name, got, ok, c.want, c.ok)
		}
	}
}
