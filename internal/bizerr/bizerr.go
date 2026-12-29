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
	ErrorParam             int32 = 200013
	PlayerNameHasSensitive int32 = 200014
	RepeatedNick           int32 = 200015
	PlayerMaxLv            int32 = 200016
	GoldLack               int32 = 200006
	DiamondLack            int32 = 200007

	CodeUnusable    int32 = 210001
	CodeNotFound    int32 = 210002
	CodeUsed        int32 = 210003
	CodeUseSameType int32 = 210004
	CodeExpire      int32 = 210005

	LoginsignLoginRewardTook int32 = 3300001
	LoginsignSignRewardTook  int32 = 3300002
	LoginsignLoginRewardMax  int32 = 3300003

	VipLevelNotEnough    int32 = 3100001
	VipGiftAlreadyBought int32 = 3100002

	MeatLack int32 = 400008
	WoodLack int32 = 400009
	MineLack int32 = 400010

	BagItemLack        int32 = 500001
	ItemTypeNotUse     int32 = 500003
	BagOptionItem      int32 = 500004
	BagItemCantUse     int32 = 500005
	BagGiftConfigError int32 = 500006
	BagFull            int32 = 500007
	HeroFragmentLack   int32 = 700001

	BattleTypeWrong        int32 = 300001
	BattleCantEnter        int32 = 300002
	BattleHeroLock         int32 = 300003
	BattleContextMiss      int32 = 300004
	BattleAllreadyInBattle int32 = 300005
	BattleNoNextZone       int32 = 300006
	BattleCantSwitchHero   int32 = 300007
	BattleHeroEmpty        int32 = 300008
	BattleNoRevive         int32 = 300009
	BattleHasFin           int32 = 300010
	BattleHeroLimit        int32 = 300011
	BattleCantReviveTeam   int32 = 300012
	BattleHeroCantRepeat   int32 = 300013
	BattlePosCantRepeat    int32 = 300014
	BattleZoneNotInit      int32 = 300015
	BattleParamMiss        int32 = 300016

	EquipLack                 int32 = 1200001
	EquipUnidentified         int32 = 1200002
	EquipIdentified           int32 = 1200003
	EquipNoRequiredIdentified int32 = 1200004
	EquipPlayerLevelLack      int32 = 1200005
	EquipTakeOff              int32 = 1200006
	EquipLock                 int32 = 1200007
	EquipSalvageFail          int32 = 1200008
	EquipDataError            int32 = 1200009
	EquipWearing              int32 = 1200010
	EquipLimit                int32 = 1200011

	CostIsEmpty    int32 = 900001
	LevelNotEnough int32 = 900002

	HandbookNoElement      int32 = 3900001
	HandbookMaxLv          int32 = 3900002
	HandbookLevelUpUnreach int32 = 3900003
	HandbookMaxProcessor   int32 = 3900004
	HandbookPointLack      int32 = 3900005
	HandbookRewardLimit    int32 = 3900006
	HandbookRewardTook     int32 = 3900007
	HandbookSuitActived    int32 = 3900008
	HandbookSuitLack       int32 = 3900009

	Camping                 int32 = 400001
	NotCamping              int32 = 400002
	MainlineNoTheScene      int32 = 400003
	MainlineLock            int32 = 400004
	MainlineCanHarvest      int32 = 400005
	MainlineNoHarvest       int32 = 400006
	MainlineHarvested       int32 = 400007
	NotInMainline           int32 = 400011
	FogOpened               int32 = 400012
	TeleportOpened          int32 = 400013
	NpcOpened               int32 = 400014
	MainlineTaskUnfin       int32 = 400015
	MainlineTaskAllFin      int32 = 400016
	MainlineStageFront      int32 = 400017
	MainlineNoGiveUp        int32 = 400018
	MainlineNoTypeBox       int32 = 400019
	MainlineBoxTimeout      int32 = 400020
	MainlineBoxNotRefresh   int32 = 400021
	MainlineTaskError       int32 = 400022
	MainlineTaskNotCurr     int32 = 400023
	MainlineJumpTaskForward int32 = 400024
	MainlinePortalMiss      int32 = 400025
	FogLevelLimit           int32 = 400026
	CampNoTime              int32 = 400027
	CampAdvNotEnd           int32 = 400028
	CampAdvNoNum            int32 = 400029

	HeroNotExist           int32 = 700003
	HeroAwakenNeedLv       int32 = 700004
	HeroFragmentLack2      int32 = 700005
	HeroAwakenPieceNotSelf int32 = 700006
	HeroQualityNotMatch    int32 = 700007
	HeroSameHeroPiece      int32 = 700008
	HeroSubFragmentLack    int32 = 700009

	MailNotExist      int32 = 600001
	MailReceives      int32 = 600002
	MailNoAttachment  int32 = 600003
	MailNoReceives    int32 = 600004
	MailUnread        int32 = 600005
	MailCapacityLimit int32 = 600006
	MailNoReward      int32 = 600007

	HomeProduceLevelLack           int32 = 1500001
	HomeBuildingActivated          int32 = 1500002
	HomeProduceUnactivated         int32 = 1500003
	HomeProduceEmpty               int32 = 1500005
	HomeProduceNotOpenPrecondition int32 = 1500006
	HomeProduceMaxUp               int32 = 1500010

	EviFragmentLack    int32 = 2500001
	EviFurnaceEnough   int32 = 2500002
	EviFurnaceUndone   int32 = 2500003
	EviIdentityWrong   int32 = 2500004
	EviFurnaceEmpty    int32 = 2500005
	EviMaxLevel        int32 = 2500006
	EviSpeedupTimeLack int32 = 2500007
	EviPosError        int32 = 2500009
	EviNoRunning       int32 = 2500010

	ChatHasSensitive int32 = 3600001
	ChatChannelMiss  int32 = 3600002

	ArenaRefreshCd      int32 = 3800001
	ArenaCompetitorMiss int32 = 3800002
	ArenaFighterNull    int32 = 3800003

	AchievementTaskRewardTook int32 = 3700001
	AchievementTaskUnDone     int32 = 3700002
	AchievementPointNoMore    int32 = 3700003
	AchievementPointLack      int32 = 3700004

	FairyPearlLack             int32 = 2400001
	EquipMaterialsLack         int32 = 2400002
	ExchangePointsLack         int32 = 2400003
	PurgatoryPointsLack        int32 = 2400004
	ExchangeAchieveLimit       int32 = 2400005
	ExchangeShopIdWrong        int32 = 2400006
	ExchangeProductIdWrong     int32 = 2400007
	ExchangeProductCannotBuy   int32 = 2400008
	ExchangeConditionIncorrect int32 = 2400009
	ExchangeNotRightRound      int32 = 2400010

	PrivilegeNormalNotChoose  int32 = 3400001
	PrivilegeNormalNotEnd     int32 = 3400002
	PrivilegeNormalNotOpen    int32 = 3400003
	PrivilegeNormalTook       int32 = 3400004
	PrivilegeNormalExpNotFull int32 = 3400005

	GoldenPigOnlyOneZone    int32 = 1700001
	GoldenPigNoHeroSwitch   int32 = 1700002
	GoldenPigNoRevive       int32 = 1700003
	GoldenPigChallengeLimit int32 = 1700004
	GoldenPigChallengeFront int32 = 1700005
	GoldenPigChallenging    int32 = 1700006
	GoldenPigMaxStage       int32 = 1700007

	TowerOnlyOneZone    int32 = 1800001
	TowerNoHeroSwitch   int32 = 1800002
	TowerNoRevive       int32 = 1800003
	TowerChallengeFront int32 = 1800004
	TowerChallenging    int32 = 1800005
	TowerNeedElement    int32 = 1800006
	TowerNoChallenge    int32 = 1800007

	PromotionNotFound   int32 = 2100001
	PromotionNotYours   int32 = 2100002
	PromotionNotMatch   int32 = 2100003
	PromotionNotRunning int32 = 2100004
	PromotionNotOpening int32 = 2100005
	ZLNoReward          int32 = 2100101
	ZLBuyHigh           int32 = 2100102
	ZLMaxLevel          int32 = 2100103
	QRMBTaskNull        int32 = 2100701
	QRMBTaskNotFin      int32 = 2100702
	QRMBTaskRewardTook  int32 = 2100703
	QRMBFinalNotFin     int32 = 2100704
	QRMBFinalRewardTook int32 = 2100705
	HDMBTaskError       int32 = 2101001
	HDMBTaskUnDone      int32 = 2101002
	HDMBTaskEmpty       int32 = 2101003
	MRCZRewardTook      int32 = 2101101
	MRCZRewardLock      int32 = 2101102
	TTTTQErrorParam     int32 = 2100401
	TTTTQNoReward       int32 = 2100402
	TTTTQVipLack        int32 = 2100403
	TTTTQRoundLock      int32 = 2100404
	TTTTQBought         int32 = 2100405
	CZJJBought          int32 = 2100601
	CZJJRoundLock       int32 = 2100602
	CZJJTookReward      int32 = 2100603
	CZJJLevelLack       int32 = 2100604
	ZGBuyLimit          int32 = 2100901
	ZGTypeError         int32 = 2100902

	DungeonZoneOver                 int32 = 2200001
	DungeonZonePass                 int32 = 2200002
	DungeonTickenLack               int32 = 2200003
	DungeonPreconditionNotCompleted int32 = 2200004
	DungeonSettlementTime           int32 = 2200005
	DungeonZoneWrong                int32 = 2200006
	DungeonZoneNotClear             int32 = 2200007
	PurgatoryZoneOver               int32 = 2600001
	PurgatoryBeforeUndone           int32 = 2600002
	PurgatoryHaveFreeTimes          int32 = 2600003
	PurgatoryLevelNotDone           int32 = 2600004
	PurgatoryPlusTimesEmpty         int32 = 2600005
	PurgatoryZoneWrong              int32 = 2600006
	VillageOnlyOneZone              int32 = 2700001
	VillageTicketEmpty              int32 = 2700002
	VillageLevelUnfinished          int32 = 2700003
	VillagePointLack                int32 = 2700004
	VillageBuildLimit               int32 = 2700005

	RechargeServiceMiss int32 = 1900001

	XSLBNotEmptyCondition int32 = 2100501
	XSLBExpired           int32 = 2100502

	FirstRechargeHasBuy              int32 = 2800001
	FirstRechargeNoBuy               int32 = 2800002
	FirstRechargeReceivedReward      int32 = 2800003
	FirstRechargeRewardWrong         int32 = 2800004
	FirstRechargeReceivedTodayReward int32 = 2800005

	DayRechargeRewardWrong        int32 = 2900001
	DayRechargeReceivedFreeReward int32 = 2900002
	DayRechargeNeedFirstRecharge  int32 = 2900003
	DayRechargeRoundWrong         int32 = 2900004

	RecruitFail                 int32 = 1600001
	RecruitPoolIsEmpty          int32 = 1600002
	RecruitRefreshWrong         int32 = 1600003
	RecruitPointLack            int32 = 1600004
	RecruitRefreshTypeWrong     int32 = 1600005
	RecruitActivated            int32 = 1600006
	RecruitNotOpening           int32 = 1600007
	RecruitNotActivate          int32 = 1600008
	RecruitInitialMultipleWrong int32 = 1600009
	RecruitOpenMultiple         int32 = 1600010
	RecruitSeeAdEmpty           int32 = 1600011
	RecruitNoNeed               int32 = 1600012

	TreasureBuyConditionSatisfy int32 = 3000001
	TreasureBuyLimit            int32 = 3000002
	TreasureChooseWrong         int32 = 3000003

	RankNoData           int32 = 2300001
	RankSelfNoData       int32 = 2300002
	RankReceivedReward   int32 = 2300003
	RankNoReceivedReward int32 = 2300004
	RankTypeMiss         int32 = 2300005
)

