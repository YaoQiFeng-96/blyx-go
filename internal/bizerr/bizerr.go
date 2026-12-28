// Package bizerr defines business errors that the gateway turns into
// TipsMessage pushes (proto id 100001), mirroring the Java TipsCode flow.
package bizerr

import "fmt"

// Tips codes ported from x1-design/constant/TipsCode.java.
const (
	RequestFailed          int32 = 10002
	ServerNotMatch         int32 = 200001
	PlayerNotReady         int32 = 200002
	PlayerNotExist         int32 = 200003
	OpenIDNotEmpty         int32 = 200004
	StringEmpty            int32 = 200008
	OpenIDForbid           int32 = 200012
	PlayerNameHasSensitive int32 = 200014
	RepeatedNick           int32 = 200015

	BattleTypeWrong     int32 = 300001
	BattleHeroEmpty     int32 = 300008
	BattleHeroCantRepeat int32 = 300013
	BattlePosCantRepeat int32 = 300014

	HeroNotExist int32 = 700003
)

var texts = map[int32]string{
	RequestFailed:          "处理请求失败",
	ServerNotMatch:         "服务器ID不匹配",
	PlayerNotReady:         "玩家未完成登陆",
	PlayerNotExist:         "玩家%s不存在",
	OpenIDNotEmpty:         "账户ID不能为空",
	StringEmpty:            "字符串为空",
	OpenIDForbid:           "玩家账号被封禁",
	PlayerNameHasSensitive: "将修改的名字中含有敏感词",
	RepeatedNick:           "该昵称已被占用",
	BattleTypeWrong:        "战斗类型参数错误",
	BattleHeroEmpty:        "出战英雄不能为空",
	BattleHeroCantRepeat:   "出战英雄不能重复",
	BattlePosCantRepeat:    "出战站位不能重复",
	HeroNotExist:           "没有该英雄%s",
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
