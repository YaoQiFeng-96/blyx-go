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

func printRanker(r *pb.PbRanker) string {
	if r == nil {
		return ""
	}
	return fmt.Sprintf("entityId=%d name=%s score=%d subScore=%d rank=%d head=%s dataLen=%d",
		r.GetEntityId(), r.GetName(), r.GetScore(), r.GetSubScore(), r.GetRank(), r.GetHead(), len(r.GetData()))
}

func printRankers(list []*pb.PbRanker) string {
	out := make([]string, 0, len(list))
	for _, r := range list {
		out = append(out, "{"+printRanker(r)+"}")
	}
	return strings.Join(out, ",")
}

func printPbItems(items []*pb.PbItem) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		parts = append(parts, fmt.Sprintf("%d x%d", it.GetItem(), it.GetNum()))
	}
	return strings.Join(parts, ",")
}

func printTasks(tasks []*pb.PbTask) string {
	parts := make([]string, 0, len(tasks))
	for _, t := range tasks {
		parts = append(parts, fmt.Sprintf("{id=%d progress=%d status=%d}", t.GetId(), t.GetProgress(), t.GetStatus()))
	}
	return strings.Join(parts, ",")
}

func printInt32s(list []int32) string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		out = append(out, strconv.FormatInt(int64(v), 10))
	}
	return "[" + strings.Join(out, ",") + "]"
}

