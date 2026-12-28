package game

// GameCause codes/descriptions ported from x1-design constant/GameCause.java
// (only the causes used by migrated modules so far).
const (
	GameCauseDungeonEnter      int32 = 2200001
	GameCauseDungeonDrop       int32 = 2200002
	GameCauseDungeonPass       int32 = 2200003
	GameCauseDungeonRankFinish int32 = 2200004

	GameCauseTTTTQReward     int32 = 2100401
	GameCauseCZJJReward      int32 = 2100601
	GameCauseZGFreeReward    int32 = 2100901
	GameCauseZLEXPBuyLevel   int32 = 2100101
	GameCauseZLEXPReward     int32 = 2100102
	GameCauseZLGoalReward    int32 = 2100103
	GameCauseQRMBTaskReward  int32 = 2100701
	GameCauseQRMBFinalReward int32 = 2100702
	GameCauseKFCBRankReward  int32 = 2100801
	GameCauseHDMBTaskReward  int32 = 2101001
	GameCauseMRCZReward      int32 = 2101101

	GameCauseBattleEnter     int32 = 300002
	GameCauseMainlineHarvest int32 = 400001
	GameCauseMainlineNpcOpen int32 = 400003
	GameCauseMainlineFinTask int32 = 400005
	GameCauseMainlineDrop    int32 = 400006
	GameCauseMainlineBox     int32 = 400007
	GameCauseMainlineRevive  int32 = 400008
	GameCauseMainlineHang    int32 = 400009

	GameCauseBagAutoUse   int32 = 500001
	GameCauseBagRandomUse int32 = 500002
	GameCauseBagOption    int32 = 500003
	GameCauseBagQuickBuy  int32 = 500004

	GameCauseHeroOnCreate int32 = 700001
	GameCauseHeroUpLevel  int32 = 700002
	GameCauseHeroAwaken   int32 = 700003

	GameCauseGiftCodeUse int32 = 210001

	GameCauseExchangeProduct int32 = 2400001

	GameCauseLoginsignLogin int32 = 3300001
	GameCauseLoginsignSign  int32 = 3300002

	GameCauseVipBuyLevelGift int32 = 3100001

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

	GameCauseMailTakeReward int32 = 600001
	GameCauseMailSys        int32 = 600002

	GameCauseDailyWeeklyActiveBoxReward int32 = 1400001
	GameCauseDailyWeeklyTask            int32 = 1400002

	GameCauseAchievementTask  int32 = 3700001
	GameCauseAchievementPoint int32 = 3700002

	GameCausePrivilegeNormalDaily int32 = 3400001
	GameCausePrivilegeNormalExp   int32 = 3400002

	GameCauseGoldenPigPass   int32 = 1700001
	GameCauseGoldenPigTicket int32 = 1700002

	GameCauseTowerPass   int32 = 1800001
	GameCauseTowerReward int32 = 1800002

	GameCauseVillageTicket     int32 = 2700001
	GameCauseVillageComplete   int32 = 2700002
	GameCauseVillageSweep      int32 = 2700003
	GameCauseVillageChallenge  int32 = 2700004
	GameCauseVillageBuild      int32 = 2700005
	GameCauseVillageRankFinish int32 = 2700006

	GameCausePurgatoryPass       int32 = 2600001
	GameCausePurgatoryBuyRefine  int32 = 2600002
	GameCausePurgatoryBuyPlus    int32 = 2600003
	GameCausePurgatoryRefine     int32 = 2600004
	GameCausePurgatoryChallenge  int32 = 2600005
	GameCausePurgatoryRankFinish int32 = 2600006

	GameCauseRecharge        int32 = 1900001
	GameCauseRechargeVirtual int32 = 1900002
	GameCauseRechargeVoucher int32 = 1900003

	GameCauseFirstRechargeReward        int32 = 2800001
	GameCauseEverydayRechargeFreeReward int32 = 2900001

	GameCauseRecruit        int32 = 1600001
	GameCauseRecruitRefresh int32 = 1600002
	GameCauseRecruitActive  int32 = 1600003

	GameCauseTreasureFreeReward int32 = 3000001

	GameCauseRankReward int32 = 2300001

	GameCauseForceChangeName int32 = 200002
	GameCauseGodFinger       int32 = 800002
)

