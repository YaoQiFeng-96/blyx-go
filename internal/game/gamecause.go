package game

// GameCause codes/descriptions ported from x1-design constant/GameCause.java
// (only the causes used by migrated modules so far).
const (
	GameCauseMainlineHarvest int32 = 400001
	GameCauseMainlineNpcOpen int32 = 400003
	GameCauseMainlineFinTask int32 = 400005
	GameCauseMainlineDrop    int32 = 400006
	GameCauseMainlineBox     int32 = 400007
	GameCauseMainlineRevive  int32 = 400008
	GameCauseMainlineHang    int32 = 400009

	GameCauseBagQuickBuy int32 = 500004

	GameCauseHeroOnCreate int32 = 700001
	GameCauseHeroUpLevel  int32 = 700002
	GameCauseHeroAwaken   int32 = 700003

	GameCauseCampActivateTalent int32 = 900001

	GameCauseHandbookLevelUp int32 = 3900001
	GameCauseHandbookReward  int32 = 3900002
	GameCauseHandbookSuit    int32 = 3900003

	GameCauseEquipChange   int32 = 1200001
	GameCauseEquipSalvage  int32 = 1200002
	GameCauseEquipBagLimit int32 = 1200003

	GameCauseEvilSoulRefine       int32 = 2500001
	GameCauseEvilSoulRefineReward int32 = 2500002
	GameCauseEvilLevelUp          int32 = 2500003
	GameCauseEvilSoulRefineSpeed  int32 = 2500004
	GameCauseEvilBuySpeedUpTime   int32 = 2500005
	GameCauseEvilActive           int32 = 2500006
)

var gameCauseTexts = map[int32]string{
	GameCauseMainlineHarvest:      "主线资源收割",
	GameCauseMainlineNpcOpen:      "NPC开启",
	GameCauseMainlineFinTask:      "完成主线任务",
	GameCauseMainlineDrop:         "主线战斗掉落",
	GameCauseMainlineBox:          "领取主线宝箱",
	GameCauseMainlineRevive:       "主线战斗复活",
	GameCauseMainlineHang:         "主线离线挂机",
	GameCauseBagQuickBuy:          "快捷购买",
	GameCauseHeroOnCreate:         "创号初始化",
	GameCauseHeroUpLevel:          "英雄升级",
	GameCauseHeroAwaken:           "英雄觉醒",
	GameCauseCampActivateTalent:   "训练营激活天赋",
	GameCauseHandbookLevelUp:      "图鉴升级",
	GameCauseHandbookReward:       "图鉴进度奖励",
	GameCauseHandbookSuit:         "图鉴套装激活",
	GameCauseEquipChange:          "装备变更",
	GameCauseEquipSalvage:         "装备分解",
	GameCauseEquipBagLimit:        "装备背包超限",
	GameCauseEvilSoulRefine:       "炼制妖魂",
	GameCauseEvilSoulRefineReward: "领取炼制妖魂奖励",
	GameCauseEvilLevelUp:          "妖傀升级",
	GameCauseEvilSoulRefineSpeed:  "加速炼制妖魂",
	GameCauseEvilBuySpeedUpTime:   "购买炼妖加速时间",
	GameCauseEvilActive:           "妖傀激活",
}

func gameCauseText(code int32) string {
	return gameCauseTexts[code]
}
