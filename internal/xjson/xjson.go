// Package xjson holds Gson-compatible JSON models shared by the game server
// and the cross server (Arena competitor/top, TemplateFighter, PlayerSnapshot,
// BattleAttr). Field order and omission rules mirror Java Gson:
//   - primitive fields are always emitted (even zero/false);
//   - non-empty strings and lists are emitted; Go's struct tags cannot express
//     Gson's "omit empty strings" exactly, so omitempty is used on string
//     fields that Java serializes from possibly-null Strings.
package xjson

import (
	"encoding/json"

	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

// BattleAttr mirrors com.xiugou.x1.battle.attr.BattleAttr. Field order matches
// the Java class declaration (Gson serializes in declaration order).
type BattleAttr struct {
	Hp            int64 `json:"hp"`
	MaxHp         int64 `json:"maxHp"`
	Atk           int64 `json:"atk"`
	Def           int64 `json:"def"`
	HpRate        int64 `json:"hpRate"`
	AtkRate       int64 `json:"atkRate"`
	DefRate       int64 `json:"defRate"`
	DmgRate       int64 `json:"dmgRate"`
	Hit           int64 `json:"hit"`
	Dodge         int64 `json:"dodge"`
	Crit          int64 `json:"crit"`
	CritDmgRate   int64 `json:"critDmgRate"`
	VampireRate   int64 `json:"vampireRate"`
	ReduceDmg     int64 `json:"reduceDmg"`
	ReduceDmgRate int64 `json:"reduceDmgRate"`
	CdSpdRate     int64 `json:"cdSpdRate"`
	MoveSpd       int64 `json:"moveSpd"`
	MoveSpdRate   int64 `json:"moveSpdRate"`
	AtkSpd        int64 `json:"atkSpd"`
	AtkSpdRate    int64 `json:"atkSpdRate"`
	Dmgbl         int64 `json:"dmgbl"`
	Dmg           int64 `json:"dmg"`
	LlmaxRate     int64 `json:"llmaxRate"`
	LldmgRate     int64 `json:"lldmgRate"`
	MjmaxRate     int64 `json:"mjmaxRate"`
	MjdmgRate     int64 `json:"mjdmgRate"`
	ZlmaxRate     int64 `json:"zlmaxRate"`
	ZldmgRate     int64 `json:"zldmgRate"`
	WoodDmg       int64 `json:"woodDmg"`
	MineDmg       int64 `json:"mineDmg"`
	Llmax         int64 `json:"llmax"`
	Lldmg         int64 `json:"lldmg"`
	Mjmax         int64 `json:"mjmax"`
	Mjdmg         int64 `json:"mjdmg"`
	Zlmax         int64 `json:"zlmax"`
	Zldmg         int64 `json:"zldmg"`
	BattleRange   int64 `json:"battleRange"`
	Llpvedmg      int64 `json:"llpvedmg"`
	Mjpvedmg      int64 `json:"mjpvedmg"`
	Zlpvedmg      int64 `json:"zlpvedmg"`
	Pvedmg        int64 `json:"pvedmg"`
	FovRange      int64 `json:"fovRange"`
	Reducecrit    int64 `json:"reducecrit"`
	HpBrate       int64 `json:"hpBrate"`
	AtkBrate      int64 `json:"atkBrate"`
}

// TemplateSprite mirrors com.xiugou.x1.battle.template.TemplateSprite.
type TemplateSprite struct {
	Identity  int32      `json:"identity"`
	Level     int32      `json:"level"`
	PanelAttr BattleAttr `json:"panelAttr"`
	Pos       int32      `json:"pos"`
}

// TemplateFighter mirrors com.xiugou.x1.battle.template.TemplateFighter.
type TemplateFighter struct {
	ID       int64            `json:"id"`
	ServerID int32            `json:"serverId"`
	Nick     string           `json:"nick"`
	Level    int32            `json:"level"`
	Type     int32            `json:"type"`
	Fighting int64            `json:"fighting"`
	Sprites  []TemplateSprite `json:"sprites"`
}

// MarshalJSON keeps sprites as [] rather than null (Java final ArrayList).
func (f TemplateFighter) MarshalJSON() ([]byte, error) {
	type alias TemplateFighter
	a := alias(f)
	if a.Sprites == nil {
		a.Sprites = []TemplateSprite{}
	}
	return json.Marshal(a)
}

// PlayerSnapshot mirrors pojo.xiugou.x1.pojo.module.player.model.PlayerSnapshot.
type PlayerSnapshot struct {
	ID       int64  `json:"id"`
	Nick     string `json:"nick"`
	Level    int32  `json:"level"`
	Fighting int64  `json:"fighting"`
	Head     string `json:"head"`
	Online   bool   `json:"online"`
	ServerID int32  `json:"serverId"`
	Image    int32  `json:"image"`
}

// ArenaCompetitor mirrors game module.arena.struct.ArenaCompetitor.
type ArenaCompetitor struct {
	ID         int64  `json:"id"`
	ServerZone int32  `json:"serverZone"`
	Nick       string `json:"nick"`
	Score      int64  `json:"score"`
	Fighting   int64  `json:"fighting"`
	Head       string `json:"head"`
	Image      int32  `json:"image"`
	Rank       int32  `json:"rank"`
}

// ArenaTop mirrors cross server module.arena.struct.ArenaTop.
type ArenaTop struct {
	PlayerID int64  `json:"playerId"`
	ServerID int32  `json:"serverId"`
	Rank     int32  `json:"rank"`
	Robot    bool   `json:"robot"`
	Nick     string `json:"nick"`
	Image    int32  `json:"image"`
	Fighting int64  `json:"fighting"`
}

// AddKeyvs applies attr[] entries (BattleAttr.addById, ids 201..243/301/302).
func (b *BattleAttr) AddKeyvs(kvs []design.Keyv) {
	for _, kv := range kvs {
		b.addByID(kv.Key, kv.Value)
	}
}

func (b *BattleAttr) addByID(id int32, v int64) {
	switch id {
	case 201:
		b.Hp += v
	case 202:
		b.MaxHp += v
	case 203:
		b.Atk += v
	case 204:
		b.Def += v
	case 205:
		b.HpRate += v
	case 206:
		b.AtkRate += v
	case 207:
		b.DefRate += v
	case 208:
		b.DmgRate += v
	case 209:
		b.Hit += v
	case 210:
		b.Dodge += v
	case 211:
		b.Crit += v
	case 212:
		b.CritDmgRate += v
	case 213:
		b.VampireRate += v
	case 214:
		b.ReduceDmg += v
	case 215:
		b.ReduceDmgRate += v
	case 216:
		b.CdSpdRate += v
	case 217:
		b.MoveSpd += v
	case 218:
		b.MoveSpdRate += v
	case 219:
		b.AtkSpd += v
	case 220:
		b.AtkSpdRate += v
	case 221:
		b.Dmgbl += v
	case 222:
		b.Dmg += v
	case 223:
		b.LlmaxRate += v
	case 224:
		b.LldmgRate += v
	case 225:
		b.MjmaxRate += v
	case 226:
		b.MjdmgRate += v
	case 227:
		b.ZlmaxRate += v
	case 228:
		b.ZldmgRate += v
	case 229:
		b.WoodDmg += v
	case 230:
		b.MineDmg += v
	case 231:
		b.Llmax += v
	case 232:
		b.Lldmg += v
	case 233:
		b.Mjmax += v
	case 234:
		b.Mjdmg += v
	case 235:
		b.Zlmax += v
	case 236:
		b.Zldmg += v
	case 237:
		b.BattleRange += v
	case 238:
		b.Llpvedmg += v
	case 239:
		b.Mjpvedmg += v
	case 240:
		b.Zlpvedmg += v
	case 241:
		b.Pvedmg += v
	case 242:
		b.FovRange += v
	case 243:
		b.Reducecrit += v
	case 301:
		b.HpBrate += v
	case 302:
		b.AtkBrate += v
	}
}

// BattleAttrFromKeyvs builds a full BattleAttr from monster attr[] entries.
func BattleAttrFromKeyvs(kvs []design.Keyv) BattleAttr {
	var b BattleAttr
	b.AddKeyvs(kvs)
	return b
}

// MarshalCompetitors encodes a competitor list; nil -> [] like Java Gson.
func MarshalCompetitors(list []ArenaCompetitor) string {
	if list == nil {
		list = []ArenaCompetitor{}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// MarshalTops encodes a top list; nil -> [] like Java Gson.
func MarshalTops(list []ArenaTop) string {
	if list == nil {
		list = []ArenaTop{}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}
