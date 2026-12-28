package gateway

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/handler"
	"github.com/YaoQiFeng-96/blyx-go/internal/pbmap"
	"github.com/YaoQiFeng-96/blyx-go/internal/protocol"
	"github.com/YaoQiFeng-96/blyx-go/internal/session"
)

func dial(t *testing.T, srv *Server) *websocket.Conn {
	t.Helper()
	url := "ws://" + srv.Addr() + "/"
	c, _, err := websocket.DefaultDialer.Dial(url, http.Header{})
	if err != nil {
		t.Fatalf("dial %s: %v", url, err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func sendMsg(t *testing.T, c *websocket.Conn, msgID int32, m proto.Message) {
	t.Helper()
	pid, ok := pbmap.ProtoID(m)
	if !ok {
		t.Fatalf("no proto id for %T", m)
	}
	payload, err := proto.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	frame, err := protocol.EncodeWrapper(msgID, pid, payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		t.Fatal(err)
	}
}

func readMsg(t *testing.T, c *websocket.Conn) (*pb.MessageWrapper, proto.Message) {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := c.ReadMessage()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	w, err := protocol.DecodeWrapper(data)
	if err != nil {
		t.Fatalf("decode wrapper: %v", err)
	}
	var msg proto.Message
	switch w.ProtoId {
	case 200001:
		msg = &pb.LoginResponse{}
	case 200004:
		msg = &pb.LogoutMessage{}
	case 200005:
		msg = &pb.HeartBeatResponse{}
	case 200008:
		msg = &pb.PlayerPushEndMessage{}
	case 100001:
		msg = &pb.TipsMessage{}
	default:
		t.Fatalf("unexpected proto id %d", w.ProtoId)
	}
	if err := proto.Unmarshal(w.Data, msg); err != nil {
		t.Fatalf("unmarshal proto %d: %v", w.ProtoId, err)
	}
	return w, msg
}

func TestGatewaySmoke(t *testing.T) {
	reg := handler.NewRegistry()
	var loggedOut int32
	reg.Register(&pb.LoginRequest{}, false, func(ctx *handler.Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.LoginRequest)
		if strings.TrimSpace(req.GetOpenId()) == "" {
			return nil, bizerr.New(bizerr.OpenIDNotEmpty)
		}
		ctx.RT.BindPlayer(ctx.Sess, 1001, req.GetOpenId())
		ctx.AfterResponse(&pb.PlayerPushEndMessage{})
		return &pb.LoginResponse{Status: pb.LoginStatus_NORMAL, Pid: 1001, Nick: "测试"}, nil
	})
	reg.Register(&pb.HeartBeatRequest{}, true, func(ctx *handler.Context) (proto.Message, error) {
		return &pb.HeartBeatResponse{ServerTime: 12345}, nil
	})
	reg.Register(&pb.LogoutRequest{}, true, func(ctx *handler.Context) (proto.Message, error) {
		ctx.RT.RequestLogout(ctx.Sess, 4)
		return nil, nil
	})
	// 200006 ChangeName: registered only to test the NeedLogin gate
	reg.Register(&pb.ChangeNameRequest{}, true, func(ctx *handler.Context) (proto.Message, error) {
		return &pb.ChangeNameResponse{NewName: "x"}, nil
	})

	srv := New("127.0.0.1:0", 5*time.Second, reg, func(_ *session.Session, lt int32) { loggedOut = lt })
	srv.SetTipsText(func(code int32) (string, bool) {
		switch code {
		case bizerr.PlayerNotReady:
			return "玩家未完成登陆", true
		case bizerr.OpenIDNotEmpty:
			return "账户ID不能为空", true
		}
		return "", false
	})
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	})

	c := dial(t, srv)

	// 1. needLogin gate: heartbeat before login -> TipsMessage 200002
	sendMsg(t, c, 7, &pb.HeartBeatRequest{})
	w, msg := readMsg(t, c)
	if w.ProtoId != protocol.TipsProtoID || w.Id != 7 {
		t.Fatalf("want tips wrapper id=7, got proto=%d id=%d", w.ProtoId, w.Id)
	}
	if tips := msg.(*pb.TipsMessage); tips.Code != bizerr.PlayerNotReady || tips.DevTips != "玩家未完成登陆" {
		t.Fatalf("want code %d dev 玩家未完成登陆, got code=%d dev=%q", bizerr.PlayerNotReady, tips.Code, tips.DevTips)
	}

	// 2. login error -> TipsMessage 200004
	sendMsg(t, c, 8, &pb.LoginRequest{OpenId: "  "})
	_, msg = readMsg(t, c)
	if tips := msg.(*pb.TipsMessage); tips.Code != bizerr.OpenIDNotEmpty || tips.DevTips != "账户ID不能为空" {
		t.Fatalf("want code %d dev 账户ID不能为空, got code=%d dev=%q", bizerr.OpenIDNotEmpty, tips.Code, tips.DevTips)
	}

	// 3. login ok -> LoginResponse (wrapper id echoed) then PlayerPushEndMessage
	sendMsg(t, c, 9, &pb.LoginRequest{OpenId: "open_1"})
	w, msg = readMsg(t, c)
	lr := msg.(*pb.LoginResponse)
	if w.Id != 9 || lr.Pid != 1001 || lr.Status != pb.LoginStatus_NORMAL {
		t.Fatalf("bad login response: wrapper id=%d resp=%+v", w.Id, lr)
	}
	w, msg = readMsg(t, c)
	if _, ok := msg.(*pb.PlayerPushEndMessage); !ok || w.ProtoId != 200008 {
		t.Fatalf("want PlayerPushEndMessage, got %T proto=%d", msg, w.ProtoId)
	}

	// 4. heartbeat after login
	sendMsg(t, c, 10, &pb.HeartBeatRequest{})
	w, msg = readMsg(t, c)
	if w.Id != 10 || w.ProtoId != 200005 || msg.(*pb.HeartBeatResponse).ServerTime != 12345 {
		t.Fatalf("bad heartbeat response: %+v", msg)
	}

	// 5. logout -> LogoutMessage type 4 and server-side onLogout called with 4
	sendMsg(t, c, 11, &pb.LogoutRequest{})
	w, msg = readMsg(t, c)
	if w.ProtoId != 200004 || msg.(*pb.LogoutMessage).Type != 4 {
		t.Fatalf("bad logout message: %+v", msg)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && loggedOut == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if loggedOut != 4 {
		t.Fatalf("onLogout logoutType = %d, want 4", loggedOut)
	}
}
