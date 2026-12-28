// Command testclient is a small protocol smoke-test client for the Go game
// server: login -> push end -> heartbeat -> optional rename -> logout.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/pbmap"
	"github.com/YaoQiFeng-96/blyx-go/internal/protocol"
)

func main() {
	url := flag.String("url", "ws://127.0.0.1:10014/", "server websocket url")
	openID := flag.String("open", "go_test_001", "openId")
	serverID := flag.Int("server", 4, "server id")
	rename := flag.String("rename", "", "new nick name (optional, sends ChangeNameRequest)")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial(*url, nil)
	if err != nil {
		fmt.Println("dial failed:", err)
		os.Exit(1)
	}
	defer c.Close()

	var loginStatus pb.LoginStatus
	msgID := int32(0)
	send := func(m proto.Message) {
		pid, ok := pbmap.ProtoID(m)
		if !ok {
			fmt.Printf("no proto id for %T\n", m)
			os.Exit(1)
		}
		msgID++
		payload, _ := proto.Marshal(m)
		data, _ := protocol.EncodeWrapper(msgID, pid, payload)
		if err := c.WriteMessage(websocket.BinaryMessage, data); err != nil {
			fmt.Println("write failed:", err)
			os.Exit(1)
		}
		fmt.Printf("-> proto_id=%d id=%d %T\n", pid, msgID, m)
	}
	readOne := func() bool {
		_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, data, err := c.ReadMessage()
		if err != nil {
			fmt.Println("read failed:", err)
			return false
		}
		w, err := protocol.DecodeWrapper(data)
		if err != nil {
			fmt.Println("decode failed:", err)
			return false
		}
		fmt.Printf("<- proto_id=%d id=%d len=%d\n", w.ProtoId, w.Id, len(w.Data))
		switch w.ProtoId {
		case 200001:
			r := &pb.LoginResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				loginStatus = r.Status
				fmt.Printf("   LoginResponse: status=%v pid=%d nick=%q level=%d isCreate=%v openDay=%d openGm=%v\n",
					r.Status, r.Pid, r.Nick, r.Level, r.IsCreate, r.OpenDay, r.OpenGm)
			}
		case 200005:
			r := &pb.HeartBeatResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HeartBeatResponse: serverTime=%d\n", r.ServerTime)
			}
		case 200008:
			fmt.Println("   PlayerPushEndMessage")
		case 200006:
			r := &pb.ChangeNameResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ChangeNameResponse: name=%q times=%d\n", r.NewName, r.ChangeNameTimes)
			}
		case 200004:
			r := &pb.LogoutMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   LogoutMessage: type=%d\n", r.Type)
			}
		case 100001:
			r := &pb.TipsMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   TipsMessage: code=%d params=%v dev=%q\n", r.Code, r.Params, r.DevTips)
			}
		}
		return true
	}

	send(&pb.LoginRequest{
		OpenId:     *openID,
		ServerId:   int32(*serverID),
		DeviceType: "WINDOWS",
		DeviceId:   "go-test",
		ChannelId:  2,
	})
	if !readOne() { // LoginResponse
		os.Exit(1)
	}
	if loginStatus != pb.LoginStatus_NORMAL {
		fmt.Printf("login status = %v, stop\n", loginStatus)
		return
	}
	if !readOne() { // PlayerPushEndMessage
		os.Exit(1)
	}
	send(&pb.HeartBeatRequest{})
	if !readOne() { // HeartBeatResponse
		os.Exit(1)
	}
	if *rename != "" {
		send(&pb.ChangeNameRequest{NewName: *rename})
		if !readOne() {
			os.Exit(1)
		}
	}
	send(&pb.LogoutRequest{})
	readOne() // LogoutMessage (connection closes afterwards)
}