func printFirstReaches(list []*pb.PbRankFirstReach) string {
	out := make([]string, 0, len(list))
	for _, f := range list {
		out = append(out, fmt.Sprintf("{id=%d playerId=%d nick=%s head=%s time=%d}",
			f.GetId(), f.GetPlayerId(), f.GetNick(), f.GetHead(), f.GetTime()))
	}
	return strings.Join(out, ",")
}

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
	seq := flag.String("seq", "", "semicolon-separated commands (battle/mainline e2e), e.g. enter:1:1000:1:0:1020001@1;zoneinfo:1;killall")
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
	var lastZone *pb.PbZone
	var lastAtk []*pb.PbSprite
	var lastBattleType int32
	printEndData := func(e *pb.PbBattleEndData) string {
		if e == nil {
			return "nil"
		}
		s := fmt.Sprintf("status=%v", e.GetStatus())
		if e.GetStatus() == pb.PbBattleEndStatus_WAIT_REVIVE {
			r := &pb.PbMainlineBattleResult{}
			if proto.Unmarshal(e.GetData(), r) == nil {
				s += fmt.Sprintf(" reviveNum=%d", r.GetReviveNum())
			}
		}
		if e.GetStatus() == pb.PbBattleEndStatus_WIN && lastBattleType == 6 {
			r := &pb.PbGoldenPigBattleResult{}
			if proto.Unmarshal(e.GetData(), r) == nil {
				rewards := make([]string, 0, len(r.GetRewards()))
				for _, t := range r.GetRewards() {
					rewards = append(rewards, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				s += fmt.Sprintf(" challengeNum=%d maxStage=%d freeTimes=%d rewards=[%s]",
					r.GetChallengeNum(), r.GetMaxStage(), r.GetFreeTimes(), strings.Join(rewards, ","))
			}
		}
		if e.GetStatus() == pb.PbBattleEndStatus_WIN && lastBattleType == 8 {
			r := &pb.PbVillageBattleResult{}
			if proto.Unmarshal(e.GetData(), r) == nil {
				rewards := make([]string, 0, len(r.GetRewards()))
				for _, t := range r.GetRewards() {
					rewards = append(rewards, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				heros := make([]string, 0, len(r.GetHeros()))
				for _, h := range r.GetHeros() {
					heros = append(heros, fmt.Sprintf("%d", h.GetIdentity()))
				}
				s += fmt.Sprintf(" level=%d buildNu=%d rewards=[%s] heros=[%s]",
					r.GetLevel(), r.GetBuildNu(), strings.Join(rewards, ","), strings.Join(heros, ","))
			}
		}
		if e.GetStatus() == pb.PbBattleEndStatus_WIN && lastBattleType == 7 {
			r := &pb.PbPurgatoryBattleResult{}
			if proto.Unmarshal(e.GetData(), r) == nil {
				rewards := make([]string, 0, len(r.GetRewards()))
				for _, t := range r.GetRewards() {
					rewards = append(rewards, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				s += fmt.Sprintf(" level=%d maxLevel=%d attr={attrId=%d value=%d} rewards=[%s]",
					r.GetLevel(), r.GetMaxLevel(), r.GetAttr().GetAttrId(), r.GetAttr().GetValue(), strings.Join(rewards, ","))
			}
		}
		if e.GetStatus() == pb.PbBattleEndStatus_WIN && lastBattleType >= 2 && lastBattleType <= 5 {
			r := &pb.PbTowerBattleResult{}
			if proto.Unmarshal(e.GetData(), r) == nil {
				rewards := make([]string, 0, len(r.GetRewards()))
				for _, t := range r.GetRewards() {
					rewards = append(rewards, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				s += fmt.Sprintf(" towerType=%d layer=%d rewards=[%s]",
					r.GetTowerType(), r.GetLayer(), strings.Join(rewards, ","))
			}
		}
		if e.GetStatus() == pb.PbBattleEndStatus_WIN && lastBattleType == 9 {
			r := &pb.PbDungeonBattleResult{}
			if proto.Unmarshal(e.GetData(), r) == nil {
				rewards := make([]string, 0, len(r.GetRewards()))
				for _, t := range r.GetRewards() {
					rewards = append(rewards, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				s += fmt.Sprintf(" dungeonId=%d rewards=[%s]", r.GetDungeonId(), strings.Join(rewards, ","))
			}
		}
		if (e.GetStatus() == pb.PbBattleEndStatus_WIN || e.GetStatus() == pb.PbBattleEndStatus_FAIL) && lastBattleType == 10 {
			r := &pb.PbArenaBattleResult{}
			if proto.Unmarshal(e.GetData(), r) == nil {
				s += fmt.Sprintf(" arenaBattleTime=%d score=%d", r.GetBattleTime(), r.GetScore())
			}
		}
		return s
	}
	printSprites := func(tag string, sprites []*pb.PbSprite) {
		for _, sp := range sprites {
			fmt.Printf("   %s: id=%d type=%v identity=%d level=%d configId=%d ctype=%d cx=%d cy=%d fogArea=%d rebornTime=%d maxHp=%d atk=%d\n",
				tag, sp.GetId(), sp.GetType(), sp.GetIdentity(), sp.GetLevel(), sp.GetConfigId(), sp.GetCtype(),
				sp.GetCx(), sp.GetCy(), sp.GetFogArea(), sp.GetRebornTime(), sp.GetBattleAttr().GetMaxHp(), sp.GetBattleAttr().GetAtk())
		}
	}
	printPbEquip := func(tag string, e *pb.PbEquip) {
		if e == nil {
			fmt.Printf("   %s: pbEquip=nil\n", tag)
			return
		}
		subs := make([]string, 0, len(e.GetSubAttrs()))
		for _, a := range e.GetSubAttrs() {
			subs = append(subs, fmt.Sprintf("{id=%d attrId=%d value=%d}", a.GetId(), a.GetAttrId(), a.GetValue()))
		}
		fmt.Printf("   %s: pbEquip={id=%d identity=%d lock=%v wear=%v appraise=%v score=%d subAttrs=%d [%s]}\n",
			tag, e.GetId(), e.GetIdentity(), e.GetLock(), e.GetWear(), e.GetAppraise(), e.GetScore(),
			len(e.GetSubAttrs()), strings.Join(subs, ","))
	}
	printHandbooks := func(tag string, list []*pb.PbHandbook) {
		books := make([]string, 0, len(list))
		for _, b := range list {
			ds := make([]string, 0, len(b.GetDetails()))
			for _, d := range b.GetDetails() {
				ds = append(ds, fmt.Sprintf("%d:%d:%d", d.GetIdentity(), d.GetLevel(), d.GetRewardLv()))
			}
			books = append(books, fmt.Sprintf("{identity=%d point=%d rewardLv=%d details=[%s] suits=%v}",
				b.GetIdentity(), b.GetPoint(), b.GetRewardLv(), strings.Join(ds, ","), b.GetSuits()))
		}
		fmt.Printf("   %s: handbooks=%d [%s]\n", tag, len(list), strings.Join(books, ","))
	}
	printEvilDetails := func(tag string, list []*pb.PbRefineEvilDetail) {
		parts := make([]string, 0, len(list))
		for _, d := range list {
			parts = append(parts, fmt.Sprintf("{pos=%d soul=%d status=%d start=%d end=%d}",
				d.GetPosition(), d.GetEvilSoulId(), d.GetStatus(), d.GetStartTime(), d.GetEndTime()))
		}
		fmt.Printf("   %s: details=%d [%s]\n", tag, len(list), strings.Join(parts, ","))
	}
	printXslbGifts := func(tag string, list []*pb.PbXianShiLiBao) {
		parts := make([]string, 0, len(list))
		for _, g := range list {
			parts = append(parts, fmt.Sprintf("%d:%v:%d", g.GetGiftId(), g.GetBuy(), g.GetEndTime()))
		}
		fmt.Printf("   %s: gifts=%d [%s]\n", tag, len(list), strings.Join(parts, ","))
	}
	printMails := func(tag string, list []*pb.PbMailData) {
		fmt.Printf("   %s: mails=%d\n", tag, len(list))
		for _, m := range list {
			attach := make([]string, 0, len(m.GetAttachment()))
			for _, a := range m.GetAttachment() {
				attach = append(attach, fmt.Sprintf("%d x%d", a.GetItem(), a.GetNum()))
			}
			fmt.Printf("     mail: id=%d template=%d read=%v receive=%v title=[%s] content=[%s] attach=[%s] sendTime=%d\n",
				m.GetId(), m.GetTemplateId(), m.GetRead(), m.GetReceive(),
				strings.Join(m.GetTitle(), "|"), strings.Join(m.GetContent(), "|"), strings.Join(attach, ","), m.GetSendTime())
		}
	}
	printRecruitSlots := func(list []*pb.PbRecruitSlot) string {
		parts := make([]string, 0, len(list))
		for _, sl := range list {
			parts = append(parts, fmt.Sprintf("{identity=%d fragment=%d score=%d take=%d multipleScore=%v}",
				sl.GetIdentity(), sl.GetFragment(), sl.GetScore(), sl.GetTake(), sl.GetMultipleScore()))
		}
		return strings.Join(parts, ",")
	}
	printArenaRanker := func(r *pb.PbArenaRanker) string {
		if r == nil {
			return "nil"
		}
		return fmt.Sprintf("{rank=%d playerId=%d nick=%q score=%d fighting=%d head=%q serverId=%d image=%d}",
			r.GetRank(), r.GetPlayerId(), r.GetNick(), r.GetScore(), r.GetFighting(), r.GetHead(), r.GetServerId(), r.GetImage())
	}
	printArenaRankers := func(list []*pb.PbArenaRanker) string {
		out := make([]string, 0, len(list))
		for _, r := range list {
			out = append(out, printArenaRanker(r))
		}
		return strings.Join(out, ",")
	}
	printArenaTop := func(list []*pb.PbArenaTopPlayer) string {
		out := make([]string, 0, len(list))
		for _, t := range list {
			out = append(out, fmt.Sprintf("{rank=%d playerId=%d nick=%q image=%d fighting=%d}",
				t.GetRank(), t.GetPlayerId(), t.GetNick(), t.GetImage(), t.GetFighting()))
		}
		return strings.Join(out, ",")
	}
	printArenaFighter := func(f *pb.PbArenaFighter) string {
		if f == nil {
			return "nil"
		}
		poss := make([]string, 0, len(f.GetHeroPoss()))
		for _, h := range f.GetHeroPoss() {
			poss = append(poss, fmt.Sprintf("%d@%d", h.GetIdentity(), h.GetPos()))
		}
		return fmt.Sprintf("{nick=%q score=%d fighting=%d heroPoss=[%s]}", f.GetNick(), f.GetScore(), f.GetFighting(), strings.Join(poss, ","))
	}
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
	readOneTimeout := func(timeout time.Duration) bool {
		_ = c.SetReadDeadline(time.Now().Add(timeout))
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
				eqs := make([]string, 0, len(r.GetEquips()))
				for _, e := range r.GetEquips() {
					eqs = append(eqs, fmt.Sprintf("{id=%d identity=%d lock=%v wear=%v appraise=%v score=%d sub=%d}",
						e.GetId(), e.GetIdentity(), e.GetLock(), e.GetWear(), e.GetAppraise(), e.GetScore(), len(e.GetSubAttrs())))
				}
				fmt.Printf("   BagInfoResponse: grids=[%s] resources=[%s] equips=%d equipList=[%s]\n",
					strings.Join(grids, ","), strings.Join(res, ","), len(r.GetEquips()), strings.Join(eqs, ","))
			}
		case 500002:
			r := &pb.ThingChangeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetThings()))
				for _, t := range r.GetThings() {
					item := fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum())
					// 装备奖励的 data 是 PbEquip（equip id 区间 3000000..3099999）
					if t.GetIdentity() >= 3000000 && t.GetIdentity() < 3100000 && len(t.GetData()) > 0 {
						pe := &pb.PbEquip{}
						if proto.Unmarshal(t.GetData(), pe) == nil && pe.GetIdentity() == t.GetIdentity() {
							item += fmt.Sprintf("{equipId=%d score=%d appraise=%v}", pe.GetId(), pe.GetScore(), pe.GetAppraise())
						}
					}
					things = append(things, item)
				}
				fmt.Printf("   ThingChangeMessage: showType=%d things=[%s]\n", r.GetShowType(), strings.Join(things, ","))
			}
		case 500003:
			fmt.Println("   BagUseItemResponse")
		case 500004:
			fmt.Println("   QuickBuyingResponse")
		case 2100501:
			r := &pb.XianShiLiBaoInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printXslbGifts("XianShiLiBaoInfoResponse", r.GetGiftDetail())
			}
		case 210001:
			fmt.Println("   GiftCodeUseResponse")
		case 3300001:
			r := &pb.LoginSignInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   LoginSignInfoResponse: login_day=%d open_server_day=%d sign_day=%d can_sign_day=%d\n",
					r.GetLoginDay(), r.GetOpenServerDay(), r.GetSignDay(), r.GetCanSignDay())
			}
		case 3300002:
			r := &pb.LoginSignTakeLoginRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   LoginSignTakeLoginRewardResponse: login_day=%d\n", r.GetLoginDay())
			}
		case 3300003:
			r := &pb.LoginSignTakeSignRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   LoginSignTakeSignRewardResponse: sign_day=%d take_sign=%v can_sign_day=%d\n",
					r.GetSignDay(), r.GetTakeSign(), r.GetCanSignDay())
			}
		case 3100001:
			r := &pb.VipInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				boosts := make([]string, 0, len(r.GetBoosts()))
				for _, b := range r.GetBoosts() {
					boosts = append(boosts, fmt.Sprintf("%d=%d", b.GetKey(), b.GetValue()))
				}
				fmt.Printf("   VipInfoResponse: privilege_id=%v vip_level_gift=%v boosts=[%s]\n",
					r.GetPrivilegeId(), r.GetVipLevelGift(), strings.Join(boosts, ","))
			}
		case 3100002:
			r := &pb.VipBuyGiftResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   VipBuyGiftResponse: vip_level=%d\n", r.GetVipLevel())
			}
		case 2100502:
			r := &pb.XianShiLiPushDetailMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				printXslbGifts("XianShiLiPushDetailMessage", r.GetGiftDetail())
			}
		case 300001:
			r := &pb.EnterBattleResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				lastAtk = r.GetHeroes()
				lastBattleType = r.GetBattleType()
				fmt.Printf("   EnterBattleResponse: battleType=%d mapId=%d mainHero=%d type=%d paramsLen=%d heroes=%d\n",
					r.GetBattleType(), r.GetMapId(), r.GetMainHero(), r.GetType(), len(r.GetBattleParams()), len(r.GetHeroes()))
				printSprites("hero", r.GetHeroes())
			}
		case 300002:
			r := &pb.EnterZoneResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   EnterZoneResponse: zoneId=%d\n", r.GetZoneId())
			}
		case 300003:
			r := &pb.ZoneInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				z := r.GetZone()
				lastZone = z
				fmt.Printf("   ZoneInfoResponse: zoneId=%d sprites=%d harvests=%d\n", z.GetZoneId(), len(z.GetSprites()), len(z.GetHarvests()))
				printSprites("sprite", z.GetSprites())
				for _, h := range z.GetHarvests() {
					fmt.Printf("   harvest: id=%d identity=%d ctype=%d cx=%d cy=%d fogArea=%d rebornTime=%d\n",
						h.GetId(), h.GetIdentity(), h.GetCtype(), h.GetCx(), h.GetCy(), h.GetFogArea(), h.GetRebornTime())
				}
				if z.GetAidSprite() != nil {
					printSprites("aid", []*pb.PbSprite{z.GetAidSprite()})
				}
				if z.GetRemoveSpriteId() != 0 {
					fmt.Printf("   ZoneRemoveSpriteId: %d\n", z.GetRemoveSpriteId())
				}
			}
		case 300006:
			r := &pb.BattleReviveResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				lastAtk = r.GetHeroes()
				fmt.Printf("   BattleReviveResponse: heroes=%d\n", len(r.GetHeroes()))
				printSprites("hero", r.GetHeroes())
			}
		case 300007:
			fmt.Println("   BattleGiveUpResponse")
		case 300008:
			r := &pb.BattleKillSpriteResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   BattleKillSpriteResponse: serial=%d sprites=%d endData={%s}\n", r.GetSerialId(), len(r.GetSprites()), printEndData(r.GetEndData()))
				for _, sp := range r.GetSprites() {
					drops := make([]string, 0, len(sp.GetDrops()))
					for _, d := range sp.GetDrops() {
						drops = append(drops, fmt.Sprintf("%d x%d", d.GetItem(), d.GetNum()))
					}
					if sp.GetBook() != 0 {
						fmt.Printf("   killSprite: id=%d rebornTime=%d hasBox=%v book=%d drops=[%s]\n",
							sp.GetId(), sp.GetRebornTime(), sp.GetHasBox(), sp.GetBook(), strings.Join(drops, ","))
					} else {
						fmt.Printf("   killSprite: id=%d rebornTime=%d hasBox=%v drops=[%s]\n",
							sp.GetId(), sp.GetRebornTime(), sp.GetHasBox(), strings.Join(drops, ","))
					}
				}
			}
		case 300011:
			r := &pb.BattleRebornSpriteResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   BattleRebornSpriteResponse: sprites=%d\n", len(r.GetSprites()))
				printSprites("reborn", r.GetSprites())
			}
		case 300012:
			r := &pb.BattleSettleResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   BattleSettleResponse: endData={%s}\n", printEndData(r.GetEndData()))
			}
		case 300101:
			r := &pb.SwitchBattleHeroResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				lastAtk = r.GetHeroes()
				fmt.Printf("   SwitchBattleHeroResponse: mainHero=%d heroes=%d\n", r.GetMainHero(), len(r.GetHeroes()))
				printSprites("hero", r.GetHeroes())
			}
		case 1300001:
			r := &pb.PlayerTaskChangeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				ts := make([]string, 0, len(r.GetTasks()))
				for _, t := range r.GetTasks() {
					ts = append(ts, fmt.Sprintf("{id=%d progress=%d status=%d}", t.GetId(), t.GetProgress(), t.GetStatus()))
				}
				fmt.Printf("   PlayerTaskChangeMessage: systemType=%d tasks=[%s]\n", r.GetTaskSystemType(), strings.Join(ts, ","))
			}
		case 1100002:
			r := &pb.OpenFunctionMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   OpenFunctionMessage: openFunctionId=%d\n", r.GetOpenFunctionId())
			}
		case 400004:
			r := &pb.MainlineFogOpenResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				pay := make([]string, 0, len(r.GetOpeningFog().GetPay()))
				for _, p := range r.GetOpeningFog().GetPay() {
					pay = append(pay, fmt.Sprintf("%d#%d", p.GetItem(), p.GetNum()))
				}
				fmt.Printf("   MainlineFogOpenResponse: unlockFog=%d openingFog={id=%d pay=[%s]}\n", r.GetUnlockFog(), r.GetOpeningFog().GetId(), strings.Join(pay, ","))
			}
		case 400005:
			r := &pb.MainlineTeleportOpenResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineTeleportOpenResponse: unlockTeleport=%d openingTeleport=%v\n", r.GetUnlockTeleport(), r.GetOpeningTeleport() != nil)
			}
		case 400006:
			r := &pb.MainlineNpcOpenResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetReceipt().GetThings()))
				for _, t := range r.GetReceipt().GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				pay := make([]string, 0, len(r.GetOpeningNpc().GetPay()))
				for _, p := range r.GetOpeningNpc().GetPay() {
					pay = append(pay, fmt.Sprintf("%d#%d", p.GetItem(), p.GetNum()))
				}
				fmt.Printf("   MainlineNpcOpenResponse: unlockNpc=%d openingNpc=%v pay=[%s] receipt=[%s]\n",
					r.GetUnlockNpc(), r.GetOpeningNpc() != nil, strings.Join(pay, ","), strings.Join(things, ","))
			}
		case 400007:
			r := &pb.MainlineSetPortalResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineSetPortalResponse: portalX=%d portalY=%d\n", r.GetPortalX(), r.GetPortalY())
			}
		case 400008:
			r := &pb.MainlineUsePortalResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineUsePortalResponse: portalX=%d portalY=%d\n", r.GetPortalX(), r.GetPortalY())
			}
		case 400010:
			r := &pb.MainlineHarvestResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineHarvestResponse: zoneId=%d harvestId=%d rebornTime=%d\n", r.GetZoneId(), r.GetHarvestId(), r.GetRebornTime())
			}
		case 400011:
			r := &pb.MainlineTaskRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineTaskRewardResponse: task={id=%d progress=%d status=%d}\n",
					r.GetTask().GetId(), r.GetTask().GetProgress(), r.GetTask().GetStatus())
			}
		case 400013:
			r := &pb.MainlineBoxInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				b := r.GetTreasureBox()
				fmt.Printf("   MainlineBoxInfoResponse: boxType=%d disappearTime=%d boxArg=%d leftBoxNum=%d\n",
					b.GetBoxType(), b.GetDisappearTime(), b.GetBoxArg(), r.GetLeftBoxNum())
			}
		case 400014:
			fmt.Println("   MainlineTakeBoxResponse")
		case 400015:
			r := &pb.MainlineRefreshBoxResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineRefreshBoxResponse: nextBoxTime=%d hasBox=%v\n", r.GetNextBoxTime(), r.GetHasBox())
			}
		case 400016:
			r := &pb.MainlineStartCampResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineStartCampResponse: campAdvEndTime=%d\n", r.GetCampAdvEndTime())
			}
		case 400017:
			r := &pb.MainlineEndCampResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetThings()))
				for _, t := range r.GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				fmt.Printf("   MainlineEndCampResponse: currCampTime=%d things=[%s]\n", r.GetCurrCampTime(), strings.Join(things, ","))
			}
		case 400018:
			fmt.Println("   MainlineChallengeBossResponse")
		case 400019:
			r := &pb.MainlineOpenCampAdvResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineOpenCampAdvResponse: campAdvEndTime=%d campAdvNum=%d\n", r.GetCampAdvEndTime(), r.GetCampAdvNum())
			}
		case 400020:
			r := &pb.MainlineKillMonsterNumResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineKillMonsterNumResponse: killNum=%d\n", r.GetKillNum())
			}
		case 400022:
			r := &pb.MainlineTakeHangRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetReceipt().GetThings()))
				for _, t := range r.GetReceipt().GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				fmt.Printf("   MainlineTakeHangRewardResponse: hangTime=%d receipt=[%s]\n", r.GetHangTime(), strings.Join(things, ","))
			}
		case 400023:
			r := &pb.MainlineTimeBoxFarawayResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineTimeBoxFarawayResponse: nextBoxTime=%d\n", r.GetNextBoxTime())
			}
		case 400024:
			r := &pb.MainlineOpenNextMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MainlineOpenNextMessage: currSceneId=%d currOpenNext=%v newScene={id=%d maxStage=%d}\n",
					r.GetCurrSceneId(), r.GetCurrOpenNext(), r.GetNewScene().GetSceneId(), r.GetNewScene().GetMaxStage())
			}
		case 1200002:
			r := &pb.EquipWearInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   EquipWearInfoResponse: equip_id=%v fighting=%d equipFighting=%d\n",
					r.GetEquipId(), r.GetFighting(), r.GetEquipFighting())
			}
		case 1200003:
			r := &pb.EquipChangeResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   EquipChangeResponse: equipId=%d fighting=%d equipFighting=%d\n",
					r.GetEquipId(), r.GetFighting(), r.GetEquipFighting())
			}
		case 1200004:
			r := &pb.EquipVerifyResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printPbEquip("EquipVerifyResponse", r.GetPbEquip())
			}
		case 1200005:
			r := &pb.EquipLockResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   EquipLockResponse: equipId=%d lock=%v\n", r.GetEquipId(), r.GetLock())
			}
		case 1200006:
			r := &pb.EquipOneClickResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   EquipOneClickResponse: equip_id=%v fighting=%d equipFighting=%d\n",
					r.GetEquipId(), r.GetFighting(), r.GetEquipFighting())
			}
		case 1200007:
			r := &pb.EquipSalvageResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   EquipSalvageResponse: equipId=%d\n", r.GetEquipId())
			}
		case 1200008:
			r := &pb.EquipBatchSalvageResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   EquipBatchSalvageResponse: equips=%v\n", r.GetEquips())
			}
		case 900001:
			r := &pb.TrainingCampInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   TrainingCampInfoResponse: trainLevel=%d expertTrainLevel=%d maxPeoples=%d\n",
					r.GetTrainLevel(), r.GetExpertTrainLevel(), r.GetMaxPeoples())
			}
		case 900002:
			r := &pb.TrainingCampActivateTalentResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   TrainingCampActivateTalentResponse: trainLevel=%d expertTrainLevel=%d maxPeoples=%d\n",
					r.GetTrainLevel(), r.GetExpertTrainLevel(), r.GetMaxPeoples())
			}
		case 3900001:
			r := &pb.HandbookInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printHandbooks("HandbookInfoResponse", r.GetHandbooks())
			}
		case 3900002:
			r := &pb.HandbookLevelUpResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printHandbooks("HandbookLevelUpResponse", r.GetHandbooks())
			}
		case 3900003:
			r := &pb.HandbookTakeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HandbookTakeRewardResponse: bookIdentity=%d rewardLv=%d\n", r.GetBookIdentity(), r.GetRewardLv())
			}
		case 3900004:
			r := &pb.HandbookIdentityRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HandbookIdentityRewardResponse: bookIdentity=%d eleIdentity=%d rewardLv=%d point=%d\n",
					r.GetBookIdentity(), r.GetEleIdentity(), r.GetRewardLv(), r.GetPoint())
			}
		case 3900005:
			r := &pb.HandbookSuitActiveResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HandbookSuitActiveResponse: suitId=%d\n", r.GetSuitId())
			}
		case 2500001:
			r := &pb.RefineEvilInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printEvilDetails("RefineEvilInfoResponse", r.GetRefineEvilDetail())
				evils := make([]string, 0, len(r.GetEvils()))
				for _, e := range r.GetEvils() {
					evils = append(evils, fmt.Sprintf("{identity=%d level=%d fragment=%d}", e.GetIdentity(), e.GetLevel(), e.GetFragment()))
				}
				fmt.Printf("     evils=%d [%s] speedUpTime=%d\n", len(r.GetEvils()), strings.Join(evils, ","), r.GetSpeedUpTime())
			}
		case 2500002:
			r := &pb.RefineEvilSoulResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				d := r.GetRefineEvilDetail()
				fmt.Printf("   RefineEvilSoulResponse: detail={pos=%d soul=%d start=%d end=%d}\n",
					d.GetPosition(), d.GetEvilSoulId(), d.GetStartTime(), d.GetEndTime())
			}
		case 2500003:
			r := &pb.RefineEvilRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printEvilDetails("RefineEvilRewardResponse", r.GetRefineEvilDetail())
				things := make([]string, 0, len(r.GetReceipt().GetThings()))
				for _, t := range r.GetReceipt().GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				fmt.Printf("     receipt=[%s]\n", strings.Join(things, ","))
			}
		case 2500004:
			r := &pb.RefineEvilOnclickResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printEvilDetails("RefineEvilOnclickResponse", r.GetRefineEvilDetail())
			}
		case 2500005:
			r := &pb.RefineEvilUpLevelResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				e := r.GetEvil()
				fmt.Printf("   RefineEvilUpLevelResponse: evil={identity=%d level=%d fragment=%d}\n",
					e.GetIdentity(), e.GetLevel(), e.GetFragment())
			}
		case 2500006:
			r := &pb.RefineEvilSpeedUpResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printEvilDetails("RefineEvilSpeedUpResponse", r.GetRefineEvilDetail())
			}
		case 600001:
			r := &pb.MailInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				printMails("MailInfoResponse", r.GetMails())
			}
		case 600002:
			r := &pb.MailReceiveOneResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MailReceiveOneResponse: id=%d receive=%v\n", r.GetId(), r.GetReceive())
			}
		case 600003:
			r := &pb.MailReceiveBatchResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetThings()))
				for _, t := range r.GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				fmt.Printf("   MailReceiveBatchResponse: ids=%v hasFull=%v things=[%s]\n",
					r.GetIds(), r.GetHasFull(), strings.Join(things, ","))
			}
		case 600004:
			r := &pb.MailDeleteBatchResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MailDeleteBatchResponse: ids=%v\n", r.GetIds())
			}
		case 600005:
			r := &pb.MailDeleteOneResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MailDeleteOneResponse: id=%d\n", r.GetId())
			}
		case 600006:
			r := &pb.MailReadResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MailReadResponse: id=%d read=%v\n", r.GetId(), r.GetRead())
			}
		case 600007:
			r := &pb.MailPushMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				printMails("MailPushMessage", r.GetMails())
			}
		case 1400001:
			r := &pb.DailyWeeklyInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				dt := make([]string, 0, len(r.GetDailyTasks()))
				for _, t := range r.GetDailyTasks() {
					dt = append(dt, fmt.Sprintf("{id=%d progress=%d status=%d}", t.GetId(), t.GetProgress(), t.GetStatus()))
				}
				wt := make([]string, 0, len(r.GetWeeklyTasks()))
				for _, t := range r.GetWeeklyTasks() {
					wt = append(wt, fmt.Sprintf("{id=%d progress=%d status=%d}", t.GetId(), t.GetProgress(), t.GetStatus()))
				}
				fmt.Printf("   DailyWeeklyInfoResponse: dayPoints=%d weekPoints=%d dayReward=%v weekReward=%v dailyReset=%d weeklyReset=%d dailyTasks=[%s] weeklyTasks=[%s]\n",
					r.GetDayPoints(), r.GetWeekPoints(), r.GetDayPointReward(), r.GetWeekPointReward(),
					r.GetDailyResetTime(), r.GetWeeklyResetTime(), strings.Join(dt, ","), strings.Join(wt, ","))
			}
		case 1400002:
			r := &pb.DailyWeeklyRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ts := make([]string, 0, len(r.GetTasks()))
				for _, t := range r.GetTasks() {
					ts = append(ts, fmt.Sprintf("{id=%d progress=%d status=%d}", t.GetId(), t.GetProgress(), t.GetStatus()))
				}
				fmt.Printf("   DailyWeeklyRewardResponse: type=%d points=%d tasks=[%s]\n", r.GetType(), r.GetPoints(), strings.Join(ts, ","))
			}
		case 1400003:
			r := &pb.DailyWeeklyBoxResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   DailyWeeklyBoxResponse: type=%d boxNums=%v\n", r.GetType(), r.GetBoxNums())
			}
		case 3700001:
			r := &pb.AchievementInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ts := make([]string, 0, len(r.GetTasks()))
				for _, t := range r.GetTasks() {
					ts = append(ts, fmt.Sprintf("{id=%d progress=%d status=%d}", t.GetId(), t.GetProgress(), t.GetStatus()))
				}
				fmt.Printf("   AchievementInfoResponse: point=%d pointRewardId=%d overTasks=%v tasks=[%s]\n",
					r.GetPoint(), r.GetPointRewardId(), r.GetOverTasks(), strings.Join(ts, ","))
			}
		case 3700002:
			r := &pb.AchievementTaskRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				next := ""
				if t := r.GetNextTask(); t != nil {
					next = fmt.Sprintf("{id=%d progress=%d status=%d}", t.GetId(), t.GetProgress(), t.GetStatus())
				}
				fmt.Printf("   AchievementTaskRewardResponse: taskId=%d nextTask=%s\n", r.GetTaskId(), next)
			}
		case 3700003:
			r := &pb.AchievementPointRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   AchievementPointRewardResponse: pointRewardId=%d\n", r.GetPointRewardId())
			}
		case 3600001:
			r := &pb.ChatChannelInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ds := make([]string, 0, len(r.GetChatDatas()))
				for _, d := range r.GetChatDatas() {
					ds = append(ds, fmt.Sprintf("{id=%d speakerId=%d nick=%q head=%q sex=%d content=%q vip=%d level=%d time=%d}",
						d.GetId(), d.GetSpeakerId(), d.GetSpeakerNick(), d.GetHead(), d.GetSex(), d.GetContent(), d.GetVipLevel(), d.GetLevel(), d.GetTime()))
				}
				fmt.Printf("   ChatChannelInfoResponse: channel=%d targetId=%d cd=%d datas=[%s]\n",
					r.GetChannel(), r.GetTargetId(), r.GetChatCd(), strings.Join(ds, ","))
			}
		case 3600002:
			r := &pb.ChatToResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ChatToResponse: channel=%d cd=%d\n", r.GetChannel(), r.GetChatCd())
			}
		case 3600003:
			r := &pb.ChatToMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				d := r.GetChatData()
				fmt.Printf("   ChatToMessage: channel=%d targetId=%d data={id=%d speakerId=%d nick=%q head=%q sex=%d content=%q vip=%d level=%d time=%d}\n",
					r.GetChannel(), r.GetTargetId(), d.GetId(), d.GetSpeakerId(), d.GetSpeakerNick(), d.GetHead(), d.GetSex(), d.GetContent(), d.GetVipLevel(), d.GetLevel(), d.GetTime())
			}
		case 3800001:
			r := &pb.ArenaTopInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ArenaTopInfoResponse: top_players=[%s]\n", printArenaTop(r.GetTopPlayers()))
			}
		case 3800002:
			r := &pb.ArenaResumeInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ArenaResumeInfoResponse: rank=%d score=%d settleTime=%d\n", r.GetRank(), r.GetScore(), r.GetSettleTime())
			}
		case 3800003:
			r := &pb.ArenaInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ArenaInfoResponse: top=[%s] myRank=%s competitors=[%s] challengeNum=%d buyNum=%d refreshTime=%d\n",
					printArenaTop(r.GetTopPlayers()), printArenaRanker(r.GetMyRank()), printArenaRankers(r.GetCompetitors()),
					r.GetChallengeNum(), r.GetBuyNum(), r.GetRefreshTime())
			}
		case 3800004:
			r := &pb.ArenaChallengeResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ArenaChallengeResponse: attacker=%s defender=%s\n",
					printArenaFighter(r.GetAttacker()), printArenaFighter(r.GetDefender()))
			}
		case 3810007:
			// Java quirk: PlayerToOtherResponseMessage writes ArenaChallengeResponse
			// data under wrapper.protoId (3810007).
			r := &pb.ArenaChallengeResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ArenaChallengeResponse(jump): attacker=%s defender=%s\n",
					printArenaFighter(r.GetAttacker()), printArenaFighter(r.GetDefender()))
			}
		case 3800005:
			r := &pb.ArenaRefreshResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ArenaRefreshResponse: competitors=[%s]\n", printArenaRankers(r.GetCompetitors()))
			}
		case 3800006:
			r := &pb.ArenaRecordResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				rs := make([]string, 0, len(r.GetRecords()))
				for _, rec := range r.GetRecords() {
					rs = append(rs, fmt.Sprintf("{playerId=%d nick=%q head=%q battleTime=%d result=%d score=%d}",
						rec.GetPlayerId(), rec.GetNick(), rec.GetHead(), rec.GetBattleTime(), rec.GetResult(), rec.GetScore()))
				}
				fmt.Printf("   ArenaRecordResponse: type=%d records=[%s]\n", r.GetType(), strings.Join(rs, ","))
			}
		case 2400001:
			r := &pb.ExchangeShopInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				shops := make([]string, 0, len(r.GetShops()))
				for _, s := range r.GetShops() {
					ps := make([]string, 0, len(s.GetProducts()))
					for _, p := range s.GetProducts() {
						ps = append(ps, fmt.Sprintf("{id=%d bought=%d free=%d adv=%d}", p.GetProductId(), p.GetBoughtNum(), p.GetFreeNum(), p.GetAdvNum()))
					}
					shops = append(shops, fmt.Sprintf("{shopId=%d round=%d resetTime=%d products=[%s]}", s.GetShopId(), s.GetRound(), s.GetResetTime(), strings.Join(ps, ",")))
				}
				fmt.Printf("   ExchangeShopInfoResponse: openDay=%d shops=[%s]\n", r.GetOpenDay(), strings.Join(shops, ","))
			}
		case 2400002:
			r := &pb.ExchangeShopExchangeResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetReceipt().GetThings()))
				for _, t := range r.GetReceipt().GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				p := r.GetProduct()
				fmt.Printf("   ExchangeShopExchangeResponse: shopId=%d exchangeNum=%d product={id=%d bought=%d free=%d adv=%d} receipt=[%s]\n",
					r.GetShopId(), r.GetExchangeNum(), p.GetProductId(), p.GetBoughtNum(), p.GetFreeNum(), p.GetAdvNum(), strings.Join(things, ","))
			}
		case 3400001:
			r := &pb.PrivilegeNormalInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ps := make([]string, 0, len(r.GetPrivileges()))
				for _, p := range r.GetPrivileges() {
					ps = append(ps, fmt.Sprintf("{id=%d rewarded=%v endTime=%d}", p.GetId(), p.GetRewarded(), p.GetEndTime()))
				}
				fmt.Printf("   PrivilegeNormalInfoResponse: exp_pool=%d privileges=[%s]\n",
					r.GetExpPool(), strings.Join(ps, ","))
			}
		case 3400002:
			r := &pb.PrivilegeNormalTakeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   PrivilegeNormalTakeRewardResponse: privilege_id=%d\n", r.GetPrivilegeId())
			}
		case 3400003:
			r := &pb.PrivilegeNormalTakeExpResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   PrivilegeNormalTakeExpResponse: exp_pool=%d\n", r.GetExpPool())
			}
		case 3400004:
			r := &pb.PrivilegeNormalRechargeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				if p := r.GetPrivilege(); p != nil {
					fmt.Printf("   PrivilegeNormalRechargeMessage: privilege={id=%d rewarded=%v endTime=%d}\n",
						p.GetId(), p.GetRewarded(), p.GetEndTime())
				}
			}
		case 1700001:
			r := &pb.GoldenPigInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   GoldenPigInfoResponse: challenge_num=%d max_stage=%d daily_time=%d\n",
					r.GetChallengeNum(), r.GetMaxStage(), r.GetDailyTime())
			}
		case 1800001:
			r := &pb.TowerInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   TowerInfoResponse: normal_layer=%d strength_layer=%d agility_layer=%d wisdom_layer=%d\n",
					r.GetNormalLayer(), r.GetStrengthLayer(), r.GetAgilityLayer(), r.GetWisdomLayer())
			}
		case 2200001:
			r := &pb.DungeonInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ids := make([]string, 0, len(r.GetNormalDungeons()))
				for _, id := range r.GetNormalDungeons() {
					ids = append(ids, fmt.Sprintf("%d", id))
				}
				fmt.Printf("   DungeonInfoResponse: normal_dungeons=[%s]\n", strings.Join(ids, ","))
			}
		case 2700001:
			r := &pb.VillageInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   VillageInfoResponse: level=%d today_times=%d next_reset_time=%d\n",
					r.GetLevel(), r.GetTodayTimes(), r.GetNextResetTime())
			}
		case 2700002:
			fmt.Println("   VillageSweepResponse")
		case 2700003:
			r := &pb.VillageConfirmHeroResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   VillageConfirmHeroResponse: hero_id=%d sprite=%v\n",
					r.GetHeroId(), r.GetSprite() != nil)
				printSprites("aid", []*pb.PbSprite{r.GetSprite()})
			}
		case 2700004:
			r := &pb.VillageBuildResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   VillageBuildResponse: build_num=%d\n", r.GetBuildNum())
			}
		case 2600001:
			r := &pb.PurgatoryInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				attrs := make([]string, 0, len(r.GetAttrs()))
				for _, a := range r.GetAttrs() {
					attrs = append(attrs, fmt.Sprintf("{level=%d attrId=%d value=%d}",
						a.GetLevel(), a.GetPbAttr().GetAttrId(), a.GetPbAttr().GetValue()))
				}
				fmt.Printf("   PurgatoryInfoResponse: level=%d free_times=%d times=%d attrs=[%s] next_reset_time=%d\n",
					r.GetLevel(), r.GetFreeTimes(), r.GetTimes(), strings.Join(attrs, ","), r.GetNextResetTime())
			}
		case 2600002:
			r := &pb.PurgatoryBuyPlusTimesResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   PurgatoryBuyPlusTimesResponse: times=%d\n", r.GetTimes())
			}
		case 2600003:
			r := &pb.PurgatoryRefineResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   PurgatoryRefineResponse: attr={attrId=%d value=%d}\n",
					r.GetAttr().GetAttrId(), r.GetAttr().GetValue())
			}
		case 2600004:
			r := &pb.PurgatoryConfirmResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   PurgatoryConfirmResponse: attr={attrId=%d value=%d}\n",
					r.GetAttr().GetAttrId(), r.GetAttr().GetValue())
			}
		case 2600005:
			r := &pb.PurgatoryBuyRefineItemResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   PurgatoryBuyRefineItemResponse: rewards={item=%d num=%d}\n",
					r.GetRewards().GetItem(), r.GetRewards().GetNum())
			}
		case 1900001:
			r := &pb.RechargeInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ids := make([]string, 0, len(r.GetProductIds()))
				for _, id := range r.GetProductIds() {
					ids = append(ids, strconv.Itoa(int(id)))
				}
				fmt.Printf("   RechargeInfoResponse: product_ids=[%s]\n", strings.Join(ids, ","))
			}
		case 1900002:
			r := &pb.RechargeOrderResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   RechargeOrderResponse: productId=%d orderId=%s extraInfo=%s channelIdentity=%s rechargeDataLen=%d\n",
					r.GetProductId(), r.GetOrderId(), r.GetExtraInfo(), r.GetChannelIdentity(), len(r.GetRechargeData()))
			}
		case 1900003:
			fmt.Printf("   RechargeVoucherOrderResponse: {}\n")
		case 1900004:
			r := &pb.RechargeGivingMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				things := make([]string, 0, len(r.GetThings()))
				for _, t := range r.GetThings() {
					things = append(things, fmt.Sprintf("%d x%d", t.GetIdentity(), t.GetNum()))
				}
				fmt.Printf("   RechargeGivingMessage: productId=%d things=[%s]\n", r.GetProductId(), strings.Join(things, ","))
			}
		case 2800001:
			r := &pb.FirstRechargeInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				parts := make([]string, 0, len(r.GetRechargeData()))
				for _, d := range r.GetRechargeData() {
					parts = append(parts, fmt.Sprintf("{rechargeId=%d rewardDay=%d canTakeDay=%d}", d.GetRechargeId(), d.GetRewardDay(), d.GetCanTakeDay()))
				}
				fmt.Printf("   FirstRechargeInfoResponse: daily_time=%d recharge_data=[%s]\n", r.GetDailyTime(), strings.Join(parts, ","))
			}
		case 2800002:
			r := &pb.FirstRechargeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				d := r.GetRechargeData()
				if d != nil {
					fmt.Printf("   FirstRechargeRewardResponse: rechargeData={rechargeId=%d rewardDay=%d canTakeDay=%d}\n", d.GetRechargeId(), d.GetRewardDay(), d.GetCanTakeDay())
				} else {
					fmt.Printf("   FirstRechargeRewardResponse: rechargeData=null\n")
				}
			}
		case 2800003:
			r := &pb.FirstRechargePushMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				d := r.GetRechargeData()
				if d != nil {
					fmt.Printf("   FirstRechargePushMessage: rechargeData={rechargeId=%d rewardDay=%d canTakeDay=%d}\n", d.GetRechargeId(), d.GetRewardDay(), d.GetCanTakeDay())
				} else {
					fmt.Printf("   FirstRechargePushMessage: rechargeData=null\n")
				}
			}
		case 2900001:
			r := &pb.DayRechargeInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ids := make([]string, 0, len(r.GetDayRecharge()))
				for _, id := range r.GetDayRecharge() {
					ids = append(ids, strconv.Itoa(int(id)))
				}
				fmt.Printf("   DayRechargeInfoResponse: buy_all=%v day_recharge=[%s] free_reward=%v buy_round=%d\n",
					r.GetBuyAll(), strings.Join(ids, ","), r.GetFreeReward(), r.GetBuyRound())
			}
		case 2900002:
			r := &pb.DayRechargeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   DayRechargeRewardResponse: free_reward=%v\n", r.GetFreeReward())
			}
		case 2900003:
			r := &pb.DayRechargeBuyMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				ids := make([]string, 0, len(r.GetDayRecharge()))
				for _, id := range r.GetDayRecharge() {
					ids = append(ids, strconv.Itoa(int(id)))
				}
				fmt.Printf("   DayRechargeBuyMessage: buy_all=%v day_recharge=[%s] buy_round=%d\n",
					r.GetBuyAll(), strings.Join(ids, ","), r.GetBuyRound())
			}
		case 1600001:
			r := &pb.RecruitInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   RecruitInfoResponse: stage=%d stageNum=%d refreshTime=%d discountNum=%d adFreeNum=%d multiple=%d activateFlag=%v totalNum=%d recruitPoint=%d slots=[%s]\n",
					r.GetStage(), r.GetStageNum(), r.GetRefreshTime(), r.GetDiscountNum(), r.GetAdFreeNum(),
					r.GetMultiple(), r.GetActivateFlag(), r.GetTotalNum(), r.GetRecruitPoint(), printRecruitSlots(r.GetSlots()))
			}
		case 1600002:
			r := &pb.RecruitHeroResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   RecruitHeroResponse: multiple=%d discountNum=%d stage=%d stageNum=%d totalNum=%d recruitPoint=%d slot=[%s]\n",
					r.GetMultiple(), r.GetDiscountNum(), r.GetStage(), r.GetStageNum(), r.GetTotalNum(),
					r.GetRecruitPoint(), printRecruitSlots(r.GetSlot()))
			}
		case 1600003:
			r := &pb.RecruitRefreshResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   RecruitRefreshResponse: refreshTime=%d multiple=%d adFreeNum=%d stage=%d stageNum=%d slots=[%s]\n",
					r.GetRefreshTime(), r.GetMultiple(), r.GetAdFreeNum(), r.GetStage(), r.GetStageNum(),
					printRecruitSlots(r.GetSlots()))
			}
		case 3000001:
			r := &pb.TreasureInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				shops := make([]string, 0, len(r.GetRechargeShops()))
				for _, s := range r.GetRechargeShops() {
					prods := make([]string, 0, len(s.GetProduct()))
					for _, p := range s.GetProduct() {
						prods = append(prods, fmt.Sprintf("%d:%d", p.GetKey(), p.GetValue()))
					}
					shops = append(shops, fmt.Sprintf("{shopId=%d period=%d resetTime=%d product=[%s]}",
						s.GetShopId(), s.GetPeriod(), s.GetResetTime(), strings.Join(prods, ",")))
				}
				fmt.Printf("   TreasureInfoResponse: serverOpenDay=%d recharge_shops=[%s]\n", r.GetServerOpenDay(), strings.Join(shops, ","))
			}
		case 3000002:
			r := &pb.TreasureBuyMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   TreasureBuyMessage: shopId=%d product=%d:%d\n", r.GetShopId(), r.GetProduct().GetKey(), r.GetProduct().GetValue())
			}
		case 3000003:
			r := &pb.TreasureTakeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   TreasureTakeRewardResponse: shopId=%d product=%d:%d\n", r.GetShopId(), r.GetProduct().GetKey(), r.GetProduct().GetValue())
			}
		case 2300001:
			r := &pb.RankResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   RankResponse: rankType=%d page=%d rewardId=%s achieveId=%d rankList=[%s] selfRank={%s} firstReaches=[%s]\n",
					r.GetRankType(), r.GetPage(), printInt32s(r.GetRewardId()), r.GetAchieveId(),
					printRankers(r.GetRankList()), printRanker(r.GetSelfRank()), printFirstReaches(r.GetFirstReaches()))
			}
		case 2300002:
			r := &pb.RankRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   RankRewardResponse: rankType=%d rewardId=%s\n", r.GetRankType(), printInt32s(r.GetRewardId()))
			}
		case 2300003:
			r := &pb.RankInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				infos := make([]string, 0, len(r.GetRankInfos()))
				for _, i := range r.GetRankInfos() {
					infos = append(infos, fmt.Sprintf("{rankType=%d achieveId=%d rewardId=%s}", i.GetRankType(), i.GetAchieveId(), printInt32s(i.GetRewardId())))
				}
				fmt.Printf("   RankInfoResponse: rank_infos=[%s]\n", strings.Join(infos, ","))
			}
		case 2300004:
			r := &pb.RankRewardPushMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   RankRewardPushMessage: rankType=%d achieveId=%d firstReaches=[%s]\n",
					r.GetRankType(), r.GetAchieveId(), printFirstReaches(r.GetFirstReaches()))
			}
		case 2100001:
			r := &pb.PromotionInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				cs := make([]string, 0, len(r.GetPromotionControls()))
				for _, c := range r.GetPromotionControls() {
					cs = append(cs, fmt.Sprintf("{typeId=%d stage=%d start=%d still=%d end=%d red=%v}",
						c.GetTypeId(), c.GetStage(), c.GetStartTime(), c.GetStillTime(), c.GetEndTime(), c.GetRedPoint()))
				}
				fmt.Printf("   PromotionInfoResponse: controls=[%s]\n", strings.Join(cs, ","))
			}
		case 2100003:
			r := &pb.PromotionRedPointMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   PromotionRedPointMessage: typeId=%d redPoint=%v\n", r.GetTypeId(), r.GetRedPoint())
			}
		case 2100401:
			r := &pb.TongTianTaTeQuanResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				ds := make([]string, 0, len(r.GetDetails()))
				for _, d := range r.GetDetails() {
					ds = append(ds, fmt.Sprintf("{towerType=%d round=%d openHigh=%v normalLv=%d highLv=%d}",
						d.GetTowerType(), d.GetRound(), d.GetOpenHigh(), d.GetNormalRewardLv(), d.GetHighRewardLv()))
				}
				fmt.Printf("   TongTianTaTeQuanResponse: details=[%s]\n", strings.Join(ds, ","))
			}
		case 2100402:
			r := &pb.TTTTQTakeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				d := r.GetDetail()
				fmt.Printf("   TTTTQTakeRewardResponse: detail={towerType=%d round=%d openHigh=%v normalLv=%d highLv=%d}\n",
					d.GetTowerType(), d.GetRound(), d.GetOpenHigh(), d.GetNormalRewardLv(), d.GetHighRewardLv())
			}
		case 2100403:
			r := &pb.TTTTQRechargeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				d := r.GetDetail()
				fmt.Printf("   TTTTQRechargeMessage: detail={towerType=%d round=%d openHigh=%v normalLv=%d highLv=%d}\n",
					d.GetTowerType(), d.GetRound(), d.GetOpenHigh(), d.GetNormalRewardLv(), d.GetHighRewardLv())
			}
		case 2100601:
			r := &pb.ChengZhangJiJinResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ChengZhangJiJinResponse: round=%d open=%v rewardIds=%s\n",
					r.GetRound(), r.GetOpen(), printInt32s(r.GetRewardIds()))
			}
		case 2100602:
			r := &pb.CZJJTakeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   CZJJTakeRewardResponse: round=%d open=%v rewardId=%d\n",
					r.GetRound(), r.GetOpen(), r.GetRewardId())
			}
		case 2100603:
			r := &pb.CZJJRechargeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   CZJJRechargeMessage: open=%v\n", r.GetOpen())
			}
		case 2100901:
			r := &pb.ZhiGouInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				kvs := make([]string, 0, len(r.GetKeyvs()))
				for _, kv := range r.GetKeyvs() {
					kvs = append(kvs, fmt.Sprintf("%d:%d", kv.GetKey(), kv.GetValue()))
				}
				fmt.Printf("   ZhiGouInfoResponse: typeId=%d keyvs=[%s]\n", r.GetTypeId(), strings.Join(kvs, ","))
			}
		case 2100902:
			r := &pb.ZhiGouBuyMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhiGouBuyMessage: typeId=%d keyv=%d:%d\n",
					r.GetTypeId(), r.GetKeyvs().GetKey(), r.GetKeyvs().GetValue())
			}
		case 2100903:
			r := &pb.ZhiGouCfgResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				cs := make([]string, 0, len(r.GetCfgs()))
				for _, c := range r.GetCfgs() {
					items := make([]string, 0, len(c.GetDiffReward()))
					for _, it := range c.GetDiffReward() {
						items = append(items, fmt.Sprintf("%d x%d", it.GetItem(), it.GetNum()))
					}
					cs = append(cs, fmt.Sprintf("{id=%d productId=%d reward=[%s] limitType=%d limitNum=%d}",
						c.GetId(), c.GetChargeProductId(), strings.Join(items, ","), c.GetLimitType(), c.GetLimitNum()))
				}
				fmt.Printf("   ZhiGouCfgResponse: typeId=%d cfgs=[%s]\n", r.GetTypeId(), strings.Join(cs, ","))
			}
		case 2100904:
			r := &pb.ZhiGouTakeFreeResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhiGouTakeFreeResponse: typeId=%d keyv=%d:%d\n",
					r.GetTypeId(), r.GetKeyv().GetKey(), r.GetKeyv().GetValue())
			}
		case 2100101:
			r := &pb.ZhanLingExpInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhanLingExpInfoResponse: typeId=%d level=%d exp=%d freeLv=%d premiumLv=%d buyPremium=%v\n",
					r.GetTypeId(), r.GetLevel(), r.GetExp(), r.GetFreeRewardLv(), r.GetPremiumRewardLv(), r.GetBuyPremium())
			}
		case 2100102:
			r := &pb.ZhanLingExpRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhanLingExpRewardResponse: typeId=%d freeLv=%d premiumLv=%d\n",
					r.GetTypeId(), r.GetFreeRewardLv(), r.GetPremiumRewardLv())
			}
		case 2100103:
			r := &pb.ZhanLingExpBuyLevelResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhanLingExpBuyLevelResponse: typeId=%d level=%d freeLv=%d premiumLv=%d\n",
					r.GetTypeId(), r.GetLevel(), r.GetFreeRewardLv(), r.GetPremiumRewardLv())
			}
		case 2100104:
			r := &pb.ZhanLingExpCfgResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				cs := make([]string, 0, len(r.GetCfgs()))
				for _, c := range r.GetCfgs() {
					cost := ""
					if c.GetBuyLevelCost() != nil {
						cost = fmt.Sprintf("%d:%d", c.GetBuyLevelCost().GetItem(), c.GetBuyLevelCost().GetNum())
					}
					cs = append(cs, fmt.Sprintf("{level=%d needExp=%d free=[%s] premium=[%s] cost=%s}",
						c.GetLevel(), c.GetNeedExp(), printPbItems(c.GetFreeReward()), printPbItems(c.GetPremiumReward()), cost))
				}
				fmt.Printf("   ZhanLingExpCfgResponse: typeId=%d cfgs=[%s]\n", r.GetTypeId(), strings.Join(cs, ","))
			}
		case 2100105:
			r := &pb.ZhanLingExpRechargeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhanLingExpRechargeMessage: typeId=%d level=%d freeLv=%d premiumLv=%d\n",
					r.GetTypeId(), r.GetLevel(), r.GetFreeRewardLv(), r.GetPremiumRewardLv())
			}
		case 2100201:
			r := &pb.ZhanLingGoalInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhanLingGoalInfoResponse: typeId=%d buyPremium=%v tasks=[%s] premiumTasks=%s\n",
					r.GetTypeId(), r.GetBuyPremium(), printTasks(r.GetTasks()), printInt32s(r.GetPremiumTasks()))
			}
		case 2100202:
			r := &pb.ZhanLingGoalRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhanLingGoalRewardResponse: typeId=%d tasks=[%s] premiumTasks=%s\n",
					r.GetTypeId(), printTasks(r.GetTasks()), printInt32s(r.GetPremiumTasks()))
			}
		case 2100203:
			r := &pb.ZhanLingGoalCfgResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				cs := make([]string, 0, len(r.GetCfgs()))
				for _, c := range r.GetCfgs() {
					cs = append(cs, fmt.Sprintf("{id=%d sortIndex=%d taskType=%s params=%s target=%d free=[%s] premium=[%s]}",
						c.GetId(), c.GetSortIndex(), c.GetTaskType(), printInt32s(c.GetTaskParams()), c.GetTaskTargetNum(),
						printPbItems(c.GetFreeReward()), printPbItems(c.GetPremiumReward())))
				}
				fmt.Printf("   ZhanLingGoalCfgResponse: typeId=%d cfgs=[%s]\n", r.GetTypeId(), strings.Join(cs, ","))
			}
		case 2100204:
			r := &pb.ZhanLingGoalRechargeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   ZhanLingGoalRechargeMessage: typeId=%d\n", r.GetTypeId())
			}
		case 2100701:
			r := &pb.QiRiMuBiaoInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   QiRiMuBiaoInfoResponse: day=%d endTime=%d tasks=[%s] stageRewards=%s\n",
					r.GetDay(), r.GetEndTime(), printTasks(r.GetTasks()), printInt32s(r.GetStageRewards()))
			}
		case 2100702:
			r := &pb.QRMBTakeTaskRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   QRMBTakeTaskRewardResponse: task=[%s]\n", printTasks([]*pb.PbTask{r.GetTask()}))
			}
		case 2100703:
			r := &pb.QRMBTakeFinalRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   QRMBTakeFinalRewardResponse: stageId=%d\n", r.GetStageId())
			}
		case 2100801:
			r := &pb.ChongBangRewardPreviewResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				rs := make([]string, 0, len(r.GetRewards()))
				for _, rw := range r.GetRewards() {
					rs = append(rs, fmt.Sprintf("{rankUp=%d rankDown=%d items=[%s]}",
						rw.GetRankUp(), rw.GetRankDown(), printPbItems(rw.GetItems())))
				}
				fmt.Printf("   ChongBangRewardPreviewResponse: typeId=%d rewards=[%s]\n", r.GetTypeId(), strings.Join(rs, ","))
			}
		case 2101001:
			r := &pb.HuoDongMuBiaoInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HuoDongMuBiaoInfoResponse: typeId=%d tasks=[%s]\n", r.GetTypeId(), printTasks(r.GetTasks()))
			}
		case 2101002:
			r := &pb.HuoDongMuBiaoTakeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   HuoDongMuBiaoTakeRewardResponse: typeId=%d task=[%s] newTasks=[%s]\n",
					r.GetTypeId(), printTasks([]*pb.PbTask{r.GetTasks()}), printTasks(r.GetNewTasks()))
			}
		case 2101003:
			r := &pb.HuoDongMuBiaoCfgResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				cs := make([]string, 0, len(r.GetCfgs()))
				for _, c := range r.GetCfgs() {
					cs = append(cs, fmt.Sprintf("{id=%d index=%d target=%d select=[%s] rewards=[%s] desc=%s}",
						c.GetId(), c.GetIndex(), c.GetTaskTargetNum(), printPbItems(c.GetSelectRewards()),
						printPbItems(c.GetRewards()), c.GetDesc()))
				}
				fmt.Printf("   HuoDongMuBiaoCfgResponse: typeId=%d cfgs=[%s]\n", r.GetTypeId(), strings.Join(cs, ","))
			}
		case 2101101:
			r := &pb.MeiRiChongZhiInfoResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MeiRiChongZhiInfoResponse: typeId=%d tasks=[%s]\n", r.GetTypeId(), printTasks(r.GetTasks()))
			}
		case 2101102:
			r := &pb.MeiRiChongZhiTakeRewardResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MeiRiChongZhiTakeRewardResponse: typeId=%d task=[%s] newTasks=[%s]\n",
					r.GetTypeId(), printTasks([]*pb.PbTask{r.GetTasks()}), printTasks(r.GetNewTasks()))
			}
		case 2101103:
			r := &pb.MeiRiChongZhiCfgResponse{}
			if proto.Unmarshal(w.Data, r) == nil {
				cs := make([]string, 0, len(r.GetCfgs()))
				for _, c := range r.GetCfgs() {
					cs = append(cs, fmt.Sprintf("{id=%d index=%d target=%d select=[%s] rewards=[%s] desc=%s}",
						c.GetId(), c.GetIndex(), c.GetTaskTargetNum(), printPbItems(c.GetSelectRewards()),
						printPbItems(c.GetRewards()), c.GetDesc()))
				}
				fmt.Printf("   MeiRiChongZhiCfgResponse: typeId=%d cfgs=[%s]\n", r.GetTypeId(), strings.Join(cs, ","))
			}
		case 2101104:
			r := &pb.MeiRiChongZhiChangeMessage{}
			if proto.Unmarshal(w.Data, r) == nil {
				fmt.Printf("   MeiRiChongZhiChangeMessage: typeId=%d task=[%s]\n",
					r.GetTypeId(), printTasks([]*pb.PbTask{r.GetTasks()}))
			}
		}
		return true
	}
	readOne := func() bool { return readOneTimeout(5 * time.Second) }
	// readUntil reads frames until stopProto (or an error Tips) arrives (or the read fails).
	readUntil := func(stopProto int32) bool {
		for {
			if !readOne() {
				return false
			}
			if lastProto == stopProto || lastProto == 100001 || (stopProto == 3800004 && lastProto == 3810007) {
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
	if *seq != "" {
		parsePosList := func(s string) []*pb.PbFormationPos {
			var out []*pb.PbFormationPos
			for _, item := range strings.Split(s, ",") {
				item = strings.TrimSpace(item)
				if item == "" {
					continue
				}
				kv := strings.SplitN(item, "@", 2)
				if len(kv) != 2 {
					continue
				}
				id, _ := strconv.Atoi(kv[0])
				pos, _ := strconv.Atoi(kv[1])
				out = append(out, &pb.PbFormationPos{Identity: int32(id), Pos: int32(pos)})
			}
			return out
		}
		parseIDs := func(s string) []int32 {
			var out []int32
			for _, item := range strings.Split(s, ",") {
				id, err := strconv.Atoi(strings.TrimSpace(item))
				if err == nil {
					out = append(out, int32(id))
				}
			}
			return out
		}
		// monsterIDs selects up to n unused monster sprite ids from the last
		// ZoneInfoResponse: "m<identity>" with count n (default 1).
		usedSprites := map[int32]bool{}
		usedHarvests := map[int32]bool{}
		monsterIDs := func(sel string, n int) []int32 {
			id, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(sel, "m")))
			if n <= 0 {
				n = 1
			}
			var out []int32
			if lastZone != nil {
				for _, sp := range lastZone.GetSprites() {
					if sp.GetType() == pb.PbSpriteType_MONSTER && sp.GetIdentity() == int32(id) && !usedSprites[sp.GetId()] {
						out = append(out, sp.GetId())
						if len(out) >= n {
							break
						}
					}
				}
			}
			for _, id := range out {
				usedSprites[id] = true
			}
			return out
		}
		for _, cmd := range strings.Split(*seq, ";") {
			cmd = strings.TrimSpace(cmd)
			if cmd == "" {
				continue
			}
			parts := strings.Split(cmd, ":")
			op := parts[0]
			arg := func(i int) string {
				if i < len(parts) {
					return strings.TrimSpace(parts[i])
				}
				return ""
			}
			atoi := func(i int) int {
				v, _ := strconv.Atoi(arg(i))
				return v
			}
			var req proto.Message
			var stop int32
			switch op {
			case "enter": // enter:battleType:mapId:stage:mainHero:poslist
				bt := int32(atoi(1))
				var params []byte
				if bt >= 2 && bt <= 5 {
					params, _ = proto.Marshal(&pb.PbTowerBattleParam{})
				} else if bt == 6 {
					params, _ = proto.Marshal(&pb.PbGoldenPigBattleParam{Stage: int32(atoi(3))})
				} else if bt == 7 {
					params, _ = proto.Marshal(&pb.PbPurgatoryBattleParam{PlusFlag: int32(atoi(3))})
				} else if bt == 8 {
					params, _ = proto.Marshal(&pb.PbVillageBattleParam{Stage: int32(atoi(3))})
				} else if bt == 9 {
					params, _ = proto.Marshal(&pb.PbDungeonBattleParam{AidHero: int32(atoi(3))})
				} else if bt == 10 {
					params, _ = proto.Marshal(&pb.PbArenaBattleParam{})
				} else {
					params, _ = proto.Marshal(&pb.PbMainlineBattleParam{Stage: int32(atoi(3))})
				}
				req = &pb.EnterBattleRequest{BattleType: bt, MapId: int32(atoi(2)), MainHero: int32(atoi(4)), BattleParams: params, PosList: parsePosList(arg(5))}
				stop = 300001
			case "enterzone":
				req = &pb.EnterZoneRequest{ZoneId: int32(atoi(1))}
				stop = 300002
			case "zoneinfo":
				req = &pb.ZoneInfoRequest{ZoneId: int32(atoi(1))}
				stop = 300003
			case "killall":
				if lastZone == nil {
					fmt.Println("killall: no lastZone")
					os.Exit(1)
				}
				var ids []int32
				for _, sp := range lastZone.GetSprites() {
					if sp.GetType() == pb.PbSpriteType_MONSTER {
						ids = append(ids, sp.GetId())
					}
				}
				req = &pb.BattleKillSpriteRequest{SpriteIds: ids, SerialId: 1}
				stop = 300008
			case "kill":
				var killIDs []int32
				if strings.HasPrefix(arg(1), "m") {
					killIDs = monsterIDs(arg(1), atoi(2))
				} else {
					killIDs = parseIDs(arg(1))
				}
				req = &pb.BattleKillSpriteRequest{SpriteIds: killIDs, SerialId: 1}
				stop = 300008
			case "killhero":
				var ids []int32
				for _, sp := range lastAtk {
					ids = append(ids, sp.GetId())
				}
				req = &pb.BattleKillSpriteRequest{SpriteIds: ids, SerialId: 1}
				stop = 300008
			case "revive":
				req = &pb.BattleReviveRequest{}
				stop = 300006
			case "giveup":
				req = &pb.BattleGiveUpRequest{}
				stop = 300007
			case "settle":
				req = &pb.BattleSettleRequest{}
				stop = 300012
			case "reborn":
				req = &pb.BattleRebornSpriteRequest{SpriteIds: parseIDs(arg(1))}
				stop = 300011
			case "switch":
				req = &pb.SwitchBattleHeroRequest{MainHero: int32(atoi(1)), PosList: parsePosList(arg(2))}
				stop = 300101
			case "fog":
				req = &pb.MainlineFogOpenRequest{FogId: int32(atoi(1))}
				stop = 400004
			case "teleport":
				req = &pb.MainlineTeleportOpenRequest{TeleportId: int32(atoi(1))}
				stop = 400005
			case "npc":
				req = &pb.MainlineNpcOpenRequest{NpcId: int32(atoi(1))}
				stop = 400006
			case "setportal":
				req = &pb.MainlineSetPortalRequest{PortalX: int32(atoi(1)), PortalY: int32(atoi(2))}
				stop = 400007
			case "useportal":
				req = &pb.MainlineUsePortalRequest{}
				stop = 400008
			case "harvest":
				hid := int32(0)
				if arg(2) == "first" {
					if lastZone != nil && len(lastZone.GetHarvests()) > 0 {
						hid = lastZone.GetHarvests()[0].GetId()
					}
				} else if strings.HasPrefix(arg(2), "h") {
					// h<identity>[:<index>]: with index picks that (1-based) match
					// regardless of prior use; without index picks the next unused match.
					target, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(arg(2), "h")))
					index := atoi(3)
					if lastZone != nil {
						seen := 0
						for _, h := range lastZone.GetHarvests() {
							if h.GetIdentity() != int32(target) {
								continue
							}
							seen++
							if index > 0 {
								if seen == index {
									hid = h.GetId()
									break
								}
							} else if !usedHarvests[h.GetId()] {
								hid = h.GetId()
								break
							}
						}
					}
					if hid != 0 {
						usedHarvests[hid] = true
					}
				} else {
					hid = int32(atoi(2))
				}
				req = &pb.MainlineHarvestRequest{ZoneId: int32(atoi(1)), HarvestId: hid}
				stop = 400010
			case "taskreward":
				req = &pb.MainlineTaskRewardRequest{}
				stop = 400011
			case "boxinfo":
				req = &pb.MainlineBoxInfoRequest{BoxType: int32(atoi(1))}
				stop = 400013
			case "takebox":
				req = &pb.MainlineTakeBoxRequest{BoxType: int32(atoi(1)), WatchAd: arg(2) == "1"}
				stop = 400014
			case "refreshbox":
				req = &pb.MainlineRefreshBoxRequest{}
				stop = 400015
			case "startcamp":
				req = &pb.MainlineStartCampRequest{}
				stop = 400016
			case "endcamp":
				req = &pb.MainlineEndCampRequest{}
				stop = 400017
			case "challengeboss":
				req = &pb.MainlineChallengeBossRequest{BossId: int32(atoi(1))}
				stop = 400018
			case "opencampadv":
				req = &pb.MainlineOpenCampAdvRequest{}
				stop = 400019
			case "killnum":
				req = &pb.MainlineKillMonsterNumRequest{}
				stop = 400020
			case "takehangreward":
				req = &pb.MainlineTakeHangRewardRequest{}
				stop = 400022
			case "timeboxfaraway":
				req = &pb.MainlineTimeBoxFarawayRequest{}
				stop = 400023
			case "verify": // verify:<equipId>
				req = &pb.EquipVerifyRequest{EquipId: int64(atoi(1))}
				stop = 1200004
			case "equip": // equip:<equipId>
				req = &pb.EquipChangeRequest{EquipId: int64(atoi(1))}
				stop = 1200003
			case "lock": // lock:<equipId>
				req = &pb.EquipLockRequest{EquipId: int64(atoi(1))}
				stop = 1200005
			case "salvage": // salvage:<equipId>
				req = &pb.EquipSalvageRequest{EquipId: int64(atoi(1))}
				stop = 1200007
			case "batchsalvage": // batchsalvage:<id,id,...>
				var ids []int64
				for _, s := range strings.Split(arg(1), ",") {
					if v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
						ids = append(ids, v)
					}
				}
				req = &pb.EquipBatchSalvageRequest{EquipId: ids}
				stop = 1200008
			case "oneclick":
				req = &pb.EquipOneClickRequest{}
				stop = 1200006
			case "camp": // camp:<type> 1普通 2高级
				req = &pb.TrainingCampActivateTalentRequest{Type: int32(atoi(1))}
				stop = 900002
			case "hblevel": // hblevel:<book>:<ele>
				req = &pb.HandbookLevelUpRequest{BookIdentity: int32(atoi(1)), EleIdentity: int32(atoi(2))}
				stop = 3900002
			case "hbreward":
				req = &pb.HandbookTakeRewardRequest{}
				stop = 3900003
			case "hbelew": // hbelew:<book>:<ele>
				req = &pb.HandbookIdentityRewardRequest{BookIdentity: int32(atoi(1)), EleIdentity: int32(atoi(2))}
				stop = 3900004
			case "hbsuit": // hbsuit:<suit>
				req = &pb.HandbookSuitActiveRequest{SuitId: int32(atoi(1))}
				stop = 3900005
			case "eviladdsoul": // eviladdsoul:<soulId>
				req = &pb.RefineEvilSoulRequest{EvilSoulId: int32(atoi(1))}
				stop = 2500002
			case "evilreward": // evilreward:<position>
				req = &pb.RefineEvilRewardRequest{Position: int32(atoi(1))}
				stop = 2500003
			case "evilonclick":
				req = &pb.RefineEvilOnclickRequest{}
				stop = 2500004
			case "evilevel": // evilevel:<identity>
				req = &pb.RefineEvilUpLevelRequest{Identity: int32(atoi(1))}
				stop = 2500005
			case "evilspeed": // evilspeed:<type>:<buyTime 0/1>
				req = &pb.RefineEvilSpeedUpRequest{Type: int32(atoi(1)), BuyTime: atoi(2) != 0}
				stop = 2500006
			case "useitem": // useitem:<itemId>:<num>:<option>
				req = &pb.BagUseItemRequest{ItemId: int32(atoi(1)), Num: int64(atoi(2)), Option: int32(atoi(3))}
				stop = 500003
			case "quickbuy": // quickbuy:<item>:<num>
				req = &pb.QuickBuyingRequest{Item: int32(atoi(1)), Num: int64(atoi(2))}
				stop = 500004
			case "giftcode": // giftcode:<code>
				req = &pb.GiftCodeUseRequest{Code: arg(1)}
				stop = 210001
			case "loginreward":
				req = &pb.LoginSignTakeLoginRewardRequest{}
				stop = 3300002
			case "signreward":
				req = &pb.LoginSignTakeSignRewardRequest{}
				stop = 3300003
			case "vipbuy": // vipbuy:<vipLevel>
				req = &pb.VipBuyGiftRequest{VipLevel: int32(atoi(1))}
				stop = 3100002
			case "mailreceive": // mailreceive:<mailId>
				req = &pb.MailReceiveOneRequest{Id: int64(atoi(1))}
				stop = 600002
			case "mailreceivebatch":
				req = &pb.MailReceiveBatchRequest{}
				stop = 600003
			case "maildelete": // maildelete:<mailId>
				req = &pb.MailDeleteOneRequest{Id: int64(atoi(1))}
				stop = 600005
			case "maildeletebatch":
				req = &pb.MailDeleteBatchRequest{}
				stop = 600004
			case "mailread": // mailread:<mailId>
				req = &pb.MailReadRequest{Id: int64(atoi(1))}
				stop = 600006
			case "dwreward": // dwreward:<type> 1日常 2周常
				req = &pb.DailyWeeklyRewardRequest{Type: int32(atoi(1))}
				stop = 1400002
			case "dwbox": // dwbox:<type> 1日常 2周常
				req = &pb.DailyWeeklyBoxRequest{Type: int32(atoi(1))}
				stop = 1400003
			case "achtask": // achtask:<taskId>
				req = &pb.AchievementTaskRewardRequest{TaskId: int32(atoi(1))}
				stop = 3700002
			case "achpoint":
				req = &pb.AchievementPointRewardRequest{}
				stop = 3700003
			case "chatinfo": // chatinfo:<channel>
				req = &pb.ChatChannelInfoRequest{Channel: int32(atoi(1))}
				stop = 3600001
			case "arenatop":
				req = &pb.ArenaTopInfoRequest{}
				stop = 3800001
			case "arenaresume":
				req = &pb.ArenaResumeInfoRequest{}
				stop = 3800002
			case "arenainfo":
				req = &pb.ArenaInfoRequest{}
				stop = 3800003
			case "arenachallenge": // arenachallenge:<playerId>:<serverId>:<mainHero>:<poslist>
				pid, _ := strconv.ParseInt(arg(1), 10, 64)
				req = &pb.ArenaChallengeRequest{
					PlayerId: pid,
					ServerId: int32(atoi(2)),
					MainHero: int32(atoi(3)),
					PosList:  parsePosList(arg(4)),
				}
				stop = 3800004
			case "arenarefresh":
				req = &pb.ArenaRefreshRequest{}
				stop = 3800005
			case "arenarecord": // arenarecord:<type>
				req = &pb.ArenaRecordRequest{Type: int32(atoi(1))}
				stop = 3800006
			case "friendinfo":
				req = &pb.FriendInfoRequest{}
				stop = 3500001
			case "chatto": // chatto:<channel>:<content>
				req = &pb.ChatToRequest{Channel: int32(atoi(1)), Content: arg(2)}
				stop = 3600002
			case "exshop": // exshop:<shopId>:<productId>:<num>
				req = &pb.ExchangeShopExchangeRequest{ShopId: int32(atoi(1)), ProductId: int32(atoi(2)), ExchangeNum: int32(atoi(3))}
				stop = 2400002
			case "privreward": // privreward:<privilegeId>
				req = &pb.PrivilegeNormalTakeRewardRequest{PrivilegeId: int32(atoi(1))}
				stop = 3400002
			case "privexp":
				req = &pb.PrivilegeNormalTakeExpRequest{}
				stop = 3400003
			case "order": // order:<productId>
				req = &pb.RechargeOrderRequest{ProductId: int32(atoi(1))}
				stop = 1900002
			case "orderjson": // orderjson:<productId>:<giftId> -> productData {"giftId":N}
				req = &pb.RechargeOrderRequest{ProductId: int32(atoi(1)), ProductData: fmt.Sprintf(`{"giftId":%d}`, atoi(2))}
				stop = 1900002
			case "vorder": // vorder:<productId>
				req = &pb.RechargeVoucherOrderRequest{ProductId: int32(atoi(1))}
				stop = 1900003
			case "vorderjson": // vorderjson:<productId>:<giftId>
				req = &pb.RechargeVoucherOrderRequest{ProductId: int32(atoi(1)), ProductData: fmt.Sprintf(`{"giftId":%d}`, atoi(2))}
				stop = 1900003
			case "firstreward": // firstreward:<rechargeId>
				req = &pb.FirstRechargeRewardRequest{RechargeId: int32(atoi(1))}
				stop = 2800002
			case "dayreward":
				req = &pb.DayRechargeRewardRequest{}
				stop = 2900002
			case "recruitinfo":
				req = &pb.RecruitInfoRequest{}
				stop = 1600001
			case "recruithero": // recruithero:<multiple>
				req = &pb.RecruitHeroRequest{Multiple: int32(atoi(1))}
				stop = 1600002
			case "recruitrefresh": // recruitrefresh:<costType>
				req = &pb.RecruitRefreshRequest{CostType: int32(atoi(1))}
				stop = 1600003
			case "treasuretake": // treasuretake:<shopId>:<rewardId>
				req = &pb.TreasureTakeRewardRequest{ShopId: int32(atoi(1)), RewardId: int32(atoi(2))}
				stop = 3000003
			case "rankinfo": // rankinfo:<rankType>:<page>
				req = &pb.RankRequest{RankType: int32(atoi(1)), Page: int32(atoi(2))}
				stop = 2300001
			case "rankreward": // rankreward:<rankType>:<rewardId>
				req = &pb.RankRewardRequest{RankType: int32(atoi(1)), RewardId: int32(atoi(2))}
				stop = 2300002
			case "villagesweep": // villagesweep:<level>
				req = &pb.VillageSweepRequest{Level: int32(atoi(1))}
				stop = 2700002
			case "villagehero": // villagehero:<heroId>
				req = &pb.VillageConfirmHeroRequest{HeroId: int32(atoi(1))}
				stop = 2700003
			case "villagebuild":
				req = &pb.VillageBuildRequest{}
				stop = 2700004
			case "purbuyrefine":
				req = &pb.PurgatoryBuyRefineItemRequest{}
				stop = 2600005
			case "purplus":
				req = &pb.PurgatoryBuyPlusTimesRequest{}
				stop = 2600002
			case "purrefine": // purrefine:<level>:<status>
				req = &pb.PurgatoryRefineRequest{Level: int32(atoi(1)), Status: int32(atoi(2))}
				stop = 2600003
			case "torder": // torder:<productId>:<shopId>:<chooseReward>
				req = &pb.RechargeOrderRequest{ProductId: int32(atoi(1)), ProductData: fmt.Sprintf(`{"shopId":%d,"chooseReward":%d}`, atoi(2), atoi(3))}
				stop = 1900002
			case "torderraw": // torderraw:<productId>:<rawProductData>
				req = &pb.RechargeOrderRequest{ProductId: int32(atoi(1)), ProductData: arg(2)}
				stop = 1900002
			case "tvorder": // tvorder:<productId>:<shopId>:<chooseReward>
				req = &pb.RechargeVoucherOrderRequest{ProductId: int32(atoi(1)), ProductData: fmt.Sprintf(`{"shopId":%d,"chooseReward":%d}`, atoi(2), atoi(3))}
				stop = 1900003
			case "ttttqinfo":
				req = &pb.TongTianTaTeQuanRequest{}
				stop = 2100401
			case "ttttqtake": // ttttqtake:<towerType>
				req = &pb.TTTTQTakeRewardRequest{TowerType: int32(atoi(1))}
				stop = 2100402
			case "czjjinfo":
				req = &pb.ChengZhangJiJinRequest{}
				stop = 2100601
			case "czjjtake": // czjjtake:<rewardId>
				req = &pb.CZJJTakeRewardRequest{RewardId: int32(atoi(1))}
				stop = 2100602
			case "zginfo": // zginfo:<typeId>
				req = &pb.ZhiGouInfoRequest{TypeId: int32(atoi(1))}
				stop = 2100901
			case "zgcfg": // zgcfg:<typeId>
				req = &pb.ZhiGouCfgRequest{TypeId: int32(atoi(1))}
				stop = 2100903
			case "zgtakefree": // zgtakefree:<typeId>:<giftId>
				req = &pb.ZhiGouTakeFreeRequest{TypeId: int32(atoi(1)), Id: int32(atoi(2))}
				stop = 2100904
			case "zlinfo": // zlinfo:<typeId>
				req = &pb.ZhanLingExpInfoRequest{TypeId: int32(atoi(1))}
				stop = 2100101
			case "zlreward": // zlreward:<typeId>
				req = &pb.ZhanLingExpRewardRequest{TypeId: int32(atoi(1))}
				stop = 2100102
			case "zlbuy": // zlbuy:<typeId>:<buyLevel>
				req = &pb.ZhanLingExpBuyLevelRequest{TypeId: int32(atoi(1)), BuyLevel: int32(atoi(2))}
				stop = 2100103
			case "zlcfg": // zlcfg:<typeId>
				req = &pb.ZhanLingExpCfgRequest{TypeId: int32(atoi(1))}
				stop = 2100104
			case "zlginfo": // zlginfo:<typeId>
				req = &pb.ZhanLingGoalInfoRequest{TypeId: int32(atoi(1))}
				stop = 2100201
			case "zlgreward": // zlgreward:<typeId>
				req = &pb.ZhanLingGoalRewardRequest{TypeId: int32(atoi(1))}
				stop = 2100202
			case "zlgcfg": // zlgcfg:<typeId>
				req = &pb.ZhanLingGoalCfgRequest{TypeId: int32(atoi(1))}
				stop = 2100203
			case "qrmbtake": // qrmbtake:<taskId>
				req = &pb.QRMBTakeTaskRewardRequest{TaskId: int32(atoi(1))}
				stop = 2100702
			case "qrmbfinal": // qrmbfinal:<stageId>
				req = &pb.QRMBTakeFinalRewardRequest{StageId: int32(atoi(1))}
				stop = 2100703
			case "cbpreview": // cbpreview:<typeId>
				req = &pb.ChongBangRewardPreviewRequest{TypeId: int32(atoi(1))}
				stop = 2100801
			case "hdinfo": // hdinfo:<typeId>
				req = &pb.HuoDongMuBiaoInfoRequest{TypeId: int32(atoi(1))}
				stop = 2101001
			case "hdtake": // hdtake:<typeId>:<taskId>:<selectItem>
				req = &pb.HuoDongMuBiaoTakeRewardRequest{TypeId: int32(atoi(1)), TaskId: int32(atoi(2)), SelectItem: int32(atoi(3))}
				stop = 2101002
			case "hdcfg": // hdcfg:<typeId>
				req = &pb.HuoDongMuBiaoCfgRequest{TypeId: int32(atoi(1))}
				stop = 2101003
			case "mrcinfo": // mrcinfo:<typeId>
				req = &pb.MeiRiChongZhiInfoRequest{TypeId: int32(atoi(1))}
				stop = 2101101
			case "mrctake": // mrctake:<typeId>:<taskId>:<selectItem>
				req = &pb.MeiRiChongZhiTakeRewardRequest{TypeId: int32(atoi(1)), TaskId: int32(atoi(2)), SelectItem: int32(atoi(3))}
				stop = 2101102
			case "mrccfg": // mrccfg:<typeId>
				req = &pb.MeiRiChongZhiCfgRequest{TypeId: int32(atoi(1))}
				stop = 2101103
			case "recv": // recv:<ms>: print pushes arriving during the window
				end := time.Now().Add(time.Duration(atoi(1)) * time.Millisecond)
				for {
					rem := time.Until(end)
					if rem <= 0 {
						break
					}
					if !readOneTimeout(rem) {
						break
					}
				}
				continue
			case "sleep":
				time.Sleep(time.Duration(atoi(1)) * time.Millisecond)
				continue
			default:
				fmt.Println("unknown seq op:", op)
				os.Exit(1)
			}
			send(req)
			if !readUntil(stop) {
				os.Exit(1)
			}
		}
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
