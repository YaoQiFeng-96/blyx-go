package game

import (
	"encoding/json"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

// attrWan mirrors com.xiugou.x1.battle.constant.BattleConst.WAN (float 10000.0f).
const attrWan = 10000.0

func newBattleAttr() *pb.PbBattleAttr { return &pb.PbBattleAttr{} }

func cloneBattleAttr(a *pb.PbBattleAttr) *pb.PbBattleAttr {
	if a == nil {
		return newBattleAttr()
	}
	return proto.Clone(a).(*pb.PbBattleAttr)
}

// battleAttrField maps an attr id to the field of BattleAttr
// (Java BattleAttr.addById / subById: 201..243, 301, 302).
func battleAttrField(a *pb.PbBattleAttr, id int32) *int64 {
	switch id {
	case 201:
		return &a.Hp
	case 202:
		return &a.MaxHp
	case 203:
		return &a.Atk
	case 204:
		return &a.Def
	case 205:
		return &a.HpRate
	case 206:
		return &a.AtkRate
	case 207:
		return &a.DefRate
	case 208:
		return &a.DmgRate
	case 209:
		return &a.Hit
	case 210:
		return &a.Dodge
	case 211:
		return &a.Crit
	case 212:
		return &a.CritDmgRate
	case 213:
		return &a.VampireRate
	case 214:
		return &a.ReduceDmg
	case 215:
		return &a.ReduceDmgRate
	case 216:
		return &a.CdSpdRate
	case 217:
		return &a.MoveSpd
	case 218:
		return &a.MoveSpdRate
	case 219:
		return &a.AtkSpd
	case 220:
		return &a.AtkSpdRate
	case 221:
		return &a.Dmgbl
	case 222:
		return &a.Dmg
	case 223:
		return &a.LlmaxRate
	case 224:
		return &a.LldmgRate
	case 225:
		return &a.MjmaxRate
	case 226:
		return &a.MjdmgRate
	case 227:
		return &a.ZlmaxRate
	case 228:
		return &a.ZldmgRate
	case 229:
		return &a.WoodDmg
	case 230:
		return &a.MineDmg
	case 231:
		return &a.Llmax
	case 232:
		return &a.Lldmg
	case 233:
		return &a.Mjmax
	case 234:
		return &a.Mjdmg
	case 235:
		return &a.Zlmax
	case 236:
		return &a.Zldmg
	case 237:
		return &a.BattleRange
	case 238:
		return &a.Llpvedmg
	case 239:
		return &a.Mjpvedmg
	case 240:
		return &a.Zlpvedmg
	case 241:
		return &a.Pvedmg
	case 242:
		return &a.FovRange
	case 243:
		return &a.Reducecrit
	case 301:
		return &a.HpBrate
	case 302:
		return &a.AtkBrate
	}
	return nil
}

// battleAttrAddByID ports BattleAttr.addById.
func battleAttrAddByID(a *pb.PbBattleAttr, id int32, value int64) {
	if p := battleAttrField(a, id); p != nil {
		*p += value
	}
}

// battleAttrSubByID ports BattleAttr.subById.
func battleAttrSubByID(a *pb.PbBattleAttr, id int32, value int64) {
	if p := battleAttrField(a, id); p != nil {
		*p -= value
	}
}

// battleAttrAddKeyvs applies a list of attr[] entries.
func battleAttrAddKeyvs(a *pb.PbBattleAttr, kvs []design.Keyv) {
	for _, kv := range kvs {
		battleAttrAddByID(a, kv.Key, kv.Value)
	}
}

// battleAttrFromKeyvs builds a BattleAttr from attr[] entries (Java
// MonsterConfig.getPanelAttr: new BattleAttr then addById each attr).
func battleAttrFromKeyvs(kvs []design.Keyv) *pb.PbBattleAttr {
	a := &pb.PbBattleAttr{}
	battleAttrAddKeyvs(a, kvs)
	return a
}

// battleAttrMerge ports BattleAttr.merge: adds every field of src into dst.
func battleAttrMerge(dst, src *pb.PbBattleAttr) {
	if dst == nil || src == nil {
		return
	}
	dm, sm := dst.ProtoReflect(), src.ProtoReflect()
	fields := dm.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Kind() != protoreflect.Int64Kind {
			continue
		}
		dm.Set(fd, protoreflect.ValueOfInt64(dm.Get(fd).Int()+sm.Get(fd).Int()))
	}
}

// battleAttrEqual ports BattleAttr.isEqual (all fields equal).
func battleAttrEqual(a, b *pb.PbBattleAttr) bool {
	if a == nil || b == nil {
		return a == b
	}
	am, bm := a.ProtoReflect(), b.ProtoReflect()
	fields := am.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if am.Get(fd).Int() != bm.Get(fd).Int() {
			return false
		}
	}
	return true
}

// battleAttrFromJSON decodes a hero.panel_attr / troop_attr JSON document
// (Java Jackson serialization of BattleAttr, field names == proto field names).
func battleAttrFromJSON(raw string) *pb.PbBattleAttr {
	a := &pb.PbBattleAttr{}
	if raw == "" {
		return a
	}
	var m map[string]int64
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return a
	}
	msg := a.ProtoReflect()
	fields := msg.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if v, ok := m[string(fd.Name())]; ok {
			msg.Set(fd, protoreflect.ValueOfInt64(v))
		}
	}
	return a
}

// battleAttrToJSON encodes a BattleAttr with all fields (like Java Jackson).
func battleAttrToJSON(a *pb.PbBattleAttr) string {
	out := make(map[string]int64, 45)
	if a != nil {
		msg := a.ProtoReflect()
		fields := msg.Descriptor().Fields()
		for i := 0; i < fields.Len(); i++ {
			fd := fields.Get(i)
			out[string(fd.Name())] = msg.Get(fd).Int()
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// battleAttrForClient ports BattleTranslate.build: PbBattleAttr for the client
// (hpBrate/atkBrate are not translated by Java, so they stay 0).
func battleAttrForClient(a *pb.PbBattleAttr) *pb.PbBattleAttr {
	out := cloneBattleAttr(a)
	out.HpBrate = 0
	out.AtkBrate = 0
	return out
}

// settleBaseAttr ports AbstractHeroFightingSystem.settleBaseAttr.
func settleBaseAttr(a *pb.PbBattleAttr) {
	a.MaxHp = int64(float32(a.MaxHp) * (1.0 + float32(a.HpBrate)/attrWan))
	a.HpBrate = 0
	a.Atk = int64(float32(a.Atk) * (1.0 + float32(a.AtkBrate)/attrWan))
	a.AtkBrate = 0
}