var texts = map[int32]string{
	DesignNotFound:                   "配置未找到",
	RequestFailed:                    "处理请求失败",
	ServerNotMatch:                   "服务器ID不匹配",
	PlayerNotReady:                   "玩家未完成登陆",
	PlayerNotExist:                   "玩家%s不存在",
	OpenIDNotEmpty:                   "账户ID不能为空",
	StringEmpty:                      "字符串为空",
	OpenIDForbid:                     "玩家账号被封禁",
	ErrorParam:                       "参数%s错误",
	PlayerNameHasSensitive:           "将修改的名字中含有敏感词",
	RepeatedNick:                     "该昵称已被占用",
	PlayerMaxLv:                      "角色等级已满",
	GoldLack:                         "金币不足",
	DiamondLack:                      "仙玉不足",
	CodeUnusable:                     "兑换码服务暂时无法使用，请稍后再尝试",
	CodeNotFound:                     "兑换码无效",
	CodeUsed:                         "兑换码已被使用",
	CodeUseSameType:                  "已使用过同类兑换码",
	CodeExpire:                       "兑换码已经过期",
	LoginsignLoginRewardTook:         "登陆天数不足",
	LoginsignSignRewardTook:          "今天的签到奖励已经领取",
	LoginsignLoginRewardMax:          "已经没有更多的登录奖励可领取",
	VipLevelNotEnough:                "vip等级不足",
	VipGiftAlreadyBought:             "该vip等级礼包已购买",
	MeatLack:                         "肉不足",
	WoodLack:                         "木材不足",
	MineLack:                         "矿不足",
	BagItemLack:                      "道具不足",
	ItemTypeNotUse:                   "道具不可使用",
	BagOptionItem:                    "自选礼包",
	BagItemCantUse:                   "该道具无法使用",
	BagGiftConfigError:               "礼品组配置错误",
	BagFull:                          "背包已满",
	HeroFragmentLack:                 "英雄碎片不足",
	BattleTypeWrong:                  "战斗类型参数错误",
	BattleCantEnter:                  "当前无法进入该战斗",
	BattleHeroLock:                   "英雄未激活%s",
	BattleContextMiss:                "还没有进入战斗",
	BattleAllreadyInBattle:           "已经在该类型的战斗中",
	BattleNoNextZone:                 "该场景没有后续区域了",
	BattleCantSwitchHero:             "%s战斗无法更换出战英雄",
	BattleHeroEmpty:                  "出战英雄不能为空",
	BattleNoRevive:                   "该战斗复活次数已经用完",
	BattleHasFin:                     "该战斗已经结束，无需放弃",
	BattleHeroLimit:                  "出战英雄数量超出限制",
	BattleCantReviveTeam:             "%s战斗不能进行团队复活",
	BattleHeroCantRepeat:             "出战英雄不能重复",
	BattlePosCantRepeat:              "出战站位不能重复",
	BattleZoneNotInit:                "区域%s数据还没有请求初始化",
	BattleParamMiss:                  "缺少战斗参数",
	EquipLack:                        "没有该装备",
	EquipUnidentified:                "该装备未鉴定",
	EquipIdentified:                  "该装备已鉴定",
	EquipNoRequiredIdentified:        "该装备不需要鉴定",
	EquipPlayerLevelLack:             "玩家等级不足",
	EquipTakeOff:                     "装备需要先脱下",
	EquipLock:                        "装备已锁定，无法分解",
	EquipSalvageFail:                 "分解装备失败",
	EquipDataError:                   "装备数据错误，未找到ID为%s的装备",
	EquipWearing:                     "已经穿戴该装备",
	EquipLimit:                       "装备背包无法容纳奖励中的所有装备，请清理装备背包",
	CostIsEmpty:                      "激活天赋消耗出错",
	LevelNotEnough:                   "玩家等级不足",
	HandbookNoElement:                "该图鉴元素不在该图鉴下",
	HandbookMaxLv:                    "该图鉴已经满级",
	HandbookLevelUpUnreach:           "还没有达到提升该图鉴的要求",
	HandbookMaxProcessor:             "没有更多的进度积分奖励可以领取了",
	HandbookPointLack:                "还没有达到领取该奖励的积分要求",
	HandbookRewardLimit:              "还没有达到领取该奖励的条件",
	HandbookRewardTook:               "该图鉴奖励已经领取",
	HandbookSuitActived:              "该图鉴套装已经激活",
	HandbookSuitLack:                 "还没有达到激活该套装的条件",
	Camping:                          "当前已经在露营中",
	NotCamping:                       "当前不在露营中",
	MainlineNoTheScene:               "主线场景未定义该地图%s",
	MainlineLock:                     "主线场景%s还没有解锁",
	MainlineCanHarvest:               "主线场景中才能进行收割",
	MainlineNoHarvest:                "未找到收割物%s",
	MainlineHarvested:                "该收割物已经被收获",
	NotInMainline:                    "当前不在主线场景中",
	FogOpened:                        "该迷雾区域已经开启",
	TeleportOpened:                   "该传送点已经开启",
	NpcOpened:                        "该NPC已经缴纳完成",
	MainlineTaskUnfin:                "该主线任务还没有完成",
	MainlineTaskAllFin:               "该主线任务系列已经全部完成",
	MainlineStageFront:               "需先通关该主线场景的前置难度",
	MainlineNoGiveUp:                 "无法放弃当前的主线挑战",
	MainlineNoTypeBox:                "没有该类型的宝箱可以领取",
	MainlineBoxTimeout:               "该宝箱已经消失",
	MainlineBoxNotRefresh:            "地图宝箱的刷新时间未到",
	MainlineTaskError:                "主线任务%s数据出错",
	MainlineTaskNotCurr:              "该任务不属于当前主线",
	MainlineJumpTaskForward:          "GM跳任务只能往前跳",
	MainlinePortalMiss:               "回城传送门还未设置",
	FogLevelLimit:                    "还没到达解锁迷雾的等级",
	CampNoTime:                       "今天已经没有露营时间了",
	CampAdvNotEnd:                    "当前还在高级露营中",
	CampAdvNoNum:                     "今天高级露营次数已用光",
	HeroNotExist:                     "没有该英雄%s",
	HeroAwakenNeedLv:                 "该英雄等级还未达到觉醒要求",
	HeroFragmentLack2:                "英雄碎片不足",
	HeroAwakenPieceNotSelf:           "觉醒中的素材英雄碎片不能是本英雄",
	HeroQualityNotMatch:              "素材英雄的品质不符合要求",
	HeroSameHeroPiece:                "相同英雄不能作为两种素材",
	HeroSubFragmentLack:              "素材英雄碎片不足",
	MailNotExist:                     "未找到ID为%s的邮件",
	MailReceives:                     "附件已领取",
	MailNoAttachment:                 "该邮件没有附件",
	MailNoReceives:                   "附件未领取",
	MailUnread:                       "邮件未读",
	MailCapacityLimit:                "背包容量已到达上限，请清理背包",
	MailNoReward:                     "邮件中没有奖励可以领取",
	HomeProduceLevelLack:             "开启家园产出池等级不足",
	HomeBuildingActivated:            "家园建筑已激活",
	HomeProduceUnactivated:           "家园产出池未激活",
	HomeProduceEmpty:                 "当前没有资源可以领取",
	HomeProduceNotOpenPrecondition:   "该建筑未完成前置条件",
	HomeProduceMaxUp:                 "家园资源池已满级",
	EviFragmentLack:                  "妖碎片不足",
	EviFurnaceEnough:                 "炼妖炉已满",
	EviFurnaceUndone:                 "炼妖未结束",
	EviIdentityWrong:                 "妖傀ID有误",
	EviFurnaceEmpty:                  "没有妖魂在炼制",
	EviMaxLevel:                      "该妖已经满级",
	EviSpeedupTimeLack:               "炼妖加速已用完",
	EviPosError:                      "炼妖位置参数错误",
	EviNoRunning:                     "当前没有正在进行的炼妖",
	ChatHasSensitive:                 "聊天信息含有敏感信息",
	ChatChannelMiss:                  "未找到该聊天频道%s",
	ArenaRefreshCd:                   "刷新还在冷却中",
	ArenaCompetitorMiss:              "该玩家不在你的挑战列表中",
	ArenaFighterNull:                 "挑战信息已失效，请重新开始挑战",
	AchievementTaskRewardTook:        "该成就奖励已经领取",
	AchievementTaskUnDone:            "该成就还没有达成",
	AchievementPointNoMore:           "已经没有更多的成就点数奖励",
	AchievementPointLack:             "还没有达到领取该奖励的成就点数",
	FairyPearlLack:                   "成仙珠不足",
	EquipMaterialsLack:               "装备积分不足",
	ExchangePointsLack:               "兑换积分不足",
	PurgatoryPointsLack:              "炼狱积分不足",
	ExchangeAchieveLimit:             "兑换数量达到上限",
	ExchangeShopIdWrong:              "商店ID不正确%s",
	ExchangeProductIdWrong:           "商品ID不正确%s",
	ExchangeProductCannotBuy:         "商品不可购买",
	ExchangeConditionIncorrect:       "条件不达标",
	ExchangeNotRightRound:            "商定期数不匹配",
	PrivilegeNormalNotChoose:         "还没有挑选自选道具",
	PrivilegeNormalNotEnd:            "该特权还没有失效",
	PrivilegeNormalNotOpen:           "该特权还没有开通",
	PrivilegeNormalTook:              "今日的特权奖励已经领取",
	PrivilegeNormalExpNotFull:        "特权经验池还没有蓄满",
	GoldenPigOnlyOneZone:             "黄金猪挑战只有一个区域",
	GoldenPigNoHeroSwitch:            "黄金猪挑战中不能更换英雄",
	GoldenPigNoRevive:                "黄金猪挑战中不能进行团灭复活",
	GoldenPigChallengeLimit:          "今日黄金猪挑战次数已达上限",
	GoldenPigChallengeFront:          "需要先通关上一难度才能挑战",
	GoldenPigChallenging:             "当前已经正在挑战黄金猪",
	GoldenPigMaxStage:                "没有更高难度的黄金猪挑战",
	TowerOnlyOneZone:                 "试炼之塔挑战只有一个区域",
	TowerNoHeroSwitch:                "试炼之塔挑战中不能更换英雄",
	TowerNoRevive:                    "试炼之塔挑战中不能进行团灭复活",
	TowerChallengeFront:              "需要先通关上一难度才能挑战",
	TowerChallenging:                 "当前已经正在挑战试炼之塔",
	TowerNeedElement:                 "该试炼之塔挑战只能上阵指定种族的英雄",
	TowerNoChallenge:                 "该塔在当前时间不可挑战",
	PromotionNotFound:                "未找到%s的活动",
	PromotionNotYours:                "该活动不在你所在的服务器进行",
	PromotionNotMatch:                "活动%s类型错误",
	PromotionNotRunning:              "活动%s不在进行中",
	PromotionNotOpening:              "活动%s不在开启中",
	ZLNoReward:                       "当前战令没有奖励可以领取",
	ZLBuyHigh:                        "该战令已购买高级奖品",
	ZLMaxLevel:                       "该战令已满级",
	QRMBTaskNull:                     "未找到该七日目标任务%s",
	QRMBTaskNotFin:                   "该七日目标任务还没有完成",
	QRMBTaskRewardTook:               "该七日目标任务奖励已经领取",
	QRMBFinalNotFin:                  "该七日目标阶段奖励目标还没有完成",
	QRMBFinalRewardTook:              "该七日目标阶段奖励已经领取",
	HDMBTaskError:                    "未找到该任务数据",
	HDMBTaskUnDone:                   "该任务还没有完成",
	HDMBTaskEmpty:                    "该任务奖励已经领取",
	MRCZRewardTook:                   "该奖励已经领取",
	MRCZRewardLock:                   "还没有达到领取该奖励的条件",
	TTTTQErrorParam:                  "塔类型参数错误%s",
	TTTTQNoReward:                    "当前没有通天塔特权奖励可以领取",
	TTTTQVipLack:                     "还没有达到购买该通天塔特权奖励的VIP等级要求",
	TTTTQRoundLock:                   "该商品不在本期活动中",
	TTTTQBought:                      "你已经购买该商品",
	CZJJBought:                       "你已经购买本期成长基金",
	CZJJRoundLock:                    "只能购买本期商品",
	CZJJTookReward:                   "已经领取该奖励",
	CZJJLevelLack:                    "你的等级还没有达到领取奖励的要求",
	ZGBuyLimit:                       "该商品已售罄",
	ZGTypeError:                      "该商品类型错误",
	DungeonZoneOver:                  "该地下城区域已完结",
	DungeonZonePass:                  "该主线地下城已通过",
	DungeonTickenLack:                "该地下城门票不足",
	DungeonPreconditionNotCompleted:  "上一关卡未完成",
	DungeonSettlementTime:            "副本处于赛季结算时间",
	DungeonZoneWrong:                 "请按顺序挑战副本",
	DungeonZoneNotClear:              "还没有完全击败副本中的怪物",
	PurgatoryZoneOver:                "该炼狱区域已探索完成",
	PurgatoryBeforeUndone:            "上一阶未通过",
	PurgatoryHaveFreeTimes:           "还有免费洗炼次数",
	PurgatoryLevelNotDone:            "当前关卡未通过",
	PurgatoryPlusTimesEmpty:          "加成次数已用完",
	PurgatoryZoneWrong:               "请按顺序挑战副本",
	VillageOnlyOneZone:               "仙境守卫只有一个区域",
	VillageTicketEmpty:               "仙境守卫门票不足",
	VillageLevelUnfinished:           "当前关卡未通过",
	VillagePointLack:                 "仙境守卫积分不足",
	VillageBuildLimit:                "仙境守卫防御建筑到达上限",
	RechargeServiceMiss:              "充值商品%s配置错误",
	XSLBNotEmptyCondition:            "为满足该礼包购买条件",
	XSLBExpired:                      "该限时礼包已经超时",
	FirstRechargeHasBuy:              "已经完成首充",
	FirstRechargeNoBuy:               "没有首充",
	FirstRechargeReceivedReward:      "已领取当天首充奖励",
	FirstRechargeRewardWrong:         "需要先领取前一天的奖励",
	FirstRechargeReceivedTodayReward: "今天奖励已经领取",
	DayRechargeRewardWrong:           "不可重复购买",
	DayRechargeReceivedFreeReward:    "免费好礼已经领取",
	DayRechargeNeedFirstRecharge:     "首充后解锁",
	DayRechargeRoundWrong:            "还没有达到购买该轮商品的条件",
	RecruitFail:                      "招募随机英雄失败",
	RecruitPoolIsEmpty:               "招募抽取池为空",
	RecruitRefreshWrong:              "刷新条件不正确",
	RecruitPointLack:                 "招募积分不足",
	RecruitRefreshTypeWrong:          "刷新类型有误",
	RecruitActivated:                 "酒馆已经激活",
	RecruitNotOpening:                "功能未开启",
	RecruitNotActivate:               "酒馆未激活",
	RecruitInitialMultipleWrong:      "初始倍率不正确",
	RecruitOpenMultiple:              "累计召唤10次后开放多倍召唤功能",
	RecruitSeeAdEmpty:                "广告刷新次数已经用完",
	RecruitNoNeed:                    "不需要进行这种类型的招募刷新",
	TreasureBuyConditionSatisfy:      "未满足购买条件",
	TreasureBuyLimit:                 "到达购买上限",
	TreasureChooseWrong:              "未选择自选商品",
	RankNoData:                       "该排行榜没有数据",
	RankSelfNoData:                   "该排行榜自身数据丢失",
	RankReceivedReward:               "该排行榜奖励已领取",
	RankNoReceivedReward:             "该排行榜奖励未达成",
	RankTypeMiss:                     "该排行榜类型错误",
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

// CustomText returns the explicit WithText override, if any. The gateway skips
// LanguageTips lookup for custom texts (Java has no custom-text errors; all
// business errors go through LanguageTipsCache).
func (e *Error) CustomText() (string, bool) {
	if e.dev != "" {
		return e.dev, true
	}
	return "", false
}

// New creates a business error with the default tips text of code.
func New(code int32, params ...string) *Error {
	return &Error{Code: code, Params: params}
}

// WithText creates a business error with a custom tips text.
func WithText(code int32, text string, params ...string) *Error {
	return &Error{Code: code, Params: params, dev: text}
}