var gameCauseTexts = map[int32]string{
	GameCauseDungeonEnter:               "地下城进入",
	GameCauseDungeonDrop:                "地下城战斗掉落",
	GameCauseDungeonPass:                "地下城挑战通关",
	GameCauseDungeonRankFinish:          "副本赛季结算奖励",
	GameCauseTTTTQReward:                "通天塔特权奖励",
	GameCauseCZJJReward:                 "成长基金奖励",
	GameCauseZGFreeReward:               "直购免费奖励",
	GameCauseZLEXPBuyLevel:              "经验战令购买等级",
	GameCauseZLEXPReward:                "经验战令购买等级",
	GameCauseZLGoalReward:               "目标战令领取奖励",
	GameCauseQRMBTaskReward:             "七日目标任务奖励",
	GameCauseQRMBFinalReward:            "七日目标阶段奖励",
	GameCauseKFCBRankReward:             "伙伴战力榜排名奖励",
	GameCauseHDMBTaskReward:             "活动目标任务奖励",
	GameCauseMRCZReward:                 "每日充值奖励",
	GameCauseMainlineHarvest:            "主线资源收割",
	GameCauseMainlineNpcOpen:            "NPC开启",
	GameCauseMainlineFinTask:            "完成主线任务",
	GameCauseMainlineDrop:               "主线战斗掉落",
	GameCauseMainlineBox:                "领取主线宝箱",
	GameCauseMainlineRevive:             "主线战斗复活",
	GameCauseMainlineHang:               "主线离线挂机",
	GameCauseBagAutoUse:                 "自动使用礼包",
	GameCauseBagRandomUse:               "随机礼包",
	GameCauseBagOption:                  "自选礼包",
	GameCauseBagQuickBuy:                "快捷购买",
	GameCauseHeroOnCreate:               "创号初始化",
	GameCauseHeroUpLevel:                "英雄升级",
	GameCauseHeroAwaken:                 "英雄觉醒",
	GameCauseGiftCodeUse:                "使用兑换码",
	GameCauseExchangeProduct:            "兑换商品",
	GameCauseLoginsignLogin:             "登录奖励",
	GameCauseLoginsignSign:              "签到奖励",
	GameCauseVipBuyLevelGift:            "购买vip等级礼包",
	GameCauseCampActivateTalent:         "训练营激活天赋",
	GameCauseHandbookLevelUp:            "图鉴升级",
	GameCauseHandbookReward:             "图鉴进度奖励",
	GameCauseHandbookSuit:               "图鉴套装激活",
	GameCauseBattleEnter:                "进入主线战斗",
	GameCauseEquipChange:                "装备变更",
	GameCauseEquipSalvage:               "装备分解",
	GameCauseEquipBagLimit:              "装备背包超限",
	GameCauseEvilSoulRefine:             "炼制妖魂",
	GameCauseEvilSoulRefineReward:       "领取炼制妖魂奖励",
	GameCauseEvilLevelUp:                "妖傀升级",
	GameCauseEvilSoulRefineSpeed:        "加速炼制妖魂",
	GameCauseEvilBuySpeedUpTime:         "购买炼妖加速时间",
	GameCauseEvilActive:                 "妖傀激活",
	GameCauseMailTakeReward:             "领取邮件附件",
	GameCauseMailSys:                    "后台系统邮件",
	GameCauseDailyWeeklyActiveBoxReward: "日常周常活跃宝箱奖励",
	GameCauseDailyWeeklyTask:            "日常周常任务奖励",
	GameCauseAchievementTask:            "成就任务奖励",
	GameCauseAchievementPoint:           "成就点数奖励",
	GameCausePrivilegeNormalDaily:       "普通特权每日奖励",
	GameCausePrivilegeNormalExp:         "普通特权经验池奖励",
	GameCauseGoldenPigPass:              "黄金猪挑战通关",
	GameCauseGoldenPigTicket:            "黄金猪挑战门票",
	GameCauseTowerPass:                  "试炼之塔挑战通关",
	GameCauseTowerReward:                "爬塔每日邮件",
	GameCauseVillageTicket:              "村庄保卫门票",
	GameCauseVillageComplete:            "挑战村庄保卫",
	GameCauseVillageSweep:               "村庄保卫扫荡",
	GameCauseVillageChallenge:           "村庄保卫挑战",
	GameCauseVillageBuild:               "村庄保卫建造栅栏",
	GameCauseVillageRankFinish:          "村庄保卫赛季结算奖励",
	GameCausePurgatoryPass:              "炼狱轮回挑战通过",
	GameCausePurgatoryBuyRefine:         "购买洗炼道具",
	GameCausePurgatoryBuyPlus:           "购买洗炼道具",
	GameCausePurgatoryRefine:            "洗炼",
	GameCausePurgatoryChallenge:         "炼狱轮回挑战",
	GameCausePurgatoryRankFinish:        "炼狱轮回赛季结算奖励",
	GameCauseRecharge:                   "充值",
	GameCauseRechargeVirtual:            "虚拟充值GM充值",
	GameCauseRechargeVoucher:            "代金券充值",
	GameCauseFirstRechargeReward:        "首充奖励",
	GameCauseEverydayRechargeFreeReward: "每日首充免费奖励",
	GameCauseRecruit:                    "招募",
	GameCauseRecruitRefresh:             "招募刷新",
	GameCauseRecruitActive:              "招募解锁",
	GameCauseTreasureFreeReward:         "珍宝阁免费奖励",
	GameCauseRankReward:                 "排行榜奖励",
	GameCauseForceChangeName:            "强制修改名字",
	GameCauseGodFinger:                  "金手指",
}

func gameCauseText(code int32) string {
	return gameCauseTexts[code]
}
