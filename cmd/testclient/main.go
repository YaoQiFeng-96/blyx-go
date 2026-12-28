// Command testclient is a small protocol smoke-test client for the Go game
// server: login (reading all BASE pushes until PlayerPushEndMessage) ->
// heartbeat -> optional save formation / finish guide / more info -> optional
// rename -> logout.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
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
	saveFormation := flag.String("saveformation", "", `formation to save "type:mainHero:identity@pos,..." (optional)`)
	guide := flag.String("guide", "", `guide step to finish "group:step" (optional)`)
	moreInfo := flag.Bool("moreinfo", false, "send PlayerMoreInfoRequest after login")
	levelUp := flag.Int("levelup", 0, "hero identity to level up (optional, sends HeroLevelUpRequest)")
	awaken := flag.String("awaken", "", `hero awaken "identity:item@num,..." (optional, sends HeroAwakenRequest)`)
	homeActivate := flag.Int("homeactivate", 0, "building id to activate (optional, sends HomeBuildingActivateRequest)")
	homeLevelUp := flag.Int("homelevelup", 0, "producer building id to level up (optional, sends HomeProducerLevelUpRequest)")
	homeTake := flag.Int("hometake", 0, "producer building id to take reward (optional, sends HomeTakeProduceRewardRequest)")
	flag.Parse()

	c, _, err := websocket.DefaultDialer.Dial(*url, nil)
	if err != nil {
		fmt.Println("dial failed:", err)
		os.Exit(1)
	}
	defer c.Close()

	var loginStatus pb.LoginStatus
	msgID := int32(0)
	var lastProto int32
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
		lastProto = w.ProtoId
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
		case 200011:
			fmt.Println("   PlayerMoreInfoEndMessage")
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
		case 1000001:
			r := &pb.FormationInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				for _, f := range r.GetFormations() {
					pos := make([]string, 0, len(f.GetPosList()))
					for _, p := range f.GetPosList() {
						pos = append(pos, fmt.Sprintf("%d@%d", p.GetIdentity(), p.GetPos()))
					}
					fmt.Printf("   FormationInfoResponse: type=%d main=%d fighting=%d manual=%v pos=[%s]\n",
						f.GetType(), f.GetMainHeroIdentity(), f.GetFighting(), f.GetManualChange(), strings.Join(pos, ","))
				}
			}
		case 1000003:
			r := &pb.FormationSaveResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				f := r.GetFormation()
				fmt.Printf("   FormationSaveResponse: type=%d main=%d fighting=%d manual=%v pos=%d\n",
					f.GetType(), f.GetMainHeroIdentity(), f.GetFighting(), f.GetManualChange(), len(f.GetPosList()))
			}
		case 1000002:
			r := &pb.FormationChangeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				for _, f := range r.GetFormations() {
					fmt.Printf("   FormationChangeMessage: type=%d main=%d fighting=%d equipFighting=%d\n",
						f.GetType(), f.GetMainHeroIdentity(), f.GetFighting(), f.GetEquipFighting())
				}
			}
		case 700002:
			r := &pb.HeroLevelUpResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				h := r.GetHero()
				fmt.Printf("   HeroLevelUpResponse: identity=%d level=%d fighting=%d fragment=%d awaken=%d maxHp=%d atk=%d\n",
					h.GetIdentity(), h.GetLevel(), h.GetFighting(), h.GetFragment(), h.GetAwakenLevel(),
					h.GetPanelAttr().GetMaxHp(), h.GetPanelAttr().GetAtk())
			}
		case 700003:
			r := &pb.HeroFightingChangeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				for _, h := range r.GetHeroes() {
					fmt.Printf("   HeroFightingChangeMessage: identity=%d level=%d fighting=%d maxHp=%d atk=%d\n",
						h.GetIdentity(), h.GetLevel(), h.GetFighting(), h.GetPanelAttr().GetMaxHp(), h.GetPanelAttr().GetAtk())
				}
			}
		case 700004:
			r := &pb.HeroAwakenResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				h := r.GetHero()
				fmt.Printf("   HeroAwakenResponse: identity=%d level=%d fighting=%d fragment=%d awaken=%d maxHp=%d atk=%d\n",
					h.GetIdentity(), h.GetLevel(), h.GetFighting(), h.GetFragment(), h.GetAwakenLevel(),
					h.GetPanelAttr().GetMaxHp(), h.GetPanelAttr().GetAtk())
			}
		case 1500002:
			r := &pb.HomeBuildingActivateResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				b := r.GetBuilding()
				fmt.Printf("   HomeBuildingActivateResponse: building={id=%d active=%v pay=%d} storeLv=%d producer=%v\n",
					b.GetId(), b.GetActive(), len(b.GetOpening().GetPay()), r.GetStoreLv(),
					func() string {
						if r.GetProducer() == nil {
							return "nil"
						}
						p := r.GetProducer()
						return fmt.Sprintf("{id=%d lv=%d start=%d produce=%d}", p.GetId(), p.GetLevel(), p.GetStartTime(), p.GetProduce())
					}())
			}
		case 1500003:
			r := &pb.HomeProducerLevelUpResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				p := r.GetProducer()
				fmt.Printf("   HomeProducerLevelUpResponse: producer={id=%d lv=%d start=%d produce=%d}\n",
					p.GetId(), p.GetLevel(), p.GetStartTime(), p.GetProduce())
			}
		case 1500004:
			r := &pb.HomeTakeProduceRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				p := r.GetProducer()
				if p == nil {
					fmt.Println("   HomeTakeProduceRewardResponse: producer=nil")
				} else {
					fmt.Printf("   HomeTakeProduceRewardResponse: producer={id=%d lv=%d start=%d produce=%d}\n",
						p.GetId(), p.GetLevel(), p.GetStartTime(), p.GetProduce())
				}
			}
		case 1500001:
			r := &pb.HomeInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HomeInfoResponse: storeLv=%d producers=%d buildings=%d\n",
					r.GetStoreLv(), len(r.GetProducers()), len(r.GetBuildings()))
				for _, p := range r.GetProducers() {
					fmt.Printf("     producer: id=%d level=%d startTime=%d produce=%d\n", p.GetId(), p.GetLevel(), p.GetStartTime(), p.GetProduce())
				}
				for _, b := range r.GetBuildings() {
					fmt.Printf("     building: id=%d active=%v openingId=%d pay=%d\n", b.GetId(), b.GetActive(), b.GetOpening().GetId(), len(b.GetOpening().GetPay()))
				}
			}
		case 400001:
			r := &pb.MainlineInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineInfoResponse: nextBoxTime=%d campAdvNum=%d hangBossId=%d task={id=%d progress=%d status=%d}\n",
					r.GetNextBoxTime(), r.GetCampAdvNum(), r.GetHangBossId(),
					r.GetTask().GetId(), r.GetTask().GetProgress(), r.GetTask().GetStatus())
				for _, s := range r.GetScenes() {
					fmt.Printf("     scene: id=%d maxStage=%d currStage=%d firstStages=%v fogs=%v teleports=%v npcs=%v dungeons=%v portal=(%d,%d) openNext=%v openingTeleports=%d openingFogs=%d openingNpcs=%d\n",
						s.GetSceneId(), s.GetMaxStage(), s.GetCurrStage(), s.GetFirstStages(), s.GetFogs(), s.GetTeleports(), s.GetNpcs(),
						s.GetDungeons(), s.GetPortalX(), s.GetPortalY(), s.GetOpenNext(),
						len(s.GetOpeningTeleports()), len(s.GetOpeningFogs()), len(s.GetOpeningNpcs()))
				}
			}
		case 1100001:
			r := &pb.OpenFunctionInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   OpenFunctionInfoResponse: ids=%v new=%v guides=%d\n",
					r.GetOpenFunctionIds(), r.GetNewOpenFunctionIds(), len(r.GetGuides()))
				for _, g := range r.GetGuides() {
					fmt.Printf("     guide: group=%d step=%d\n", g.GetGroup(), g.GetStep())
				}
			}
		case 1100003:
			r := &pb.FinishGuideResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   FinishGuideResponse: group=%d step=%d\n", r.GetGuide().GetGroup(), r.GetGuide().GetStep())
			}
		case 700001:
			r := &pb.HeroListResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HeroListResponse: heroes=%d unactive=%d\n", len(r.GetHeroes()), len(r.GetUnactiveHeroes()))
				for _, h := range r.GetHeroes() {
					fmt.Printf("     hero: identity=%d level=%d fighting=%d fragment=%d awaken=%d\n",
						h.GetIdentity(), h.GetLevel(), h.GetFighting(), h.GetFragment(), h.GetAwakenLevel())
				}
			}
		case 200010:
			fmt.Println("   PlayerMoreInfoResponse")
		case 500001:
			r := &pb.BagInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				grids := make([]string, 0, len(r.GetGrids()))
				for _, g := range r.GetGrids() {
					grids = append(grids, fmt.Sprintf("%d x%d", g.GetItem(), g.GetNum()))
				}
				res := make([]string, 0, len(r.GetResources()))
				for _, g := range r.GetResources() {
					res = append(res, fmt.Sprintf("%d=%d", g.GetItem(), g.GetNum()))
				}
				fmt.Printf("   BagInfoResponse: grids=[%s] resources=[%s] equips=%d\n",
					strings.Join(grids, ","), strings.Join(res, ","), len(r.GetEquips()))
			}
		case 500002:
			r := &pb.ThingChangeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetThings()))
				for _, t := range r.GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				fmt.Printf("   ThingChangeMessage: showType=%d things=[%s]\n", r.GetShowType(), strings.Join(things, ","))
			}
		}
		return true
	}
	// readUntil reads frames until stopProto (or an error Tips) arrives (or the read fails).
	readUntil := func(stopProto int32) bool {
		for {
			if !readOne() {
				return false
			}
			if lastProto == stopProto || lastProto == 100001 {
				return true
			}
		}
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
	if !readUntil(200008) { // BASE pushes + PlayerPushEndMessage
		os.Exit(1)
	}
	send(&pb.HeartBeatRequest{})
	if !readOne() { // HeartBeatResponse
		os.Exit(1)
	}
	if *saveFormation != "" {
		parts := strings.SplitN(*saveFormation, ":", 3)
		if len(parts) != 3 {
			fmt.Println("bad -saveformation, want type:mainHero:identity@pos,...")
			os.Exit(1)
		}
		typ, _ := strconv.Atoi(parts[0])
		mainHero, _ := strconv.Atoi(parts[1])
		req := &pb.FormationSaveRequest{Type: int32(typ), MainHero: int32(mainHero)}
		for _, s := range strings.Split(parts[2], ",") {
			kv := strings.SplitN(s, "@", 2)
			if len(kv) != 2 {
				continue
			}
			id, _ := strconv.Atoi(kv[0])
			pos, _ := strconv.Atoi(kv[1])
			req.PosList = append(req.PosList, &pb.PbFormationPos{Identity: int32(id), Pos: int32(pos)})
		}
		send(req)
		if !readOne() {
			os.Exit(1)
		}
	}
	if *guide != "" {
		parts := strings.SplitN(*guide, ":", 2)
		if len(parts) == 2 {
			g, _ := strconv.Atoi(parts[0])
			s, _ := strconv.Atoi(parts[1])
			send(&pb.FinishGuideRequest{Group: int32(g), Step: int32(s)})
			if !readOne() {
				os.Exit(1)
			}
		}
	}
	if *levelUp != 0 {
		send(&pb.HeroLevelUpRequest{Identity: int32(*levelUp)})
		if !readUntil(700002) {
			os.Exit(1)
		}
	}
	if *awaken != "" {
		parts := strings.SplitN(*awaken, ":", 2)
		if len(parts) == 2 {
			identity, _ := strconv.Atoi(parts[0])
			req := &pb.HeroAwakenRequest{Identity: int32(identity)}
			if parts[1] != "" {
				for _, s := range strings.Split(parts[1], ",") {
					kv := strings.SplitN(s, "@", 2)
					if len(kv) != 2 {
						continue
					}
					id, _ := strconv.Atoi(kv[0])
					num, _ := strconv.ParseInt(kv[1], 10, 64)
					req.Items = append(req.Items, &pb.PbItem{Item: int32(id), Num: num})
				}
			}
			send(req)
			if !readUntil(700004) {
				os.Exit(1)
			}
		}
	}
	if *homeActivate != 0 {
		send(&pb.HomeBuildingActivateRequest{BuildingId: int32(*homeActivate)})
		if !readUntil(1500002) {
			os.Exit(1)
		}
	}
	if *homeLevelUp != 0 {
		send(&pb.HomeProducerLevelUpRequest{BuildingId: int32(*homeLevelUp)})
		if !readUntil(1500003) {
			os.Exit(1)
		}
	}
	if *homeTake != 0 {
		send(&pb.HomeTakeProduceRewardRequest{BuildingId: int32(*homeTake)})
		if !readUntil(1500004) {
			os.Exit(1)
		}
	}
	if *moreInfo {
		send(&pb.PlayerMoreInfoRequest{})
		if !readUntil(200011) { // PlayerMoreInfoResponse + DETAIL pushes + end
			os.Exit(1)
		}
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
