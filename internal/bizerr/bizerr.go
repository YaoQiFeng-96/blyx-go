// Package bizerr defines business errors that the gateway turns into
// TipsMessage pushes (proto id 100001), mirroring the Java TipsCode flow.
package bizerr

import "fmt"

// Tips codes ported from x1-design/constant/TipsCode.java.
const (
	DesignNotFound         int32 = 10001
	RequestFailed          int32 = 10002
	ServerNotMatch         int32 = 200001
	PlayerNotReady         int32 = 200002
	PlayerNotExist         int32 = 200003
	OpenIDNotEmpty         int32 = 200004
	StringEmpty            int32 = 200008
	OpenIDForbid           int32 = 200012
	PlayerNameHasSensitive int32 = 200014
	RepeatedNick           int32 = 200015
	GoldLack               int32 = 200006
	DiamondLack            int32 = 200007

	MeatLack int32 = 400008
	WoodLack int32 = 400009
	MineLack int32 = 400010

	BagItemLack       int32 = 500001
	HeroFragmentLack  int32 = 700001

	BattleTypeWrong     int32 = 300001
	BattleHeroEmpty     int32 = 300008
	BattleHeroCantRepeat int32 = 300013
	BattlePosCantRepeat int32 = 300014

	HeroNotExist int32 = 700003
	HeroAwakenNeedLv       int32 = 700004
	HeroFragmentLack2      int32 = 700005
	HeroAwakenPieceNotSelf int32 = 700006
	HeroQualityNotMatch    int32 = 700007
	HeroSameHeroPiece      int32 = 700008
	HeroSubFragmentLack    int32 = 700009

	HomeProduceLevelLack            int32 = 1500001
	HomeBuildingActivated           int32 = 1500002
	HomeProduceUnactivated          int32 = 1500003
	HomeProduceEmpty                int32 = 1500005
	HomeProduceNotOpenPrecondition  int32 = 1500006
	HomeProduceMaxUp                int32 = 1500010
)

var texts = map[int32]string{
	DesignNotFound:         "配置未找到",
	RequestFailed:          "处理请求失败",
	ServerNotMatch:         "服务器ID不匹配",
	PlayerNotReady:         "玩家未完成登陆",
	PlayerNotExist:         "玩家%s不存在",
	OpenIDNotEmpty:         "账户ID不能为空",
	StringEmpty:            "字符串为空",
	OpenIDForbid:           "玩家账号被封禁",
	PlayerNameHasSensitive: "将修改的名字中含有敏感词",
	RepeatedNick:           "该昵称已被占用",
	GoldLack:               "金币不足",
	DiamondLack:            "仙玉不足",
	MeatLack:               "肉不足",
	WoodLack:               "木材不足",
	MineLack:               "矿不足",
	BagItemLack:            "道具不足",
	HeroFragmentLack:       "英雄碎片不足",
	BattleTypeWrong:        "战斗类型参数错误",
	BattleHeroEmpty:        "出战英雄不能为空",
	BattleHeroCantRepeat:   "出战英雄不能重复",
	BattlePosCantRepeat:    "出战站位不能重复",
	HeroNotExist:           "没有该英雄%s",
	HeroAwakenNeedLv:       "该英雄等级还未达到觉醒要求",
	HeroFragmentLack2:      "英雄碎片不足",
	HeroAwakenPieceNotSelf: "觉醒中的素材英雄碎片不能是本英雄",
	HeroQualityNotMatch:    "素材英雄的品质不符合要求",
	HeroSameHeroPiece:      "相同英雄不能作为两种素材",
	HeroSubFragmentLack:    "素材英雄碎片不足",
	HomeProduceLevelLack:           "开启家园产出池等级不足",
	HomeBuildingActivated:          "家园建筑已激活",
	HomeProduceUnactivated:         "家园产出池未激活",
	HomeProduceEmpty:               "当前没有资源可以领取",
	HomeProduceNotOpenPrecondition: "该建筑未完成前置条件",
	HomeProduceMaxUp:               "家园资源池已满级",
}

// Error is a business error with a tips code and params.
type Error struct {
	Code   int32
	Params []string
	dev    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("biz error %d: %s", e.Code, e.Text())
}

// Text is the DevTips text sent to the client.
func (e *Error) Text() string {
	if e.dev != "" {
		return e.dev
	}
	return texts[e.Code]
}

// New creates a business error with the default tips text of code.
func New(code int32, params ...string) *Error {
	return &Error{Code: code, Params: params}
}

// WithText creates a business error with a custom tips text.
func WithText(code int32, text string, params ...string) *Error {
	return &Error{Code: code, Params: params, dev: text}
}
