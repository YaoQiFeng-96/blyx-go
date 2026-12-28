package design

import (
	"os"
	"path/filepath"
	"testing"
)

func writeCSV(t *testing.T, dir, file, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadTables(t *testing.T) {
	dir := t.TempDir()
	writeCSV(t, dir, "3常量表_BattleConst.csv",
		"\"#name BattleConst\",\"#unique id\",\"#const keyCol typeCol valueCol\"\n"+
			"\"id\",\"keyCol\",\"typeCol\",\"valueCol\"\n"+
			"\"int\",\"string\",\"string\",\"string\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"属性ID\",\"键名\",\"值类型\",\"值\"\n"+
			"\"1\",\"hero_on_create\",\"reward\",\"1020001#1\"\n"+
			"\"2\",\"mainline_box_time\",\"int\",\"90\"\n"+
			"\"3\",\"troop_init_num\",\"int\",\"3\"\n"+
			"\"4\",\"multi_reward\",\"reward[]\",\"1#10|2#20\"\n"+
			"\"5\",\"hero_init_attr\",\"attr[]\",\"210#800|209#10000\"\n"+
			"\"6\",\"final_skill_factor\",\"int[]\",\"1#1\"\n"+
			"\"7\",\"fighting_factor\",\"float[]\",\"4#1#0.5#0.25#0.5#0.5#0.5#0.05#0.25#0.25#0.25\"\n")
	writeCSV(t, dir, "G功能开启表_FunctionOpen.csv",
		"\"#name FunctionOpen\",\"#unique id\"\n"+
			"\"id\",\"openCondition\",\"hide\"\n"+
			"\"int\",\"keyv[]\",\"int\"\n"+
			"\"*\",\"*\",\"S\"\n"+
			"\"功能ID\",\"开启条件\",\"屏蔽充值\"\n"+
			"\"10001\",\"1#5\",\"0\"\n"+
			"\"10006\",\"6#10015\",\"1\"\n")
	writeCSV(t, dir, "J家园产出池等级表_HomeProducePool.csv",
		"\"#name HomeProducePool\",\"#unique id\"\n"+
			"\"id\",\"buildingId\",\"level\",\"upCost\",\"maxStore\",\"produceGap\",\"produceType\",\"produce\"\n"+
			"\"int\",\"int\",\"int\",\"cost\",\"long\",\"int\",\"int\",\"long\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"建筑物ID\",\"资源池等级\",\"升级消耗\",\"最大容量\",\"产出间隔秒\",\"产出的道具ID\",\"每个时间间隔产出的数量\"\n"+
			"\"1\",\"200\",\"1\",\"4#100\",\"100\",\"900\",\"4\",\"10\"\n"+
			"\"2\",\"200\",\"2\",\"4#200\",\"120\",\"810\",\"4\",\"12\"\n")
	writeCSV(t, dir, "J家园仓库容量表_HomeStoreHouse.csv",
		"\"#name HomeStoreHouse\",\"#unique id\"\n"+
			"\"id\",\"meat\",\"wood\",\"mine\"\n"+
			"\"int\",\"long\",\"long\",\"long\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"等级\",\"肉容量\",\"木容量\",\"矿容量\"\n"+
			"\"0\",\"600\",\"700\",\"800\"\n"+
			"\"1\",\"900\",\"900\",\"900\"\n")
	writeCSV(t, dir, "X引导配置表_Guide.csv",
		"\"#name Guide\",\"#unique id\"\n"+
			"\"id\",\"group\",\"subId\",\"type\",\"beizhu\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"string\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"引导组ID\",\"步骤\",\"引导类型\",\"备注\"\n"+
			"\"1\",\"1\",\"1\",\"4\",\"进入游戏\"\n"+
			"\"2\",\"1\",\"2\",\"1\",\"镜头\"\n")
	writeCSV(t, dir, "Z主线场景任务表_MainlineTask.csv",
		"\"#name MainlineTask\",\"#unique id\"\n"+
			"\"id\",\"mainlineId\",\"preTask\",\"desc\",\"parallel\",\"taskType\",\"taskParams\",\"taskTargetNum\",\"rewards\"\n"+
			"\"int\",\"int\",\"int\",\"lang\",\"int\",\"string\",\"int[]\",\"long\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"S\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"任务ID\",\"主线ID\",\"前置任务\",\"任务描述\",\"是否为并行任务\",\"任务类型\",\"任务参数\",\"任务完成目标数量\",\"任务奖励\"\n"+
			"\"10001\",\"1000\",\"0\",\"消灭3只人参果\",\"0\",\"KILL_MONSTER\",\"7000001\",\"3\",\"1#10\"\n"+
			"\"10002\",\"1000\",\"10001\",\"帮助明月新\",\"1\",\"NPC_INTERACTION\",\"1\",\"1\",\"4#5|5#1\"\n")
	writeCSV(t, dir, "Z主线场景表_MainlineScene.csv",
		"\"#name MainlineScene\",\"#unique id\"\n"+
			"\"id\",\"name\",\"reviveZone\",\"sceneId\",\"bossId\",\"nextScene\"\n"+
			"\"int\",\"lang\",\"int\",\"int\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"主线ID\",\"场景名称\",\"复活安全区ID\",\"关联场景\",\"最后BOSS怪物ID\",\"下一主线场景ID\"\n"+
			"\"1000\",\"浮空岛\",\"0\",\"1000\",\"7000003\",\"1001\"\n"+
			"\"1001\",\"洛水平原\",\"2\",\"1001\",\"7000912\",\"1002\"\n")
	writeCSV(t, dir, "Y英雄类型表_HeroType.csv",
		"\"#name HeroType\",\"#unique id\"\n"+
			"\"id\",\"name\",\"element\",\"career\",\"quality\",\"head\",\"inset\",\"portrait\",\"modelId\",\"scale\"\n"+
			"\"int\",\"lang\",\"int\",\"int[]\",\"int\",\"string\",\"int\",\"string\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"标识\",\"名称\",\"种族类型\",\"职业类型\",\"品质\",\"英雄头像\",\"立绘资源\",\"头像资源\",\"模型资源id\",\"放大系数\"\n"+
			"\"1040001\",\"昊天\",\"3\",\"3#6\",\"5\",\"1040001\",\"40001\",\"40001_hbtx\",\"40001\",\"100\"\n"+
			"\"1020001\",\"李大侠\",\"1\",\"3#1\",\"3\",\"1020001\",\"40002\",\"40002_hbtx\",\"40002\",\"100\"\n")
	writeCSV(t, dir, "1道具表_Item.csv",
		"\"#name Item\",\"#unique id\"\n"+
			"\"id\",\"name\",\"kind\",\"subType\",\"kindParam\",\"quality\",\"useType\",\"useData\"\n"+
			"\"int\",\"lang\",\"int\",\"int\",\"int\",\"int\",\"int\",\"string\"\n"+
			"\"*\",\"S\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"道具ID\",\"道具名称\",\"道具逻辑类型\",\"道具类型子类\",\"逻辑类型参数\",\"品质\",\"使用类型\",\"使用数据\"\n"+
			"\"1\",\"金币\",\"1\",\"0\",\"0\",\"4\",\"0\",\"\"\n"+
			"\"1020001\",\"李大侠\",\"100\",\"0\",\"0\",\"2\",\"0\",\"\"\n"+
			"\"2000010\",\"改名卡\",\"200\",\"0\",\"0\",\"2\",\"3\",\"0\"\n")
	writeCSV(t, dir, "Y英雄等级表_HeroLevel.csv",
		"\"#name HeroLevel\",\"#unique id\"\n"+
			"\"id\",\"heroIdentity\",\"level\",\"nextId\",\"costBody\",\"costMaterial\",\"breakLevel\",\"skills\",\"globalAttribute\",\"levelAttribute\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\",\"cost[]\",\"int\",\"keyv[]\",\"attr[]\",\"attr[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"英雄标识\",\"等级\",\"下一级序号\",\"消耗本体数量\",\"除本体外的消耗\",\"是不是突破升级类型\",\"技能\",\"全局属性\",\"升级属性\"\n"+
			"\"201001\",\"1020001\",\"1\",\"201002\",\"1\",\"\",\"0\",\"4201101#1|4201301#0\",\"\",\"203#35|202#400\"\n"+
			"\"201002\",\"1020001\",\"2\",\"201003\",\"5\",\"5#5\",\"0\",\"4201101#1\",\"203#1\",\"203#38|202#435\"\n")
	writeCSV(t, dir, "2技能表_SkillLevel.csv",
		"\"#name SkillLevel\",\"#unique id\"\n"+
			"\"id\",\"skillId\",\"level\",\"nailAttr\",\"passiveAttr\",\"fighting\"\n"+
			"\"int\",\"int\",\"int\",\"attr[]\",\"attr[]\",\"long\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"技能ID\",\"技能组ID\",\"技能等级\",\"钉死属性\",\"被动属性\",\"战力\"\n"+
			"\"4201101\",\"4201101\",\"1\",\"\",\"\",\"0\"\n"+
			"\"4201101\",\"4201101\",\"2\",\"203#5\",\"\",\"12\"\n")
	writeCSV(t, dir, "Y英雄觉醒表_HeroAwaken.csv",
		"\"#name HeroAwaken\",\"#unique id\"\n"+
			"\"id\",\"quality\",\"level\",\"cost\",\"needBody\",\"otherQuality\",\"otherBody\",\"attr\"\n"+
			"\"int\",\"int\",\"int\",\"cost[]\",\"int\",\"int\",\"int\",\"attr[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"英雄品质\",\"觉醒等级\",\"消耗材料\",\"消耗本体数量\",\"指定英雄碎片品质\",\"数量\",\"属性加成\"\n"+
			"\"1\",\"3\",\"1\",\"2000009#25\",\"100\",\"4\",\"200\",\"205#500|206#500\"\n")
	writeCSV(t, dir, "J建筑物表_NpcBuilding.csv",
		"\"#name NpcBuilding\",\"#unique id\"\n"+
			"\"id\",\"type\",\"preBuildingId\",\"functionId\",\"openCondition\",\"costThing\",\"level\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\",\"cost[]\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"建筑物ID\",\"建筑类型\",\"前置建筑ID\",\"功能表id\",\"开启条件\",\"解锁消耗道具\",\"建筑等级\"\n"+
			"\"200\",\"2\",\"0\",\"10021\",\"0\",\"4#10\",\"0\"\n"+
			"\"301\",\"3\",\"0\",\"10068\",\"0\",\"4#300\",\"1\"\n")
	writeCSV(t, dir, "Z主线野外迷雾表_SceneFog.csv",
		"\"#name SceneFog\",\"#unique id\"\n"+
			"\"id\",\"mainlineId\",\"fogId\",\"openCosts\",\"openRewards\",\"belongZoneId\",\"openLevel\"\n"+
			"\"int\",\"int\",\"int\",\"cost[]\",\"reward\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"S\",\"*\"\n"+
			"\"序号\",\"场景ID\",\"迷雾点ID\",\"开启消耗\",\"开启奖励\",\"所属区域ID\",\"开启等级\"\n"+
			"\"1\",\"1000\",\"1\",\"4#5\",\"1#10\",\"1\",\"1\"\n")
	writeCSV(t, dir, "Z主线野外传送点表_SceneTeleport.csv",
		"\"#name SceneTeleport\",\"#unique id\"\n"+
			"\"id\",\"mainlineId\",\"teleportId\",\"openCosts\"\n"+
			"\"int\",\"int\",\"int\",\"cost[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"主线场景ID\",\"传送点ID\",\"开启消耗\"\n"+
			"\"1\",\"1000\",\"2\",\"5#3\"\n")
	writeCSV(t, dir, "Z主线野外NPC表_SceneNpc.csv",
		"\"#name SceneNpc\",\"#unique id\"\n"+
			"\"id\",\"sceneId\",\"npcId\",\"questCosts\",\"finishRewards\",\"belongZoneId\"\n"+
			"\"int\",\"int\",\"int\",\"cost[]\",\"reward[]\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"S\"\n"+
			"\"序号\",\"场景ID\",\"npcId\",\"完成消耗\",\"完成奖励\",\"所属区域ID\"\n"+
			"\"1\",\"1000\",\"1\",\"5#3\",\"1010005#1\",\"1\"\n")
	writeCSV(t, dir, "S收割资源类型表_Harvest.csv",
		"\"#name Harvest\",\"#unique id\"\n"+
			"\"id\",\"name\",\"refreshTime\",\"needNum\",\"produce\"\n"+
			"\"int\",\"lang\",\"int\",\"int\",\"reward\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"收割资源ID\",\"资源名称\",\"刷新时间秒\",\"需收割次数\",\"收割产出\"\n"+
			"\"4000001\",\"草堆\",\"300\",\"1\",\"4#1\"\n")
	writeCSV(t, dir, "C场景宝箱配置表_MainlineTreasureBox.csv",
		"\"#name MainlineTreasureBox\",\"#unique idx\"\n"+
			"\"idx\",\"type\",\"typeArg\",\"reward\"\n"+
			"\"int\",\"int\",\"int\",\"int[]\"\n"+
			"\"*\",\"*\",\"*\",\"S\"\n"+
			"\"序号\",\"宝箱类型\",\"类型参数\",\"宝箱奖励\"\n"+
			"\"3\",\"2\",\"4\",\"501501#501502\"\n"+
			"\"4\",\"1\",\"7000003\",\"501503\"\n")
	writeCSV(t, dir, "D掉落表_ItemRandomPack.csv",
		"\"#name ItemRandomPack\",\"#unique id\"\n"+
			"\"id\",\"group\",\"weight\",\"reward\"\n"+
			"\"int\",\"int\",\"int\",\"randItem[]\"\n"+
			"\"*\",\"*\",\"S\",\"*\"\n"+
			"\"序号\",\"掉落组ID\",\"权重\",\"掉落奖励(概率#道具id#数量|)\"\n"+
			"\"1\",\"3\",\"1\",\"2500#1#6|7500#4#60\"\n"+
			"\"2\",\"501501\",\"1\",\"10000#1#10\"\n")
	writeCSV(t, dir, "G怪物表_Monster.csv",
		"\"#name Monster\",\"#unique id\"\n"+
			"\"id\",\"name\",\"identity\",\"scale\",\"level\",\"type\",\"attribute\",\"maxHurt\",\"refreshTime\",\"huntingRange\",\"chaseRange\",\"outOfRange\",\"revitalize\",\"produce\",\"randomProduce\",\"skills\",\"superArmor\",\"fighting\"\n"+
			"\"int\",\"lang\",\"int\",\"int\",\"int\",\"int\",\"attr[]\",\"int\",\"int\",\"int\",\"int\",\"int\",\"string\",\"reward\",\"int[]\",\"keyv[]\",\"string\",\"long\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"S\",\"*\",\"*\",\"*\"\n"+
			"\"怪物ID\",\"怪物名称\",\"怪物模型\",\"放大系数\",\"等级\",\"类型\",\"怪物属性\",\"最高扣血\",\"刷新时间秒\",\"寻敌范围\",\"追击范围\",\"脱战范围\",\"脱战回血效率\",\"击杀固定产出\",\"随机掉落组\",\"怪物技能\",\"霸体状态\",\"怪物战力\"\n"+
			"\"7000001\",\"人参果\",\"7000005\",\"85\",\"1\",\"1\",\"202#26|203#1|217#250\",\"0\",\"60\",\"50\",\"1200\",\"1200\",\"\",\"3#8\",\"3\",\"\",\"\",\"120\"\n"+
			"\"7000003\",\"BOSS\",\"7000007\",\"100\",\"5\",\"3\",\"202#500|203#30\",\"0\",\"-1\",\"50\",\"1200\",\"1200\",\"\",\"3#50\",\"\",\"\",\"\",\"500\"\n")
	writeCSV(t, dir, "L离线收益表_OfflineBenefits.csv",
		"\"#name OfflineBenefits\",\"#unique id\"\n"+
			"\"id\",\"monster\",\"item\",\"min\",\"max\",\"time\"\n"+
			"\"int\",\"int\",\"int\",\"float\",\"float\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"怪物id\",\"道具id\",\"最小数量\",\"最大数量\",\"基础时间\"\n"+
			"\"1\",\"7000003\",\"3\",\"10\",\"20\",\"5\"\n"+
			"\"2\",\"7000003\",\"4\",\"5\",\"10\",\"5\"\n")
	writeCSV(t, dir, "J角色经验获取限制_ExpLimit.csv",
		"\"#name ExpLimit\",\"#unique id\"\n"+
			"\"id\",\"limitMin\",\"limitMax\",\"expAdd\"\n"+
			"\"int\",\"int\",\"int\",\"float\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"最小限制\",\"最大限制\",\"经验加成\"\n"+
			"\"1\",\"0\",\"100\",\"1\"\n"+
			"\"2\",\"101\",\"0\",\"0.5\"\n")
	writeCSV(t, dir, "C场景区域表_SceneZone.csv",
		"\"#name SceneZone\",\"#unique id\"\n"+
			"\"id\",\"sceneId\",\"sceneType\",\"zoneId\",\"comment\",\"mapData\",\"safeZone\",\"bgMusic\",\"mapResource\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"string\",\"string\",\"int\",\"string\",\"string\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"S\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"场景ID\",\"场景类型\",\"区域ID\",\"备注\",\"地区刷怪数据文件\",\"是否安全区\",\"背景音效\",\"地图资源\"\n"+
			"\"1\",\"1000\",\"1\",\"1\",\"新手村\",\"2000010.json\",\"1\",\"bgmusic\",\"tmx_2000010#img_2000010\"\n"+
			"\"2\",\"1000\",\"1\",\"2\",\"野外\",\"\",\"0\",\"bgmusic\",\"\"\n")
	writeCSV(t, dir, "J角色等级表_PlayerLevel.csv",
		"\"#name PlayerLevel\",\"#unique id\"\n"+
			"\"id\",\"exp\"\n"+
			"\"int\",\"int\"\n"+
			"\"*\",\"*\"\n"+
			"\"等级\",\"升到下一级需要的经验\"\n"+
			"\"1\",\"80\"\n"+
			"\"2\",\"225\"\n")
	writeCSV(t, dir, "Z装备表_Equip.csv",
		"\"#name Equip\",\"#unique equipId\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"equipId\",\"bigType\",\"type\",\"name\",\"quality\",\"level\",\"attrs\",\"attrRep\",\"appraise\",\"score\",\"smeltReward\",\"suitId\"\n"+
			"\"int\",\"int\",\"int\",\"lang\",\"int\",\"int\",\"attr[]\",\"int\",\"int\",\"int\",\"reward[]\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"S\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"装备ID\",\"装备大类\",\"装备小类\",\"装备名称\",\"装备品质\",\"等级限制\",\"装备基础属性\",\"附加属性库\",\"是否需要鉴定\",\"基础评分\",\"分解获得\",\"套装ID\"\n"+
			"\"3001011\",\"1\",\"1\",\"玄铁短剑\",\"1\",\"10\",\"202#0|203#9\",\"0\",\"0\",\"1200\",\"1#1\",\"0\"\n"+
			"\"3001041\",\"1\",\"1\",\"玄铁短剑\",\"4\",\"10\",\"202#0|203#18\",\"101001\",\"1\",\"3000\",\"1#1\",\"0\"\n")
	writeCSV(t, dir, "Z装备品质概率表_EquipRate.csv",
		"\"#name EquipRate\",\"#unique id\",\"\",\"\"\n"+
			"\"id\",\"weight\",\"attrDown\",\"attrUp\"\n"+
			"\"int\",\"int\",\"int\",\"int\"\n"+
			"\"*\",\"S\",\"*\",\"*\"\n"+
			"\"序号\",\"随机权重\",\"属性下限\",\"属性上限\"\n"+
			"\"1\",\"2500\",\"2000\",\"3500\"\n"+
			"\"2\",\"3000\",\"3500\",\"5500\"\n")
	writeCSV(t, dir, "Z装备套装属性表_EquipSuitAttr.csv",
		"\"#name EquipSuitAttr\",\"#unique id\",\"#collector suitId\",\"\"\n"+
			"\"id\",\"suitId\",\"num\",\"attrs\"\n"+
			"\"int\",\"int\",\"int\",\"attr\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"套装ID\",\"套装数量\",\"装备套装属性\"\n"+
			"\"1\",\"1001\",\"2\",\"203#1775\"\n"+
			"\"2\",\"1001\",\"4\",\"222#1400\"\n")
	writeCSV(t, dir, "Z装备附加属性库_EquipattrStash.csv",
		"\"#name EquipattrStash\",\"#unique id\",\"#collector stashId\",\"\",\"\",\"\"\n"+
			"\"id\",\"stashId\",\"type\",\"max\",\"weight\",\"score\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"库id\",\"属性类型\",\"Max属性值\",\"随机权重\",\"评分\"\n"+
			"\"1\",\"101001\",\"202\",\"79\",\"500\",\"100\"\n"+
			"\"2\",\"101001\",\"203\",\"10\",\"500\",\"100\"\n")
	writeCSV(t, dir, "K快捷购买表_QuickBuying.csv",
		"\"#name QuickBuying\",\"#unique id\",\"\"\n"+
			"\"id\",\"num\",\"cost\"\n"+
			"\"int\",\"int\",\"cost\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"道具ID\",\"每份数量\",\"购买消耗\"\n"+
			"\"1\",\"2\",\"2#1\"\n")
	writeCSV(t, dir, "X训练营普通属性加成表_TrainingGeneralCamp.csv",
		"\"#name TrainingGeneralCamp\",\"#unique id\",\"\",\"\"\n"+
			"\"id\",\"level\",\"attr\",\"costThing\"\n"+
			"\"int\",\"int\",\"attr\",\"cost\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"训练等级\",\"角色等级\",\"属性字段名\",\"消耗道具\"\n"+
			"\"1\",\"1\",\"202#20\",\"6#1\"\n"+
			"\"2\",\"1\",\"203#3\",\"6#1\"\n"+
			"\"3\",\"1\",\"202#20\",\"6#2\"\n")
	writeCSV(t, dir, "X训练营高级属性加成表_TrainingExpertCamp.csv",
		"\"#name TrainingExpertCamp\",\"#unique id\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"level\",\"type\",\"num\",\"buff\",\"costThing\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\",\"cost\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"高级训练营等级\",\"需要角色等级\",\"加成类型\",\"加成增量\",\"加成详情\",\"消耗道具\"\n"+
			"\"1\",\"1\",\"3\",\"1\",\"0\",\"2000001#1\"\n"+
			"\"2\",\"13\",\"1\",\"500\",\"206\",\"2000001#2\"\n"+
			"\"3\",\"16\",\"1\",\"500\",\"205\",\"2000001#2\"\n"+
			"\"4\",\"20\",\"3\",\"1\",\"0\",\"2000001#5\"\n")
	writeCSV(t, dir, "T图鉴层级表_HandbookCatalog.csv",
		"\"#name HandbookCatalog\",\"#unique id\",\"#collector type\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"type\",\"group\",\"groupName\",\"subtype\",\"quality\"\n"+
			"\"int\",\"int\",\"int\",\"lang\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"S\",\"*\",\"*\"\n"+
			"\"序号\",\"图鉴类型\",\"分组\",\"组名\",\"子类\",\"品质\"\n"+
			"\"0\",\"0\",\"0\",\"总览，不要删了\",\"0\",\"0\"\n"+
			"\"111\",\"1\",\"1\",\"人族\",\"1\",\"5\"\n"+
			"\"211\",\"2\",\"1\",\"人界\",\"1\",\"1\"\n")
	writeCSV(t, dir, "T图鉴列表配置表_HandbookIdentity.csv",
		"\"#name HandbookIdentity\",\"#unique id\",\"#collector catalog\",\"#collector suit\",\"\",\"\"\n"+
			"\"id\",\"quality\",\"upType\",\"catalog\",\"suit\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"图鉴ID\",\"图鉴品质\",\"升级方式\",\"归属层级\",\"套装ID\"\n"+
			"\"1040001\",\"5\",\"1\",\"111\",\"111\"\n"+
			"\"1040004\",\"5\",\"1\",\"111\",\"111\"\n"+
			"\"2005001\",\"1\",\"2\",\"211\",\"211\"\n")
	writeCSV(t, dir, "T图鉴等级表_HandbookLevel.csv",
		"\"#name HandbookLevel\",\"#unique id\",\"#index quality upType level\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"quality\",\"upType\",\"level\",\"needLevel\",\"needCost\",\"point\",\"attrs\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"attr[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"图鉴品质\",\"提升方式\",\"图鉴等级\",\"需要等级\",\"消耗道具数量\",\"增长积分\",\"提升属性\"\n"+
			"\"1101\",\"1\",\"1\",\"1\",\"1\",\"0\",\"1\",\"202#25|203#4\"\n"+
			"\"2101\",\"1\",\"2\",\"1\",\"0\",\"1\",\"1\",\"202#13|203#2\"\n"+
			"\"1501\",\"5\",\"1\",\"1\",\"1\",\"0\",\"5\",\"202#76|203#12\"\n")
	writeCSV(t, dir, "T图鉴套装属性表_HandbookSuit.csv",
		"\"#name HandbookSuit\",\"#unique id\",\"\"\n"+
			"\"id\",\"attrs\",\"describe\"\n"+
			"\"int\",\"attr[]\",\"string\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"加成属性\",\"备注\"\n"+
			"\"111\",\"211#1000\",\"暴击+10%\"\n"+
			"\"114\",\"209#300\",\"命中+3%\"\n")
	writeCSV(t, dir, "T图鉴收集进度奖励表_HandbookProcessor.csv",
		"\"#name HandbookProcessor\",\"#unique level\",\"\"\n"+
			"\"level\",\"needPoint\",\"rewards\"\n"+
			"\"int\",\"int\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"等级\",\"所需积分\",\"奖励\"\n"+
			"\"1\",\"20\",\"2#25\"\n"+
			"\"2\",\"50\",\"2#25\"\n")
	writeCSV(t, dir, "Y妖录_EvilCatalog.csv",
		"\"#name EvilCatalog\",\"#unique id\",\"#collector identity\",\"#index identity level\",\"\"\n"+
			"\"id\",\"identity\",\"level\",\"costBody\",\"attr\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"attr[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"标识\",\"阶级\",\"消耗本体数量\",\"属性加成\"\n"+
			"\"1001\",\"2041101\",\"1\",\"1\",\"224#6|223#72\"\n"+
			"\"1002\",\"2041101\",\"2\",\"2\",\"224#8|223#96\"\n"+
			"\"1005\",\"2041101\",\"5\",\"0\",\"224#20|223#240\"\n")
	writeCSV(t, dir, "Y妖傀类型_EvilType.csv",
		"\"#name EvilType\",\"#unique identity\",\"#collector series\",\"\"\n"+
			"\"identity\",\"name\",\"quality\",\"series\"\n"+
			"\"int\",\"lang\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"标识\",\"名称\",\"品质\",\"系列\"\n"+
			"\"2041101\",\"四时好\",\"1\",\"1\"\n"+
			"\"2041201\",\"河狸\",\"2\",\"1\"\n"+
			"\"2042101\",\"红月\",\"1\",\"2\"\n")
	writeCSV(t, dir, "Y妖傀套装_EvilSuit.csv",
		"\"#name EvilSuit\",\"#unique id\",\"#collector suitId\",\"\"\n"+
			"\"id\",\"suitId\",\"suitNum\",\"attrs\"\n"+
			"\"int\",\"int\",\"int\",\"attr[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"套装Id\",\"套装数量\",\"装备套装属性\"\n"+
			"\"1\",\"1\",\"6\",\"224#240\"\n"+
			"\"2\",\"1\",\"12\",\"223#2880\"\n"+
			"\"3\",\"2\",\"6\",\"226#240\"\n")
	writeCSV(t, dir, "Y妖魂_EvilSoul.csv",
		"\"#name EvilSoul\",\"#unique id\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"name\",\"quality\",\"refineTime\",\"reward\",\"wightReward\",\"randomReward\"\n"+
			"\"int\",\"string\",\"int\",\"int\",\"reward[]\",\"randItem[]\",\"randItem[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"妖魂ID\",\"名称\",\"品质\",\"炼化时长/时\",\"固定奖励\",\"权重奖励\",\"随机奖励\"\n"+
			"\"2001101\",\"绿色妖魂\",\"1\",\"2\",\"1#100\",\"10000#2002001#1\",\"2000#1#1\"\n"+
			"\"2001103\",\"紫色妖魂\",\"3\",\"10\",\"1#500\",\"5000#2002002#1|5000#2002003#1\",\"7500#1#1\"\n")
	writeCSV(t, dir, "L礼品组_GiftGroup.csv",
		"\"#name GiftGroup\",\"#unique id\",\"#collector type groupId\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"type\",\"groupId\",\"level\",\"fixationReward\",\"randomReward\",\"optionReward\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"reward[]\",\"randItem[]\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"id\",\"类型\",\"礼品组\",\"等级\",\"固定奖励\",\"随机奖励\",\"自选奖励\"\n"+
			"\"1\",\"1\",\"10001\",\"1\",\"1#100\",\"\",\"\"\n"+
			"\"2\",\"1\",\"10001\",\"10\",\"1#200\",\"1000#2#50\",\"\"\n"+
			"\"3\",\"2\",\"10002\",\"1\",\"\",\"\",\"1#400|2#120\"\n")
	writeCSV(t, dir, "P1005限时礼包_XianShiLiBao.csv",
		"\"#name XianShiLiBao\",\"#unique id\",\"#collector type\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"type\",\"chargeProductId\",\"vipLevel\",\"condition\",\"diffReward\",\"countdown\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int[]\",\"reward[]\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"礼包ID\",\"礼包类型\",\"充值表ID\",\"Vip等级\",\"触发条件\",\"个性化奖励\",\"有效期/分钟\"\n"+
			"\"10000\",\"1\",\"8100\",\"0\",\"10\",\"\",\"240\"\n"+
			"\"20001\",\"2\",\"8211\",\"3\",\"1040001#1\",\"1040001#60\",\"60\"\n"+
			"\"30001\",\"3\",\"8001\",\"0\",\"1001#10027\",\"\",\"240\"\n"+
			"\"80001\",\"8\",\"8601\",\"0\",\"100\",\"\",\"240\"\n"+
			"\"90001\",\"9\",\"8701\",\"0\",\"\",\"\",\"240\"\n")
	writeCSV(t, dir, "D兑换码礼包表_GiftCode.csv",
		"\"#name GiftCode\",\"#unique id\",\"\",\"\",\"\"\n"+
			"\"id\",\"name\",\"startTime\",\"endTime\",\"rewards\"\n"+
			"\"int\",\"string\",\"string\",\"string\",\"reward[]\"\n"+
			"\"*\",\"S\",\"S\",\"S\",\"S\"\n"+
			"\"兑换码礼包ID\",\"名字\",\"礼包可用开始时间\",\"礼包可用结束时间\",\"奖励\"\n"+
			"\"10001\",\"SVIP666\",\"2024-1-1\",\"2029-1-1\",\"2#10|6#5\"\n"+
			"\"10002\",\"SVIP777\",\"2024-1-1\",\"2029-1-1\",\"2#10|5#10\"\n")
	writeCSV(t, dir, "YLanguageTips_LanguageTips.csv",
		"\"#name LanguageTips\",\"#unique id\",\"#index langId\"\n"+
			"\"id\",\"langId\",\"cn\",\"en\"\n"+
			"\"int\",\"string\",\"string\",\"string\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"语言ID\",\"简体中文\",\"英文\"\n"+
			"\"1\",\"10001\",\"配置未找到\",\"\"\n"+
			"\"22\",\"210001\",\"兑换码服务暂时无法使用，请稍后再尝试\",\"\"\n"+
			"\"23\",\"210002\",\"兑换码无效\",\"Gift code invalid\"\n")
	writeCSV(t, dir, "D登录豪礼表_LoginGift.csv",
		"\"#name LoginGift\",\"#unique id\",\"\"\n"+
			"\"id\",\"reward\",\"bigGift\"\n"+
			"\"int\",\"reward\",\"int\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"天数\",\"奖励\",\"是否大奖\"\n"+
			"\"1\",\"1#300\",\"0\"\n"+
			"\"2\",\"2#100\",\"1\"\n")
	writeCSV(t, dir, "Q签到表_SignGift.csv",
		"\"#name SignGift\",\"#unique id\"\n"+
			"\"id\",\"reward\"\n"+
			"\"int\",\"reward\"\n"+
			"\"*\",\"*\"\n"+
			"\"天数\",\"奖励\"\n"+
			"\"1\",\"2#20\"\n"+
			"\"2\",\"7#60\"\n")
	writeCSV(t, dir, "VIP配置表_Vip.csv",
		"\"#name Vip\",\"#unique level\",\"\",\"\",\"\",\"\"\n"+
			"\"level\",\"needExp\",\"privilege\",\"rewards\",\"currentPrice\"\n"+
			"\"int\",\"long\",\"keyv[]\",\"reward[]\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"vip等级\",\"贵族经验奖励\",\"vip特权\",\"vip奖励\",\"现价\"\n"+
			"\"0\",\"60\",\"0\",\"\",\"0\"\n"+
			"\"1\",\"300\",\"101#500\",\"6#300|1#1000\",\"188\"\n")
	writeCSV(t, dir, "VIP特权表_PrivilegeBoost.csv",
		"\"#name PrivilegeBoost\",\"#unique type\",\"\"\n"+
			"\"type\",\"name\",\"privilege\"\n"+
			"\"int\",\"string\",\"keyv[]\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"特权id\",\"名称\",\"特权类型\"\n"+
			"\"10001\",\"秘境特权\",\"108#0\"\n"+
			"\"10002\",\"秘境特权\",\"103#0\"\n")
	writeCSV(t, dir, "VIP特权加成类型表_PrivilegeBoostType.csv",
		"\"#name PrivilegeBoostType\",\"#unique type\",\"\",\"\"\n"+
			"\"type\",\"path\"\n"+
			"\"int\",\"int[]\"\n"+
			"\"*\",\"*\"\n"+
			"\"特权类型\",\"加成途径\"\n"+
			"\"101\",\"1400001#400005#400007\"\n"+
			"\"102\",\"400006\"\n"+
			"\"103\",\"\"\n")
	writeCSV(t, dir, "Y邮件表_Mail.csv",
		"\"#name Mail\",\"#unique id\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"comment\",\"ExpirDay\",\"serverTitleFormat\",\"serverContentFormat\",\"title\",\"content\"\n"+
			"\"int\",\"string\",\"int\",\"string[]\",\"string[]\",\"lang\",\"lang\"\n"+
			"\"*\",\"S\",\"*\",\"S\",\"S\",\"S\",\"S\"\n"+
			"\"邮件模板ID\",\"邮件应用场景\",\"邮件过期天数\",\"标题后端参数格式\",\"内容后端参数格式\",\"标题\",\"内容\"\n"+
			"\"1\",\"系统邮件\",\"1\",\"SHOW\",\"SHOW\",\"{0}\",\"{0}\"\n"+
			"\"999\",\"测试邮件\",\"10\",\"PLAYER\",\"PLAYER#SHOW\",\"玩家{0}的测试邮件\",\"尊敬的{0}，{1}\"\n"+
			"\"1200001\",\"装备背包超限\",\"2\",\"\",\"\",\"装备背包容量超限\",\"以下是无法添加到背包的装备\"\n")
	writeCSV(t, dir, "R日常周常任务表_DailyWeeklyTask.csv",
		"\"#name DailyWeeklyTask\",\"#unique id\",\"#collector type\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"type\",\"taskType\",\"taskParams\",\"taskTargetNum\",\"rewardPoints\"\n"+
			"\"int\",\"int\",\"string\",\"int[]\",\"long\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"任务ID\",\"日常周常\",\"任务类型\",\"任务参数\",\"任务完成目标数量\",\"奖励\"\n"+
			"\"10001\",\"1\",\"LOGIN\",\"\",\"1\",\"101#10|1#50\"\n"+
			"\"10006\",\"1\",\"KILL_TYPE_MONSTER\",\"1\",\"200\",\"101#10|5#20\"\n"+
			"\"20001\",\"2\",\"LOGIN_FIRST_EVERYDAY\",\"\",\"5\",\"102#200|1#200\"\n")
	writeCSV(t, dir, "R日常周常活跃宝箱_DailyWeeklyGiftBox.csv",
		"\"#name DailyWeeklyGiftBox\",\"#unique id\",\"#index type rewardNum\",\"#collector type\",\"\"\n"+
			"\"id\",\"type\",\"rewardNum\",\"points\",\"rewards\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"编号\",\"任务类型\",\"奖励序号\",\"活跃度\",\"任务奖励\"\n"+
			"\"1\",\"1\",\"1\",\"20\",\"1#50|2001003#3\"\n"+
			"\"2\",\"1\",\"2\",\"40\",\"2#10|5#50\"\n"+
			"\"6\",\"2\",\"1\",\"200\",\"1#100|5#200\"\n")
	writeCSV(t, dir, "C成就任务表_AchievementTask.csv",
		"\"#name AchievementTask\",\"#unique id\",\"#index preTask\",\"#collector taskType\",\"\",\"\"\n"+
			"\"id\",\"preTask\",\"taskType\",\"taskParams\",\"taskTargetNum\",\"rewards\"\n"+
			"\"int\",\"int\",\"string\",\"int[]\",\"long\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"任务ID\",\"前置任务\",\"任务类型\",\"任务参数\",\"任务完成目标数量\",\"奖励\"\n"+
			"\"1001\",\"0\",\"LOGIN\",\"\",\"2\",\"101#10|1#50\"\n"+
			"\"1002\",\"1001\",\"LOGIN\",\"\",\"4\",\"101#10|1#50\"\n"+
			"\"1101\",\"0\",\"ROLE_LEVEL\",\"\",\"10\",\"101#10|7#30\"\n"+
			"\"1201\",\"0\",\"KILL_TYPE_MONSTER\",\"1\",\"5\",\"103#20\"\n")
	writeCSV(t, dir, "C成就点数奖励表_AchievementPoints.csv",
		"\"#name AchievementPoints\",\"#unique id\",\"\"\n"+
			"\"id\",\"needPoint\",\"rewards\"\n"+
			"\"int\",\"int\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"奖励ID\",\"需要点数\",\"奖励\"\n"+
			"\"1\",\"100\",\"2#250\"\n"+
			"\"2\",\"150\",\"2#250\"\n")
	writeCSV(t, dir, "S商店类型_ShopType.csv",
		"\"#name ShopType\",\"#unique shopId\",\"#collector shopType\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"shopId\",\"shopName\",\"resetType\",\"shopType\"\n"+
			"\"int\",\"lang\",\"int\",\"int\"\n"+
			"\"*\",\"S\",\"*\",\"*\"\n"+
			"\"商店ID\",\"商店名称\",\"重置类型\",\"商店类型\"\n"+
			"\"10001\",\"神像商店\",\"5\",\"1\"\n"+
			"\"10010\",\"仙玉商店\",\"1\",\"2\"\n")
	writeCSV(t, dir, "D兑换商店_ExchangeShop.csv",
		"\"#name ExchangeShop\",\"#unique id\",\"#index shopId round productId \",\"#collector shopId round\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"shopId\",\"round\",\"productId\",\"product\",\"condition\",\"limitType\",\"limit\",\"cost\",\"freeTimes\",\"advertising\",\"closeDay\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"reward\",\"keyv\",\"int\",\"int\",\"cost\",\"int\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"商店ID\",\"期数\",\"商品ID\",\"商品内容\",\"开启条件\",\"限购类型\",\"最大兑换次数\",\"兑换消耗\",\"免费次数\",\"广告次数\",\"开服x天消失\"\n"+
			"\"1\",\"10001\",\"1\",\"1\",\"1040001#20\",\"0#0\",\"0\",\"1\",\"8#3000\",\"0\",\"0\",\"0\"\n"+
			"\"2\",\"10001\",\"2\",\"1\",\"1#100\",\"5#10\",\"0\",\"0\",\"10#50\",\"1\",\"1\",\"7\"\n"+
			"\"3\",\"10010\",\"1\",\"1\",\"2#10\",\"\",\"0\",\"2\",\"1#0\",\"1\",\"0\",\"0\"\n"+
			"\"4\",\"10010\",\"1\",\"2\",\"5#50\",\"2#20\",\"0\",\"2\",\"1#100\",\"0\",\"0\",\"0\"\n")

	writeCSV(t, dir, "P普通特权表_PrivilegeNormal.csv",
		"\"#name PrivilegeNormal\",\"#unique id\",\"#index rechargeId\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"rechargeId\",\"days\",\"active\",\"rechargeRewards\",\"dailyRewards\",\"chooseRewards\",\"itemBg\",\"itemlistBg\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"reward[]\",\"reward[]\",\"reward[]\",\"string\",\"string\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"特权ID\",\"充值商品表ID\",\"持续天数\",\"是否开启\",\"充值奖励\",\"每日奖励\",\"充值自选奖励[废弃]\",\"框的背景\",\"奖励框的背景\"\n"+
			"\"1\",\"11001\",\"7\",\"1\",\"2001025#50|2#60|2001003#15|1#300\",\"2#50|1#200|2001003#5|2000008#10\",\"\",\"ui_main_zhouka\",\"bg_goumaijide_3\"\n"+
			"\"3\",\"11003\",\"0\",\"1\",\"2001026#50|2#1980\",\"2#150|2000008#20\",\"\",\"ui_main_zhongshengka\",\"bg_goumaijide_1\"\n"+
			"\"4\",\"11004\",\"0\",\"1\",\"2#300\",\"1#200|2#10|1#100\",\"\",\"ui_main_mianguanggaoka\",\"bg_goumaijide_4\"\n")

	writeCSV(t, dir, "Z战斗类型表_BattleType.csv",
		"\"#name BattleType\",\"#unique id\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"name\",\"mapData\",\"battleTime\",\"sumKill\",\"canAuto\",\"freeTicket\",\"defaultScene\"\n"+
			"\"int\",\"string\",\"string\",\"int\",\"int\",\"int\",\"reward\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"ID\",\"名字\",\"默认的地图文件\",\"战斗时长毫秒\",\"是否统计连杀数\",\"是否可以自动战斗\",\"每天获得免费门票\",\"默认场景ID\"\n"+
			"\"1\",\"主线场景战斗\",\"洛水镇.json\",\"0\",\"0\",\"0\",\"\",\"0\"\n"+
			"\"6\",\"黄金洞窟\",\"洛水镇.json\",\"60000\",\"0\",\"0\",\"2001001#1\",\"6001\"\n")

	writeCSV(t, dir, "H黄金猪挑战难度表_GoldenPigStage.csv",
		"\"#name GoldenPigStage\",\"#unique id\",\"\",\"\",\"\"\n"+
			"\"id\",\"reward\",\"monsters\",\"refreshType\",\"sceneId\"\n"+
			"\"int\",\"reward\",\"monster\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"难度\",\"通关奖励\",\"怪物\",\"刷怪点类型（0固定 1随机）\",\"关联场景ID\"\n"+
			"\"1\",\"1#200\",\"1#7000991#1\",\"0\",\"6001\"\n"+
			"\"2\",\"1#300\",\"1#7000992#1\",\"0\",\"6001\"\n")

	writeCSV(t, dir, "C充值商品表_RechargeProduct.csv",
		"\"#name RechargeProduct\",\"#unique id\",\"#collector productType\",\"\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"name\",\"productType\",\"productParam\",\"money\",\"productCode\",\"rewards\",\"firstRewards\",\"noble\",\"describe\"\n"+
			"\"int\",\"lang\",\"int\",\"string\",\"long\",\"string\",\"reward[]\",\"reward[]\",\"reward\",\"string\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"S\"\n"+
			"\"充值商品ID\",\"商品名称\",\"商品逻辑类型\",\"商品充值参数\",\"金额单位分\",\"商品编码\",\"充值奖励\",\"首充额外奖励\",\"贵族经验奖励\",\"商品描述\"\n"+
			"\"1001\",\"6元充值\",\"1\",\"\",\"600\",\"AA.sss.6\",\"1#500|2#120\",\"1#100|2#200\",\"7#60\",\"A\"\n"+
			"\"11001\",\"普通月卡\",\"11\",\"\",\"600\",\"AA.sss.6\",\"\",\"\",\"\",\"M\"\n"+
			"\"8001\",\"限时礼包1\",\"8\",\"\",\"3000\",\"AA.sss.30\",\"1#10\",\"\",\"\",\"X\"\n")

	writeCSV(t, dir, "S首充奖励_firstRecharge.csv",
		"\"#name firstRecharge\",\"#unique id\",\"#index rechargeId day\",\"\",\"\"\n"+
			"\"id\",\"rechargeId\",\"day\",\"reward\"\n"+
			"\"int\",\"int\",\"int\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"充值ID\",\"奖励天数\",\"奖励\"\n"+
			"\"1\",\"10001\",\"1\",\"1040002#50|1#300\"\n"+
			"\"2\",\"10001\",\"2\",\"2#60\"\n"+
			"\"3\",\"10002\",\"1\",\"1#600\"\n")

	writeCSV(t, dir, "M每日充值_DayRecharge.csv",
		"\"#name DayRecharge\",\"#unique id\",\"#collector round\",\"#index productId\"\n"+
			"\"id\",\"round\",\"productId\"\n"+
			"\"int\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"轮数\",\"充值商品ID\"\n"+
			"\"1\",\"1\",\"4001\"\n"+
			"\"2\",\"1\",\"4002\"\n"+
			"\"3\",\"2\",\"4003\"\n")

	writeCSV(t, dir, "Y英雄抽取表_HeroPrizedraw.csv",
		"\"#name HeroPrizedraw\",\"#unique quality\",\"\",\"\",\"\",\"\"\n"+
			"\"quality\",\"weight\",\"fragment\",\"points\",\"gottaNum\",\"upStageNum\"\n"+
			"\"int\",\"int\",\"int[]\",\"long\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"品质\",\"抽取权重\",\"碎片\",\"积分\",\"抽奖多少次后必定中\",\"提升阶段变化数量\"\n"+
			"\"1\",\"320\",\"3#7\",\"5\",\"300\",\"0\"\n"+
			"\"3\",\"80\",\"26#33\",\"5\",\"100\",\"10\"\n"+
			"\"4\",\"40\",\"41#48\",\"5\",\"10\",\"15\"\n")

	writeCSV(t, dir, "C抽奖概率表_DrawRate.csv",
		"\"#name DrawRate\",\"#unique id\",\"#collector drawType\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"drawType\",\"group\",\"drawId\",\"num\",\"weight\",\"drawMayme\",\"drawMust\",\"openDay\",\"marqueeId\",\"needShow\",\"precondition\",\"drawNumMin\",\"drawNumMax\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"S\",\"S\",\"S\",\"S\",\"*\",\"*\",\"S\",\"S\",\"S\"\n"+
			"\"序号\",\"抽奖类型\",\"奖励组\",\"奖项ID\",\"数量上限\",\"抽取权重\",\"抽取下限\",\"抽取上限\",\"要求开服天数\",\"广播ID\",\"抽中是否特殊展示\",\"纳入条件\",\"每日抽取次数下限\",\"每日抽取次数上限\"\n"+
			"\"1001\",\"1\",\"1\",\"1040001\",\"0\",\"20\",\"30\",\"80\",\"0\",\"1\",\"0\",\"0\",\"0\",\"10\"\n"+
			"\"1002\",\"1\",\"2\",\"1020001\",\"0\",\"160\",\"0\",\"0\",\"0\",\"2\",\"0\",\"0\",\"0\",\"10\"\n"+
			"\"2001\",\"2\",\"1\",\"1040001\",\"0\",\"20\",\"0\",\"0\",\"0\",\"0\",\"0\",\"0\",\"0\",\"10\"\n")

	writeCSV(t, dir, "Y英雄特殊招募表_HeroRecruitSpecial.csv",
		"\"#name HeroRecruitSpecial\",\"#unique id\"\n"+
			"\"id\",\"heroPool\"\n"+
			"\"int\",\"keyv[]\"\n"+
			"\"*\",\"*\"\n"+
			"\"手动刷新次数\",\"英雄池\"\n"+
			"\"0\",\"1040001#0|1020001#10000\"\n"+
			"\"2\",\"1020001#0|1040001#10000\"\n")

	writeCSV(t, dir, "P排行榜奖励表_RankReward.csv",
		"\"#name RankReward\",\"#unique id\",\"#index type rewardId\",\"#collector type\",\"\",\"\"\n"+
			"\"id\",\"type\",\"rewardId\",\"condition\",\"reward\",\"tex\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"reward[]\",\"lang\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"类型\",\"奖励ID\",\"达到条件\",\"奖励\",\"条件描述\"\n"+
			"\"1\",\"2\",\"1\",\"20000\",\"2#20\",\"首位战力20000\"\n"+
			"\"2\",\"2\",\"2\",\"40000\",\"2#20|1#100\",\"首位战力40000\"\n"+
			"\"3\",\"1\",\"1\",\"10\",\"1#50\",\"等级10\"\n")

	writeCSV(t, dir, "X仙境守卫(村庄)_Fairyland.csv",
		"\"#name Fairyland\",\"#unique id\",\"\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"reward\",\"godHP\",\"fenceHP\",\"fenceBuild\",\"randomReward\",\"showRewrad\"\n"+
			"\"int\",\"reward\",\"int\",\"int\",\"cost\",\"int[]\",\"int[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"关卡\",\"奖励\",\"神血量\",\"栅栏血量\",\"建造消耗\",\"随机奖励\",\"展示奖励\"\n"+
			"\"1\",\"9#10\",\"10000\",\"100\",\"4#100\",\"2017#2022\",\"3003038#3003048\"\n"+
			"\"2\",\"9#20\",\"12000\",\"120\",\"4#120\",\"2017\",\"3003038\"\n")

	writeCSV(t, dir, "X仙境守卫怪物表(村庄)_FairylandMonster.csv",
		"\"#name FairylandMonster\",\"#unique id\",\"#index difficulty wave\",\"#collector difficulty\",\"\"\n"+
			"\"id\",\"difficulty\",\"wave\",\"monsters\",\"refreshType\"\n"+
			"\"int\",\"int\",\"int\",\"monster\",\"int\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"难度\",\"波\",\"怪物\",\"刷怪点类型\"\n"+
			"\"1\",\"1\",\"1\",\"1#7000991#1\",\"0\"\n"+
			"\"2\",\"1\",\"2\",\"1#7000992#1\",\"0\"\n"+
			"\"3\",\"7\",\"1\",\"1#7000991#1\",\"0\"\n")

	writeCSV(t, dir, "X仙境排行奖励表_VillageRank.csv",
		"\"#name VillageRank\",\"#unique id\",\"\",\"\"\n"+
			"\"id\",\"rankMax\",\"rankMin\",\"reward\"\n"+
			"\"int\",\"int\",\"int\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"排名下限\",\"排名上限\",\"奖励\"\n"+
			"\"1\",\"1\",\"1\",\"2#600|2000003#30|1#3000\"\n"+
			"\"2\",\"2\",\"10\",\"2000003#20\"\n"+
			"\"3\",\"51\",\"0\",\"2000003#5|1#500\"\n")

	writeCSV(t, dir, "F副本工具书表_DungeonBook.csv",
		"\"#name DungeonBook\",\"#unique id\",\"\",\"\"\n"+
			"\"id\",\"skillId\",\"weight\"\n"+
			"\"int\",\"int\",\"int\"\n"+
			"\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"技能ID\",\"权重\"\n"+
			"\"1\",\"1\",\"2500\"\n"+
			"\"2\",\"2\",\"2500\"\n")

	writeCSV(t, dir, "Z珍宝阁_TreasureHouse.csv",
		"\"#name TreasureHouse\",\"#unique id\",\"#index type period rechargeId\",\"#collector type period\",\"#index type period rewardId\",\"\",\"\",\"\",\"\"\n"+
			"\"id\",\"type\",\"period\",\"rechargeId\",\"rewardId\",\"condition\",\"limitType\",\"limitNum\",\"reward\"\n"+
			"\"int\",\"int\",\"int\",\"int\",\"int\",\"keyv[]\",\"int\",\"int\",\"reward[]\"\n"+
			"\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\",\"*\"\n"+
			"\"序号\",\"类型\",\"期数\",\"充值商品表ID\",\"是否为免费商品\",\"限制条件\",\"限购类型\",\"限购数量\",\"商品内容\"\n"+
			"\"1\",\"10005\",\"1\",\"5501\",\"0\",\"2#1\",\"0\",\"0\",\"2#30\"\n"+
			"\"2\",\"10007\",\"1\",\"0\",\"1\",\"2#1\",\"1\",\"1\",\"2#10|1#50\"\n"+
			"\"3\",\"10007\",\"1\",\"5601\",\"0\",\"2#1|4#2\",\"2\",\"2\",\"\"\n"+
			"\"4\",\"10009\",\"2\",\"16001\",\"0\",\"2#1\",\"1\",\"2\",\"1#5\"\n")

	tb, err := LoadTables(dir)
	if err != nil {
		t.Fatalf("LoadTables: %v", err)
	}
	if got := tb.BattleConst.Int("mainline_box_time"); got != 90 {
		t.Fatalf("mainline_box_time = %d, want 90", got)
	}
	if got := tb.BattleConst.Int("troop_init_num"); got != 3 {
		t.Fatalf("troop_init_num = %d, want 3", got)
	}
	items := tb.BattleConst.Items("hero_on_create")
	if len(items) != 1 || items[0].Item != 1020001 || items[0].Num != 1 {
		t.Fatalf("hero_on_create = %+v", items)
	}
	mr := tb.BattleConst.Items("multi_reward")
	if len(mr) != 2 || mr[0].Item != 1 || mr[0].Num != 10 || mr[1].Item != 2 || mr[1].Num != 20 {
		t.Fatalf("multi_reward = %+v", mr)
	}
	attrs := tb.BattleConst.Keyvs("hero_init_attr")
	if len(attrs) != 2 || attrs[0].Key != 210 || attrs[0].Value != 800 || attrs[1].Key != 209 || attrs[1].Value != 10000 {
		t.Fatalf("hero_init_attr = %+v", attrs)
	}
	if ints := tb.BattleConst.Ints("final_skill_factor"); len(ints) != 2 || ints[0] != 1 || ints[1] != 1 {
		t.Fatalf("final_skill_factor = %+v", ints)
	}

	fo := tb.FunctionOpen.All()
	if len(fo) != 2 || fo[0].ID != 10001 || fo[0].OpenCondition[0].Key != 1 || fo[0].OpenCondition[0].Value != 5 {
		t.Fatalf("FunctionOpen = %+v", fo)
	}
	if fo[1].Hide != 1 || fo[1].OpenCondition[0].Key != 6 || fo[1].OpenCondition[0].Value != 10015 {
		t.Fatalf("FunctionOpen[1] = %+v", fo[1])
	}

	pp := tb.HomeProducePool.Get(200, 2)
	if pp == nil || pp.MaxStore != 120 || pp.ProduceGap != 810 || pp.ProduceType != 4 || pp.Produce != 12 ||
		len(pp.UpCost) != 1 || pp.UpCost[0].Item != 4 || pp.UpCost[0].Num != 200 {
		t.Fatalf("produce pool = %+v", pp)
	}
	if tb.HomeProducePool.Get(200, 3) != nil {
		t.Fatal("unexpected producer level 3")
	}
	sh := tb.HomeStoreHouse.Get(0)
	if sh == nil || sh.Meat != 600 || sh.Wood != 700 || sh.Mine != 800 {
		t.Fatalf("store house = %+v", sh)
	}
	if !tb.Guide.Has(1, 2) || tb.Guide.Has(1, 3) {
		t.Fatal("guide lookup mismatch")
	}

	ft := tb.MainlineTask.FirstTask()
	if ft == nil || ft.ID != 10001 || ft.TaskType != "KILL_MONSTER" || ft.TaskTargetNum != 3 ||
		len(ft.TaskParams) != 1 || ft.TaskParams[0] != 7000001 || len(ft.Rewards) != 1 || ft.Rewards[0].Item != 1 {
		t.Fatalf("first task = %+v", ft)
	}
	t2 := tb.MainlineTask.Get(10002)
	if t2 == nil || t2.PreTask != 10001 || t2.Parallel != 1 || len(t2.Rewards) != 2 || t2.Rewards[1].Item != 5 {
		t.Fatalf("task 10002 = %+v", t2)
	}

	sc := tb.MainlineScene.First()
	if sc == nil || sc.ID != 1000 || sc.BossID != 7000003 || sc.NextScene != 1001 {
		t.Fatalf("first scene = %+v", sc)
	}
	if tb.MainlineScene.Get(1001).ReviveZone != 2 {
		t.Fatal("scene 1001 mismatch")
	}
	if h := tb.HeroType.Get(1040001); h == nil || h.Quality != 5 || h.Element != 3 {
		t.Fatalf("hero type = %+v", h)
	}
	if len(tb.HeroType.All()) != 2 {
		t.Fatalf("hero types = %d", len(tb.HeroType.All()))
	}
	if it := tb.Item.Get(2000010); it == nil || it.Kind != 200 || it.Name != "改名卡" {
		t.Fatalf("item = %+v", it)
	}
	hl := tb.HeroLevel.Get(1020001, 1)
	if hl == nil || hl.CostBody != 1 || len(hl.LevelAttribute) != 2 || hl.LevelAttribute[0].Key != 203 ||
		len(hl.Skills) != 2 || hl.Skills[1].Value != 0 {
		t.Fatalf("hero level = %+v", hl)
	}
	if lv := tb.HeroLevel.Levels(1020001); len(lv) != 2 {
		t.Fatalf("hero levels = %d", len(lv))
	}
	if tb.HeroLevel.Get(1020001, 3) != nil {
		t.Fatal("unexpected hero level 3")
	}
	sl := tb.SkillLevel.Get(4201101, 2)
	if sl == nil || sl.Fighting != 12 || len(sl.NailAttr) != 1 || sl.NailAttr[0].Key != 203 || sl.NailAttr[0].Value != 5 {
		t.Fatalf("skill level = %+v", sl)
	}
	aw := tb.HeroAwaken.Find(3, 1)
	if aw == nil || len(aw.Attr) != 2 || aw.Attr[0].Key != 205 || aw.Attr[0].Value != 500 || aw.OtherQuality != 4 {
		t.Fatalf("hero awaken = %+v", aw)
	}
	if tb.HeroAwaken.Find(3, 2) != nil {
		t.Fatal("unexpected awaken level 2")
	}
	if fl := tb.BattleConst.Floats("fighting_factor"); len(fl) != 11 {
		t.Fatalf("fighting_factor = %v", fl)
	}
	nb := tb.NpcBuilding.Get(200)
	if nb == nil || nb.Type != 2 || nb.PreBuildingID != 0 || nb.CostThing[0].Item != 4 || nb.CostThing[0].Num != 10 {
		t.Fatalf("npc building = %+v", nb)
	}
	if nb301 := tb.NpcBuilding.Get(301); nb301 == nil || nb301.Type != 3 || nb301.Level != 1 {
		t.Fatalf("npc building 301 = %+v", nb301)
	}

	fog := tb.SceneFog.Get(1000, 1)
	if fog == nil || fog.OpenLevel != 1 || len(fog.OpenCosts) != 1 || fog.OpenCosts[0].Item != 4 || fog.OpenCosts[0].Num != 5 ||
		len(fog.OpenRewards) != 1 || fog.OpenRewards[0].Item != 1 || fog.BelongZoneID != 1 {
		t.Fatalf("scene fog = %+v", fog)
	}
	if tp := tb.SceneTeleport.Get(1000, 2); tp == nil || len(tp.OpenCosts) != 1 || tp.OpenCosts[0].Item != 5 {
		t.Fatalf("scene teleport = %+v", tp)
	}
	npc := tb.SceneNpc.Get(1000, 1)
	if npc == nil || len(npc.QuestCosts) != 1 || len(npc.FinishRewards) != 1 || npc.FinishRewards[0].Item != 1010005 || npc.FinishRewards[0].Num != 1 {
		t.Fatalf("scene npc = %+v", npc)
	}
	hv := tb.Harvest.Get(4000001)
	if hv == nil || hv.RefreshTime != 300 || hv.NeedNum != 1 || len(hv.Produce) != 1 || hv.Produce[0].Item != 4 || hv.Produce[0].Num != 1 {
		t.Fatalf("harvest = %+v", hv)
	}
	if box := tb.MainlineTreasureBox.GetTimeBox(4); box == nil || box.Idx != 3 || len(box.Reward) != 2 || box.Reward[1] != 501502 {
		t.Fatalf("time box = %+v", box)
	}
	if box := tb.MainlineTreasureBox.GetBossBox(7000003); box == nil || box.Idx != 4 || len(box.Reward) != 1 || box.Reward[0] != 501503 {
		t.Fatalf("boss box = %+v", box)
	}
	if pack := tb.ItemRandomPack.Groups(3); len(pack) != 1 || pack[0].Weight != 1 || len(pack[0].Reward) != 2 ||
		pack[0].Reward[0].Rate != 2500 || pack[0].Reward[0].Item != 1 || pack[0].Reward[0].Num != 6 ||
		pack[0].Reward[1].Rate != 7500 || pack[0].Reward[1].Item != 4 || pack[0].Reward[1].Num != 60 {
		t.Fatalf("item random pack = %+v", pack)
	}
	mon := tb.Monster.Get(7000001)
	if mon == nil || mon.Level != 1 || mon.Type != 1 || mon.RefreshTime != 60 || len(mon.Attribute) != 3 ||
		mon.Attribute[0].Key != 202 || mon.Attribute[0].Value != 26 || len(mon.Produce) != 1 || mon.Produce[0].Item != 3 || mon.Produce[0].Num != 8 ||
		len(mon.RandomProduce) != 1 || mon.RandomProduce[0] != 3 || mon.Fighting != 120 {
		t.Fatalf("monster = %+v", mon)
	}
	if boss := tb.Monster.Get(7000003); boss == nil || boss.Type != 3 || boss.RefreshTime != -1 {
		t.Fatalf("boss = %+v", boss)
	}
	ob := tb.OfflineBenefits.GetInMonsterCollector(7000003)
	if len(ob) != 2 || ob[0].Item != 3 || ob[0].Min != 10 || ob[0].Max != 20 || ob[0].Time != 5 || ob[1].Item != 4 {
		t.Fatalf("offline benefits = %+v", ob)
	}
	if got := tb.ExpLimit.ExpRate(50); got != 1 {
		t.Fatalf("exp rate 50 = %v", got)
	}
	if got := tb.ExpLimit.ExpRate(200); got != 0.5 {
		t.Fatalf("exp rate 200 = %v", got)
	}
	if z := tb.SceneZone.Get(1000, 1); z == nil || z.SafeZone != 1 || z.MapData != "2000010.json" {
		t.Fatalf("scene zone = %+v", z)
	}
	if len(tb.SceneZone.ByScene(1000)) != 2 {
		t.Fatalf("scene zones = %d", len(tb.SceneZone.ByScene(1000)))
	}
	if pl := tb.PlayerLevel.Get(2); pl == nil || pl.Exp != 225 {
		t.Fatalf("player level 2 = %+v", pl)
	}
	if tb.PlayerLevel.Get(3) != nil {
		t.Fatal("unexpected player level 3")
	}
	if ft := tb.MainlineTask.FindByPreTask(10001); ft == nil || ft.ID != 10002 {
		t.Fatalf("find by preTask = %+v", ft)
	}
	eq := tb.Equip.Get(3001041)
	if eq == nil || eq.Type != 1 || eq.Quality != 4 || eq.Level != 10 || eq.AttrRep != 101001 || eq.Appraise != 1 ||
		eq.Score != 3000 || len(eq.Attrs) != 2 || eq.Attrs[1].Key != 203 || eq.Attrs[1].Value != 18 ||
		len(eq.SmeltReward) != 1 || eq.SmeltReward[0].Item != 1 {
		t.Fatalf("equip 3001041 = %+v", eq)
	}
	if eq := tb.Equip.Get(3001011); eq == nil || eq.Appraise != 0 || eq.SuitID != 0 {
		t.Fatalf("equip 3001011 = %+v", eq)
	}
	if len(tb.EquipRate.All()) != 2 || tb.EquipRate.All()[1].Weight != 3000 || tb.EquipRate.All()[1].AttrUp != 5500 {
		t.Fatalf("equip rate = %+v", tb.EquipRate.All())
	}
	stash := tb.EquipattrStash.GetInStashCollector(101001)
	if len(stash) != 2 || stash[0].Type != 202 || stash[0].Max != 79 || stash[0].Weight != 500 || stash[0].Score != 100 {
		t.Fatalf("equipattr stash = %+v", stash)
	}
	if tb.EquipattrStash.GetInStashCollector(999) != nil {
		t.Fatal("unexpected stash 999")
	}
	suit := tb.EquipSuitAttr.GetInSuitCollector(1001)
	if len(suit) != 2 || suit[0].Num != 2 || !suit[0].HasAttr || suit[0].Attr.Key != 203 || suit[0].Attr.Value != 1775 {
		t.Fatalf("equip suit attr = %+v", suit)
	}
	if qb := tb.QuickBuying.Get(1); qb == nil || qb.Num != 2 || len(qb.Cost) != 1 || qb.Cost[0].Item != 2 || qb.Cost[0].Num != 1 {
		t.Fatalf("quick buying = %+v", qb)
	}
	tg := tb.TrainingGeneralCamp.Get(2)
	if tg == nil || tg.Level != 1 || tg.Attr.Key != 203 || tg.Attr.Value != 3 || len(tg.CostThing) != 1 || tg.CostThing[0].Item != 6 || tg.CostThing[0].Num != 1 {
		t.Fatalf("training general camp 2 = %+v", tg)
	}
	if len(tg.LevelAttr) != 2 || tg.LevelAttr[0].Key != 202 || tg.LevelAttr[0].Value != 20 || tg.LevelAttr[1].Key != 203 || tg.LevelAttr[1].Value != 3 {
		t.Fatalf("training general camp levelAttr 2 = %+v", tg.LevelAttr)
	}
	if tg3 := tb.TrainingGeneralCamp.Get(3); tg3 == nil || len(tg3.LevelAttr) != 2 || tg3.LevelAttr[0].Value != 40 || tg3.LevelAttr[1].Value != 3 {
		t.Fatalf("training general camp 3 = %+v", tg3)
	}
	if tb.TrainingGeneralCamp.Get(4) != nil {
		t.Fatal("unexpected training general camp 4")
	}
	te1 := tb.TrainingExpertCamp.Get(1)
	if te1 == nil || te1.Type != 3 || te1.Num != 1 || te1.HasLevelAttr || len(te1.CostThing) != 1 || te1.CostThing[0].Item != 2000001 {
		t.Fatalf("training expert camp 1 = %+v", te1)
	}
	te2 := tb.TrainingExpertCamp.Get(2)
	if te2 == nil || te2.Type != 1 || !te2.HasLevelAttr || len(te2.LevelAttr) != 1 || te2.LevelAttr[0].Key != 206 || te2.LevelAttr[0].Value != 500 {
		t.Fatalf("training expert camp 2 = %+v", te2)
	}
	te3 := tb.TrainingExpertCamp.Get(3)
	if te3 == nil || len(te3.LevelAttr) != 2 || te3.LevelAttr[0].Key != 206 || te3.LevelAttr[0].Value != 500 || te3.LevelAttr[1].Key != 205 || te3.LevelAttr[1].Value != 500 {
		t.Fatalf("training expert camp 3 = %+v", te3)
	}
	if te4 := tb.TrainingExpertCamp.Get(4); te4 == nil || te4.HasLevelAttr {
		t.Fatalf("training expert camp 4 = %+v", te4)
	}
	if types := tb.HandbookCatalog.Types(); len(types) != 3 || types[0] != 0 || types[1] != 1 || types[2] != 2 {
		t.Fatalf("handbook catalog types = %v", types)
	}
	if hc := tb.HandbookCatalog.Get(111); hc == nil || hc.Type != 1 || hc.GroupName != "人族" || hc.Quality != 5 {
		t.Fatalf("handbook catalog 111 = %+v", hc)
	}
	if first := tb.HandbookCatalog.GetInTypeCollector(1); len(first) != 1 || first[0].ID != 111 {
		t.Fatalf("handbook catalog type 1 = %+v", first)
	}
	if hi := tb.HandbookIdentity.Get(1040001); hi == nil || hi.Quality != 5 || hi.UpType != 1 || hi.Catalog != 111 || hi.Suit != 111 {
		t.Fatalf("handbook identity 1040001 = %+v", hi)
	}
	if list := tb.HandbookIdentity.FindInCatalogCollector(111); len(list) != 2 || list[1].ID != 1040004 {
		t.Fatalf("handbook catalog collector = %+v", list)
	}
	if list := tb.HandbookIdentity.FindInSuitCollector(211); len(list) != 1 || list[0].ID != 2005001 {
		t.Fatalf("handbook suit collector = %+v", list)
	}
	if tb.HandbookIdentity.FindInSuitCollector(999) != nil {
		t.Fatal("unexpected handbook suit 999")
	}
	if hl := tb.HandbookLevel.Find(1, 2, 1); hl == nil || hl.NeedCost != 1 || hl.Point != 1 || len(hl.Attrs) != 2 || hl.Attrs[1].Key != 203 || hl.Attrs[1].Value != 2 {
		t.Fatalf("handbook level 1/2/1 = %+v", hl)
	}
	if hl := tb.HandbookLevel.Find(5, 1, 1); hl == nil || hl.NeedLevel != 1 || hl.Point != 5 {
		t.Fatalf("handbook level 5/1/1 = %+v", hl)
	}
	if tb.HandbookLevel.Find(1, 2, 2) != nil {
		t.Fatal("unexpected handbook level 1/2/2")
	}
	if hs := tb.HandbookSuit.Get(111); hs == nil || len(hs.Attrs) != 1 || hs.Attrs[0].Key != 211 || hs.Attrs[0].Value != 1000 || hs.Describe != "暴击+10%" {
		t.Fatalf("handbook suit 111 = %+v", hs)
	}
	if hp := tb.HandbookProcessor.Get(1); hp == nil || hp.NeedPoint != 20 || len(hp.Rewards) != 1 || hp.Rewards[0].Item != 2 || hp.Rewards[0].Num != 25 {
		t.Fatalf("handbook processor 1 = %+v", hp)
	}
	if tb.HandbookProcessor.Get(3) != nil {
		t.Fatal("unexpected handbook processor 3")
	}
	if ec := tb.EvilCatalog.Get(2041101, 2); ec == nil || ec.CostBody != 2 || len(ec.Attr) != 2 || ec.Attr[0].Key != 224 || ec.Attr[0].Value != 8 {
		t.Fatalf("evil catalog 2041101/2 = %+v", ec)
	}
	if tb.EvilCatalog.Get(2041101, 3) != nil {
		t.Fatal("unexpected evil catalog 2041101/3")
	}
	if et := tb.EvilType.Get(2041201); et == nil || et.Series != 1 || et.Quality != 2 || et.Name != "河狸" {
		t.Fatalf("evil type 2041201 = %+v", et)
	}
	if len(tb.EvilType.All()) != 3 {
		t.Fatalf("evil types = %d", len(tb.EvilType.All()))
	}
	if es := tb.EvilSuit.Collector(1); len(es) != 2 || es[0].SuitNum != 6 || es[0].Attrs[0].Key != 224 || es[1].SuitNum != 12 || es[1].Attrs[0].Key != 223 {
		t.Fatalf("evil suit collector 1 = %+v", es)
	}
	if tb.EvilSuit.Collector(999) != nil {
		t.Fatal("unexpected evil suit 999")
	}
	es1 := tb.EvilSoul.Get(2001101)
	if es1 == nil || es1.RefineTime != 2 || len(es1.Reward) != 1 || es1.Reward[0].Item != 1 || es1.Reward[0].Num != 100 ||
		len(es1.WeightReward) != 1 || es1.WeightReward[0].Rate != 10000 || es1.WeightReward[0].Item != 2002001 ||
		len(es1.RandomReward) != 1 || es1.RandomReward[0].Rate != 2000 {
		t.Fatalf("evil soul 2001101 = %+v", es1)
	}
	if sorted := tb.EvilSoul.AllSorted(); len(sorted) != 2 || sorted[0].ID != 2001103 || sorted[1].ID != 2001101 {
		t.Fatalf("evil soul sorted = %+v", sorted)
	}
	gg, ok := tb.GiftGroup.InTypeGroupID(1, 10001)
	if !ok || len(gg) != 2 || gg[0].Level != 1 || gg[0].FixationReward[0].Item != 1 || gg[0].FixationReward[0].Num != 100 ||
		gg[1].Level != 10 || len(gg[1].RandomReward) != 1 || gg[1].RandomReward[0].Rate != 1000 {
		t.Fatalf("gift group 1/10001 = %+v", gg)
	}
	if gg2, ok := tb.GiftGroup.InTypeGroupID(2, 10002); !ok || len(gg2) != 1 || len(gg2[0].OptionReward) != 2 || gg2[0].OptionReward[1].Item != 2 || gg2[0].OptionReward[1].Num != 120 {
		t.Fatalf("gift group 2/10002 = %+v", gg2)
	}
	if _, ok := tb.GiftGroup.InTypeGroupID(9, 10001); ok {
		t.Fatal("unexpected gift group 9/10001")
	}
	xb := tb.XianShiLiBao.Get(10000)
	if xb == nil || xb.Type != 1 || xb.ChargeProductID != 8100 || xb.VipLevel != 0 || len(xb.Condition) != 1 || xb.Condition[0] != 10 ||
		len(xb.DiffReward) != 0 || xb.Countdown != 240 {
		t.Fatalf("xian shi li bao 10000 = %+v", xb)
	}
	xb2 := tb.XianShiLiBao.Get(20001)
	if xb2 == nil || xb2.Type != 2 || xb2.VipLevel != 3 || len(xb2.Condition) != 2 || xb2.Condition[0] != 1040001 || xb2.Condition[1] != 1 ||
		len(xb2.DiffReward) != 1 || xb2.DiffReward[0].Item != 1040001 || xb2.DiffReward[0].Num != 60 || xb2.Countdown != 60 {
		t.Fatalf("xian shi li bao 20001 = %+v", xb2)
	}
	if xb3 := tb.XianShiLiBao.Get(30001); xb3 == nil || len(xb3.Condition) != 2 || xb3.Condition[1] != 10027 {
		t.Fatalf("xian shi li bao 30001 = %+v", xb3)
	}
	if list, ok := tb.XianShiLiBao.FindInTypeCollector(2); !ok || len(list) != 1 || list[0].ID != 20001 {
		t.Fatalf("xian shi li bao type 2 = %+v ok=%v", list, ok)
	}
	if _, ok := tb.XianShiLiBao.FindInTypeCollector(5); ok {
		t.Fatal("unexpected xian shi li bao type 5")
	}
	if len(tb.XianShiLiBao.All()) != 5 {
		t.Fatalf("xian shi li bao rows = %d", len(tb.XianShiLiBao.All()))
	}
	gc := tb.GiftCode.Get(10001)
	if gc == nil || gc.Name != "SVIP666" || gc.StartTime != "2024-1-1" || gc.EndTime != "2029-1-1" ||
		len(gc.Rewards) != 2 || gc.Rewards[0].Item != 2 || gc.Rewards[0].Num != 10 || gc.Rewards[1].Item != 6 || gc.Rewards[1].Num != 5 {
		t.Fatalf("gift code 10001 = %+v", gc)
	}
	if tb.GiftCode.Get(99999) != nil || len(tb.GiftCode.All()) != 2 {
		t.Fatalf("gift code table = %+v", tb.GiftCode.All())
	}
	if text, ok := tb.LanguageTips.Lookup("cn", "210001"); !ok || text != "兑换码服务暂时无法使用，请稍后再尝试" {
		t.Fatalf("language tips cn 210001 = %q ok=%v", text, ok)
	}
	if text, ok := tb.LanguageTips.Lookup("en", "210002"); !ok || text != "Gift code invalid" {
		t.Fatalf("language tips en 210002 = %q ok=%v", text, ok)
	}
	if text, ok := tb.LanguageTips.Lookup("en", "210001"); !ok || text != "" {
		t.Fatalf("language tips en 210001 = %q ok=%v", text, ok)
	}
	if text, ok := tb.LanguageTips.Lookup("cn", "999999"); ok || text != "" {
		t.Fatalf("language tips missing = %q ok=%v", text, ok)
	}
	if got := tb.LanguageTips.GetText("cn", "210002"); got != "兑换码无效" {
		t.Fatalf("language tips GetText 210002 = %q", got)
	}
	if got := tb.LanguageTips.GetText("cn", "999999"); got != "999999" {
		t.Fatalf("language tips GetText missing = %q", got)
	}
	lg := tb.LoginGift.Get(1)
	if lg == nil || len(lg.Reward) != 1 || lg.Reward[0].Item != 1 || lg.Reward[0].Num != 300 || lg.BigGift != 0 {
		t.Fatalf("login gift 1 = %+v", lg)
	}
	if lg2 := tb.LoginGift.Get(2); lg2 == nil || lg2.BigGift != 1 || lg2.Reward[0].Item != 2 || lg2.Reward[0].Num != 100 {
		t.Fatalf("login gift 2 = %+v", lg2)
	}
	if tb.LoginGift.Get(3) != nil || len(tb.LoginGift.All()) != 2 {
		t.Fatalf("login gift table = %+v", tb.LoginGift.All())
	}
	sg := tb.SignGift.Get(2)
	if sg == nil || len(sg.Reward) != 1 || sg.Reward[0].Item != 7 || sg.Reward[0].Num != 60 {
		t.Fatalf("sign gift 2 = %+v", sg)
	}
	if tb.SignGift.Get(3) != nil || len(tb.SignGift.All()) != 2 {
		t.Fatalf("sign gift table = %+v", tb.SignGift.All())
	}
	v0 := tb.Vip.Get(0)
	if v0 == nil || v0.NeedExp != 60 || len(v0.Privilege) != 1 || v0.Privilege[0].Key != 0 || v0.Privilege[0].Value != 0 {
		t.Fatalf("vip 0 = %+v", v0)
	}
	v1 := tb.Vip.Get(1)
	if v1 == nil || v1.NeedExp != 300 || len(v1.Privilege) != 1 || v1.Privilege[0].Key != 101 || v1.Privilege[0].Value != 500 ||
		len(v1.Rewards) != 2 || v1.Rewards[0].Item != 6 || v1.Rewards[0].Num != 300 || v1.CurrentPrice != 188 {
		t.Fatalf("vip 1 = %+v", v1)
	}
	if tb.Vip.Get(2) != nil {
		t.Fatal("unexpected vip 2")
	}
	pb1 := tb.PrivilegeBoost.Get(10002)
	if pb1 == nil || pb1.Name != "秘境特权" || len(pb1.Privilege) != 1 || pb1.Privilege[0].Key != 103 || pb1.Privilege[0].Value != 0 {
		t.Fatalf("privilege boost 10002 = %+v", pb1)
	}
	if tb.PrivilegeBoost.Get(10003) != nil || len(tb.PrivilegeBoost.All()) != 2 {
		t.Fatalf("privilege boost table = %+v", tb.PrivilegeBoost.All())
	}
	pbt1 := tb.PrivilegeBoostType.Get(101)
	if pbt1 == nil || len(pbt1.Path) != 3 || pbt1.Path[0] != 1400001 || pbt1.Path[2] != 400007 {
		t.Fatalf("privilege boost type 101 = %+v", pbt1)
	}
	if pbt2 := tb.PrivilegeBoostType.Get(102); pbt2 == nil || len(pbt2.Path) != 1 || pbt2.Path[0] != 400006 {
		t.Fatalf("privilege boost type 102 = %+v", pbt2)
	}
	if pbt3 := tb.PrivilegeBoostType.Get(103); pbt3 == nil || len(pbt3.Path) != 0 {
		t.Fatalf("privilege boost type 103 = %+v", pbt3)
	}
	if tb.PrivilegeBoostType.Get(104) != nil {
		t.Fatal("unexpected privilege boost type 104")
	}
	m1 := tb.Mail.Get(1)
	if m1 == nil || m1.ExpireDay != 1 || len(m1.ServerTitleFormat) != 1 || m1.ServerTitleFormat[0] != "SHOW" ||
		len(m1.ServerContentFormat) != 1 || m1.ServerContentFormat[0] != "SHOW" {
		t.Fatalf("mail 1 = %+v", m1)
	}
	m999 := tb.Mail.Get(999)
	if m999 == nil || m999.ExpireDay != 10 || len(m999.ServerTitleFormat) != 1 || m999.ServerTitleFormat[0] != "PLAYER" ||
		len(m999.ServerContentFormat) != 2 || m999.ServerContentFormat[0] != "PLAYER" || m999.ServerContentFormat[1] != "SHOW" ||
		m999.Title != "玩家{0}的测试邮件" {
		t.Fatalf("mail 999 = %+v", m999)
	}
	mEquip := tb.Mail.Get(1200001)
	if mEquip == nil || mEquip.ExpireDay != 2 || len(mEquip.ServerTitleFormat) != 0 || len(mEquip.ServerContentFormat) != 0 ||
		mEquip.Comment != "装备背包超限" {
		t.Fatalf("mail 1200001 = %+v", mEquip)
	}
	if tb.Mail.Get(2) != nil || len(tb.Mail.All()) != 3 {
		t.Fatalf("mail table = %+v", tb.Mail.All())
	}
	dw1 := tb.DailyWeeklyTask.Get(10001)
	if dw1 == nil || dw1.Type != 1 || dw1.TaskType != "LOGIN" || len(dw1.TaskParams) != 0 || dw1.TaskTargetNum != 1 ||
		len(dw1.RewardPoints) != 2 || dw1.RewardPoints[0].Item != 101 || dw1.RewardPoints[0].Num != 10 ||
		dw1.RewardPoints[1].Item != 1 || dw1.RewardPoints[1].Num != 50 {
		t.Fatalf("daily weekly task 10001 = %+v", dw1)
	}
	dw6 := tb.DailyWeeklyTask.Get(10006)
	if dw6 == nil || len(dw6.TaskParams) != 1 || dw6.TaskParams[0] != 1 || dw6.TaskTargetNum != 200 {
		t.Fatalf("daily weekly task 10006 = %+v", dw6)
	}
	if tb.DailyWeeklyTask.Get(10002) != nil || len(tb.DailyWeeklyTask.All()) != 3 {
		t.Fatalf("daily weekly task table = %+v", tb.DailyWeeklyTask.All())
	}
	if cols := tb.DailyWeeklyTask.Collector(1); len(cols) != 2 || cols[0].ID != 10001 || cols[1].ID != 10006 {
		t.Fatalf("daily weekly task collector 1 = %+v", cols)
	}
	if cols := tb.DailyWeeklyTask.Collector(2); len(cols) != 1 || cols[0].ID != 20001 {
		t.Fatalf("daily weekly task collector 2 = %+v", cols)
	}
	if cols := tb.DailyWeeklyTask.Collector(3); cols != nil {
		t.Fatalf("daily weekly task collector 3 = %+v", cols)
	}
	gb1 := tb.DailyWeeklyGiftBox.Get(1)
	if gb1 == nil || gb1.Type != 1 || gb1.RewardNum != 1 || gb1.Points != 20 || len(gb1.Rewards) != 2 ||
		gb1.Rewards[0].Item != 1 || gb1.Rewards[0].Num != 50 || gb1.Rewards[1].Item != 2001003 || gb1.Rewards[1].Num != 3 {
		t.Fatalf("gift box 1 = %+v", gb1)
	}
	if cols := tb.DailyWeeklyGiftBox.Collector(1); len(cols) != 2 || cols[0].ID != 1 || cols[1].ID != 2 {
		t.Fatalf("gift box collector 1 = %+v", cols)
	}
	if cols := tb.DailyWeeklyGiftBox.Collector(2); len(cols) != 1 || cols[0].ID != 6 {
		t.Fatalf("gift box collector 2 = %+v", cols)
	}
	if cols := tb.DailyWeeklyGiftBox.Collector(3); cols != nil {
		t.Fatalf("gift box collector 3 = %+v", cols)
	}
	if gb := tb.DailyWeeklyGiftBox.FindByTypeRewardNum(2, 1); gb == nil || gb.ID != 6 {
		t.Fatalf("gift box find (2,1) = %+v", gb)
	}
	if gb := tb.DailyWeeklyGiftBox.FindByTypeRewardNum(2, 2); gb != nil {
		t.Fatalf("gift box find (2,2) = %+v", gb)
	}
	at := tb.AchievementTask.Get(1002)
	if at == nil || at.PreTask != 1001 || at.TaskType != "LOGIN" || len(at.TaskParams) != 0 || at.TaskTargetNum != 4 ||
		len(at.Rewards) != 2 || at.Rewards[0].Item != 101 || at.Rewards[1].Item != 1 || at.Rewards[1].Num != 50 {
		t.Fatalf("achievement task 1002 = %+v", at)
	}
	at3 := tb.AchievementTask.Get(1201)
	if at3 == nil || len(at3.TaskParams) != 1 || at3.TaskParams[0] != 1 || at3.TaskTargetNum != 5 ||
		len(at3.Rewards) != 1 || at3.Rewards[0].Item != 103 || at3.Rewards[0].Num != 20 {
		t.Fatalf("achievement task 1201 = %+v", at3)
	}
	if tb.AchievementTask.Get(9999) != nil || len(tb.AchievementTask.All()) != 4 {
		t.Fatalf("achievement task table = %+v", tb.AchievementTask.All())
	}
	if next := tb.AchievementTask.FindByPreTask(1001); next == nil || next.ID != 1002 {
		t.Fatalf("achievement find preTask 1001 = %+v", next)
	}
	// preTaskIndex is put in file order: duplicate preTask 0 keeps the last row.
	if first := tb.AchievementTask.FindByPreTask(0); first == nil || first.ID != 1201 {
		t.Fatalf("achievement find preTask 0 = %+v", first)
	}
	if types := tb.AchievementTask.TaskTypes(); len(types) != 3 || types[0] != "LOGIN" || types[1] != "ROLE_LEVEL" || types[2] != "KILL_TYPE_MONSTER" {
		t.Fatalf("achievement task types = %v", types)
	}
	if cols := tb.AchievementTask.Collector("LOGIN"); len(cols) != 2 || cols[0].ID != 1001 || cols[1].ID != 1002 {
		t.Fatalf("achievement LOGIN collector = %+v", cols)
	}
	if cols := tb.AchievementTask.Collector("NOPE"); cols != nil {
		t.Fatalf("achievement NOPE collector = %+v", cols)
	}
	ap1 := tb.AchievementPoints.Get(1)
	if ap1 == nil || ap1.NeedPoint != 100 || len(ap1.Rewards) != 1 || ap1.Rewards[0].Item != 2 || ap1.Rewards[0].Num != 250 {
		t.Fatalf("achievement points 1 = %+v", ap1)
	}
	if tb.AchievementPoints.Get(3) != nil || len(tb.AchievementPoints.All()) != 2 {
		t.Fatalf("achievement points table = %+v", tb.AchievementPoints.All())
	}
	st := tb.ShopType.Get(10001)
	if st == nil || st.ShopName != "神像商店" || st.ResetType != 5 || st.ShopType != 1 {
		t.Fatalf("shop type 10001 = %+v", st)
	}
	if tb.ShopType.Get(99999) != nil || len(tb.ShopType.All()) != 2 {
		t.Fatalf("shop type table = %+v", tb.ShopType.All())
	}
	es := tb.ExchangeShop.FindInShopIdRoundProductId(10001, 1, 1)
	if es == nil || es.ID != 1 || es.Product.Item != 1040001 || es.Product.Num != 20 ||
		es.Condition.Key != 0 || es.Condition.Value != 0 || es.Limit != 1 ||
		es.Cost.Item != 8 || es.Cost.Num != 3000 {
		t.Fatalf("exchange shop 10001/1/1 = %+v", es)
	}
	es2 := tb.ExchangeShop.FindInShopIdRoundProductId(10001, 2, 1)
	if es2 == nil || es2.Condition.Key != 5 || es2.Condition.Value != 10 || es2.Limit != 0 ||
		es2.Cost.Item != 10 || es2.Cost.Num != 50 || es2.FreeTimes != 1 || es2.Advertising != 1 || es2.CloseDay != 7 {
		t.Fatalf("exchange shop 10001/2/1 = %+v", es2)
	}
	// Empty condition cell -> default Keyv{0,0}; empty/zero cost num stays 0.
	es3 := tb.ExchangeShop.FindInShopIdRoundProductId(10010, 1, 1)
	if es3 == nil || es3.Condition.Key != 0 || es3.Cost.Num != 0 || es3.FreeTimes != 1 {
		t.Fatalf("exchange shop 10010/1/1 = %+v", es3)
	}
	if es3 := tb.ExchangeShop.FindInShopIdRoundProductId(10010, 1, 2); es3 == nil || es3.Condition.Key != 2 || es3.Condition.Value != 20 {
		t.Fatalf("exchange shop 10010/1/2 = %+v", es3)
	}
	if tb.ExchangeShop.FindInShopIdRoundProductId(10001, 3, 1) != nil {
		t.Fatal("unexpected exchange shop 10001/3/1")
	}
	if cols := tb.ExchangeShop.FindInShopIdRoundCollector(10001, 1); len(cols) != 1 || cols[0].ID != 1 {
		t.Fatalf("exchange shop collector 10001/1 = %+v", cols)
	}
	if cols := tb.ExchangeShop.FindInShopIdRoundCollector(10001, 9); cols != nil {
		t.Fatalf("exchange shop collector 10001/9 = %+v", cols)
	}
	if len(tb.ExchangeShop.All()) != 4 {
		t.Fatalf("exchange shop table rows = %d", len(tb.ExchangeShop.All()))
	}
	pn := tb.PrivilegeNormal.Get(1)
	if pn == nil || pn.RechargeID != 11001 || pn.Days != 7 || pn.Active != 1 ||
		pn.ItemBg != "ui_main_zhouka" || pn.ItemlistBg != "bg_goumaijide_3" {
		t.Fatalf("privilege normal 1 = %+v", pn)
	}
	if len(pn.RechargeRewards) != 4 || pn.RechargeRewards[0].Item != 2001025 || pn.RechargeRewards[0].Num != 50 ||
		pn.RechargeRewards[3].Item != 1 || pn.RechargeRewards[3].Num != 300 {
		t.Fatalf("privilege normal 1 rechargeRewards = %+v", pn.RechargeRewards)
	}
	if len(pn.DailyRewards) != 4 || pn.DailyRewards[0].Item != 2 || pn.DailyRewards[0].Num != 50 ||
		pn.DailyRewards[3].Item != 2000008 || pn.DailyRewards[3].Num != 10 {
		t.Fatalf("privilege normal 1 dailyRewards = %+v", pn.DailyRewards)
	}
	if len(pn.ChooseRewards) != 0 {
		t.Fatalf("privilege normal 1 chooseRewards = %+v", pn.ChooseRewards)
	}
	pn3 := tb.PrivilegeNormal.GetByRechargeID(11003)
	if pn3 == nil || pn3.ID != 3 || pn3.Days != 0 || len(pn3.DailyRewards) != 2 {
		t.Fatalf("privilege normal rechargeId 11003 = %+v", pn3)
	}
	if tb.PrivilegeNormal.Get(2) != nil || tb.PrivilegeNormal.GetByRechargeID(11002) != nil {
		t.Fatal("unexpected privilege normal lookup result")
	}
	if len(tb.PrivilegeNormal.All()) != 3 {
		t.Fatalf("privilege normal table rows = %d", len(tb.PrivilegeNormal.All()))
	}
	bt6 := tb.BattleType.Get(6)
	if bt6 == nil || bt6.Name != "黄金洞窟" || bt6.BattleTime != 60000 || bt6.DefaultScene != 6001 ||
		len(bt6.FreeTicket) != 1 || bt6.FreeTicket[0].Item != 2001001 || bt6.FreeTicket[0].Num != 1 {
		t.Fatalf("battle type 6 = %+v", bt6)
	}
	if bt1 := tb.BattleType.Get(1); bt1 == nil || bt1.BattleTime != 0 || len(bt1.FreeTicket) != 0 {
		t.Fatalf("battle type 1 = %+v", bt1)
	}
	gp1 := tb.GoldenPigStage.Get(1)
	if gp1 == nil || gp1.RefreshType != 0 || gp1.SceneID != 6001 || len(gp1.Reward) != 1 || gp1.Reward[0].Item != 1 || gp1.Reward[0].Num != 200 {
		t.Fatalf("golden pig stage 1 = %+v", gp1)
	}
	if len(gp1.Monsters) != 1 || gp1.Monsters[0].Pos != 1 || gp1.Monsters[0].MonsterID != 7000991 || gp1.Monsters[0].Num != 1 {
		t.Fatalf("golden pig stage 1 monsters = %+v", gp1.Monsters)
	}
	if len(tb.GoldenPigStage.All()) != 2 || tb.GoldenPigStage.Get(3) != nil {
		t.Fatalf("golden pig stage table rows = %d", len(tb.GoldenPigStage.All()))
	}
	rp1001 := tb.RechargeProduct.Get(1001)
	if rp1001 == nil || rp1001.Name != "6元充值" || rp1001.ProductType != 1 || rp1001.Money != 600 ||
		rp1001.ProductCode != "AA.sss.6" || rp1001.Describe != "A" ||
		len(rp1001.Rewards) != 2 || rp1001.Rewards[0].Item != 1 || rp1001.Rewards[0].Num != 500 ||
		rp1001.Rewards[1].Item != 2 || rp1001.Rewards[1].Num != 120 ||
		len(rp1001.FirstRewards) != 2 || rp1001.FirstRewards[1].Num != 200 ||
		rp1001.Noble.Item != 7 || rp1001.Noble.Num != 60 {
		t.Fatalf("recharge product 1001 = %+v", rp1001)
	}
	rp11001 := tb.RechargeProduct.Get(11001)
	if rp11001 == nil || rp11001.ProductType != 11 || len(rp11001.Rewards) != 0 || rp11001.Noble.Item != 0 {
		t.Fatalf("recharge product 11001 = %+v", rp11001)
	}
	if rows, ok := tb.RechargeProduct.InProductType(8); !ok || len(rows) != 1 || rows[0].ID != 8001 {
		t.Fatalf("recharge product type 8 = %+v ok=%v", rows, ok)
	}
	if _, ok := tb.RechargeProduct.InProductType(99); ok || len(tb.RechargeProduct.All()) != 3 {
		t.Fatalf("recharge product table rows = %d", len(tb.RechargeProduct.All()))
	}
	fr1, ok := tb.FirstRecharge.GetInRechargeIDDayIndex(10001, 1)
	if !ok || fr1.ID != 1 || fr1.RechargeID != 10001 || fr1.Day != 1 ||
		len(fr1.Reward) != 2 || fr1.Reward[0].Item != 1040002 || fr1.Reward[0].Num != 50 ||
		fr1.Reward[1].Item != 1 || fr1.Reward[1].Num != 300 {
		t.Fatalf("first recharge 10001 day 1 = %+v ok=%v", fr1, ok)
	}
	if fr2 := tb.FirstRecharge.FindInRechargeIDDayIndex(10001, 2); fr2 == nil || fr2.Reward[0].Item != 2 || fr2.Reward[0].Num != 60 {
		t.Fatalf("first recharge 10001 day 2 = %+v", fr2)
	}
	if _, ok := tb.FirstRecharge.GetInRechargeIDDayIndex(10001, 3); ok {
		t.Fatalf("first recharge 10001 day 3 should be missing")
	}
	if _, ok := tb.FirstRecharge.GetInRechargeIDDayIndex(99999, 1); ok || len(tb.FirstRecharge.All()) != 3 {
		t.Fatalf("first recharge table rows = %d", len(tb.FirstRecharge.All()))
	}
	dr, ok := tb.DayRecharge.GetInProductIDIndex(4002)
	if !ok || dr.ID != 2 || dr.Round != 1 || dr.ProductID != 4002 {
		t.Fatalf("day recharge 4002 = %+v ok=%v", dr, ok)
	}
	if _, ok := tb.DayRecharge.GetInProductIDIndex(9999); ok {
		t.Fatalf("day recharge 9999 should be missing")
	}
	if rows, ok := tb.DayRecharge.GetInRoundCollector(1); !ok || len(rows) != 2 || rows[0].ProductID != 4001 || rows[1].ProductID != 4002 {
		t.Fatalf("day recharge round 1 = %+v ok=%v", rows, ok)
	}
	if rows := tb.DayRecharge.FindInRoundCollector(2); len(rows) != 1 || rows[0].ProductID != 4003 {
		t.Fatalf("day recharge round 2 = %+v", rows)
	}
	if rows := tb.DayRecharge.FindInRoundCollector(3); rows != nil || len(tb.DayRecharge.All()) != 3 {
		t.Fatalf("day recharge round 3 = %+v rows=%d", rows, len(tb.DayRecharge.All()))
	}
	hp3, ok := tb.HeroPrizedraw.GetInQualityIndex(3)
	if !ok || hp3.Weight != 80 || len(hp3.Fragment) != 2 || hp3.Fragment[0] != 26 || hp3.Fragment[1] != 33 ||
		hp3.Points != 5 || hp3.GottaNum != 100 || hp3.UpStageNum != 10 {
		t.Fatalf("hero prizedraw 3 = %+v ok=%v", hp3, ok)
	}
	if hp := tb.HeroPrizedraw.FindInQualityIndex(4); hp == nil || hp.Weight != 40 || hp.UpStageNum != 15 {
		t.Fatalf("hero prizedraw 4 = %+v", hp)
	}
	if _, ok := tb.HeroPrizedraw.GetInQualityIndex(2); ok || len(tb.HeroPrizedraw.All()) != 3 {
		t.Fatalf("hero prizedraw rows = %d", len(tb.HeroPrizedraw.All()))
	}
	rows1, ok := tb.DrawRate.GetInDrawTypeCollector(1)
	if !ok || len(rows1) != 2 || rows1[0].ID != 1001 || rows1[0].Group != 1 || rows1[0].DrawID != 1040001 ||
		rows1[0].Weight != 20 || rows1[0].DrawMayme != 30 || rows1[0].DrawMust != 80 || rows1[0].MarqueeID != 1 ||
		rows1[0].DrawNumMax != 10 || rows1[1].ID != 1002 || rows1[1].DrawID != 1020001 {
		t.Fatalf("draw rate type 1 = %+v ok=%v", rows1, ok)
	}
	if rows2 := tb.DrawRate.FindInDrawTypeCollector(2); len(rows2) != 1 || rows2[0].ID != 2001 {
		t.Fatalf("draw rate type 2 = %+v", rows2)
	}
	if rows := tb.DrawRate.FindInDrawTypeCollector(9); rows != nil || len(tb.DrawRate.All()) != 3 {
		t.Fatalf("draw rate type 9 = %+v rows=%d", rows, len(tb.DrawRate.All()))
	}
	hrs0, ok := tb.HeroRecruitSpecial.GetInIDIndex(0)
	if !ok || len(hrs0.HeroPool) != 2 || hrs0.HeroPool[0].Key != 1040001 || hrs0.HeroPool[0].Value != 0 ||
		hrs0.HeroPool[1].Key != 1020001 || hrs0.HeroPool[1].Value != 10000 {
		t.Fatalf("hero recruit special 0 = %+v ok=%v", hrs0, ok)
	}
	if hrs := tb.HeroRecruitSpecial.FindInIDIndex(2); hrs == nil || len(hrs.HeroPool) != 2 || hrs.HeroPool[1].Value != 10000 {
		t.Fatalf("hero recruit special 2 = %+v", hrs)
	}
	if _, ok := tb.HeroRecruitSpecial.GetInIDIndex(1); ok || len(tb.HeroRecruitSpecial.All()) != 2 {
		t.Fatalf("hero recruit special rows = %d", len(tb.HeroRecruitSpecial.All()))
	}
	th1, ok := tb.TreasureHouse.GetInTypePeriodRechargeIdIndex(10005, 1, 5501)
	if !ok || th1.ID != 1 || th1.Type != 10005 || th1.Period != 1 || th1.LimitType != 0 || th1.LimitNum != 0 ||
		len(th1.Condition) != 1 || th1.Condition[0].Key != 2 || th1.Condition[0].Value != 1 ||
		len(th1.Reward) != 1 || th1.Reward[0].Item != 2 || th1.Reward[0].Num != 30 {
		t.Fatalf("treasure house 5501 = %+v ok=%v", th1, ok)
	}
	if th := tb.TreasureHouse.FindInTypePeriodRechargeIdIndex(10007, 1, 5601); th == nil || th.LimitType != 2 || th.LimitNum != 2 || len(th.Condition) != 2 || th.Condition[1].Key != 4 || th.Condition[1].Value != 2 || len(th.Reward) != 0 {
		t.Fatalf("treasure house 5601 = %+v", th)
	}
	if _, ok := tb.TreasureHouse.GetInTypePeriodRechargeIdIndex(10007, 1, 9999); ok {
		t.Fatalf("treasure house 9999 should be missing")
	}
	rw, ok := tb.TreasureHouse.GetInTypePeriodRewardIdIndex(10007, 1, 1)
	if !ok || rw.ID != 2 || rw.LimitType != 1 || rw.LimitNum != 1 || len(rw.Reward) != 2 || rw.Reward[0].Item != 2 || rw.Reward[0].Num != 10 || rw.Reward[1].Item != 1 || rw.Reward[1].Num != 50 {
		t.Fatalf("treasure house reward 1 = %+v ok=%v", rw, ok)
	}
	if rw, ok := tb.TreasureHouse.GetInTypePeriodRewardIdIndex(10009, 2, 0); !ok || rw.ID != 4 || rw.LimitType != 1 || rw.LimitNum != 2 || len(rw.Reward) != 1 || rw.Reward[0].Item != 1 || rw.Reward[0].Num != 5 {
		t.Fatalf("treasure house 10009/2 reward 0 = %+v ok=%v", rw, ok)
	}
	if rows := tb.TreasureHouse.FindInTypePeriodCollector(10007, 1); len(rows) != 2 || rows[0].ID != 2 || rows[1].ID != 3 {
		t.Fatalf("treasure house collector 10007/1 = %+v", rows)
	}
	if rows := tb.TreasureHouse.FindInTypePeriodCollector(10005, 2); rows != nil || len(tb.TreasureHouse.All()) != 4 {
		t.Fatalf("treasure house collector 10005/2 = %+v rows=%d", rows, len(tb.TreasureHouse.All()))
	}
	rr1, ok := tb.RankReward.GetInTypeRewardIdIndex(2, 1)
	if !ok || rr1.ID != 1 || rr1.Type != 2 || rr1.RewardID != 1 || rr1.Condition != 20000 || len(rr1.Reward) != 1 || rr1.Reward[0].Item != 2 || rr1.Reward[0].Num != 20 || rr1.Tex != "首位战力20000" {
		t.Fatalf("rank reward 2/1 = %+v ok=%v", rr1, ok)
	}
	if rr2 := tb.RankReward.FindInTypeRewardIdIndex(2, 2); rr2 == nil || rr2.Condition != 40000 || len(rr2.Reward) != 2 || rr2.Reward[1].Item != 1 || rr2.Reward[1].Num != 100 {
		t.Fatalf("rank reward 2/2 = %+v", rr2)
	}
	if _, ok := tb.RankReward.GetInTypeRewardIdIndex(2, 9); ok {
		t.Fatalf("rank reward 2/9 should be missing")
	}
	if rows := tb.RankReward.FindInTypeCollector(2); len(rows) != 2 || rows[0].ID != 1 || rows[1].ID != 2 {
		t.Fatalf("rank reward collector type 2 = %+v", rows)
	}
	if rows := tb.RankReward.FindInTypeCollector(9); rows != nil || len(tb.RankReward.All()) != 3 {
		t.Fatalf("rank reward collector type 9 = %+v rows=%d", rows, len(tb.RankReward.All()))
	}
	// Fairyland / FairylandMonster / VillageRank / DungeonBook
	if fl := tb.Fairyland.Get(1); fl == nil || len(fl.Reward) != 1 || fl.Reward[0].Item != 9 || fl.Reward[0].Num != 10 ||
		fl.GodHP != 10000 || fl.FenceHP != 100 || len(fl.FenceBuild) != 1 || fl.FenceBuild[0].Item != 4 || fl.FenceBuild[0].Num != 100 ||
		len(fl.RandomReward) != 2 || fl.RandomReward[0] != 2017 || fl.RandomReward[1] != 2022 || len(fl.ShowRewrad) != 2 {
		t.Fatalf("fairyland 1 = %+v", fl)
	}
	if fl := tb.Fairyland.Get(99); fl != nil || len(tb.Fairyland.All()) != 2 {
		t.Fatalf("fairyland 99 = %+v rows=%d", fl, len(tb.Fairyland.All()))
	}
	if fm := tb.FairylandMonster.FindInDifficultyWaveIndex(1, 2); fm == nil || fm.ID != 2 || len(fm.Monsters) != 1 || fm.Monsters[0].MonsterID != 7000992 || fm.RefreshType != 0 {
		t.Fatalf("fairyland monster 1/2 = %+v", fm)
	}
	if fm := tb.FairylandMonster.FindInDifficultyWaveIndex(2, 1); fm != nil {
		t.Fatalf("fairyland monster 2/1 = %+v", fm)
	}
	if rows := tb.FairylandMonster.FindInDifficultyCollector(1); len(rows) != 2 || rows[0].Wave != 1 || rows[1].Wave != 2 {
		t.Fatalf("fairyland monster collector 1 = %+v", rows)
	}
	if rows := tb.FairylandMonster.FindInDifficultyCollector(9); rows != nil || len(tb.FairylandMonster.All()) != 3 {
		t.Fatalf("fairyland monster collector 9 = %+v rows=%d", rows, len(tb.FairylandMonster.All()))
	}
	if r := tb.VillageRank.GetRankReward(1); len(r) != 3 || r[0].Item != 2 || r[0].Num != 600 || r[1].Item != 2000003 || r[1].Num != 30 || r[2].Item != 1 || r[2].Num != 3000 {
		t.Fatalf("village rank reward 1 = %+v", r)
	}
	if r := tb.VillageRank.GetRankReward(10); len(r) != 1 || r[0].Item != 2000003 || r[0].Num != 20 {
		t.Fatalf("village rank reward 10 = %+v", r)
	}
	if r := tb.VillageRank.GetRankReward(2); len(r) != 1 || r[0].Num != 20 {
		t.Fatalf("village rank reward 2 = %+v", r)
	}
	if r := tb.VillageRank.GetRankReward(100); len(r) != 2 || r[0].Item != 2000003 || r[0].Num != 5 || r[1].Item != 1 || r[1].Num != 500 {
		t.Fatalf("village rank reward 100 = %+v", r)
	}
	if rows := tb.DungeonBook.All(); len(rows) != 2 || rows[0].ID != 1 || rows[0].SkillID != 1 || rows[0].Weight != 2500 || rows[1].ID != 2 {
		t.Fatalf("dungeon book = %+v", rows)
	}
}

func TestParseMapData(t *testing.T) {
	raw := []byte(`{"monster_point":[{"id":"7000001","x":"1283.23","y":"2585.43","fog_area":"1","max_num":"2"}],
		"resource_point":[{"id":"4000003","name":"resource_point","x":1163.8,"y":"1842.2","max_num":"1","fog_area":"1"}],
		"map_monster_point":[{"id":"5","x":"1.5","y":"2.5"}]}`)
	m, err := ParseMapData(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.MonsterPoints) != 1 || m.MonsterPoints[0].ID != 7000001 || m.MonsterPoints[0].MaxNum != 2 || m.MonsterPoints[0].FogArea != 1 ||
		m.MonsterPoints[0].X != 1283.23 || m.MonsterPoints[0].Y != 2585.43 {
		t.Fatalf("monster points = %+v", m.MonsterPoints)
	}
	if len(m.ResourcePoints) != 1 || m.ResourcePoints[0].ID != 4000003 || m.ResourcePoints[0].X != 1163.8 || m.ResourcePoints[0].MaxNum != 1 {
		t.Fatalf("resource points = %+v", m.ResourcePoints)
	}
	if len(m.MapMonsterPts) != 1 || m.MapMonsterPts[0].X != 1.5 {
		t.Fatalf("map monster points = %+v", m.MapMonsterPts)
	}
	if m2, err := ParseMapData([]byte(`{}`)); err != nil || m2 == nil {
		t.Fatalf("empty map data: %v", err)
	}
}

func TestLoadTableStopsAtFooter(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "X测试_Test.csv")
	content := "\"#name Test\"\n\"id\",\"a\"\n\"int\",\"int\"\n\"*\",\"*\"\n\"序号\",\"值\"\n\"1\",\"2\"\n\"说明\",\"结束\"\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tb, err := LoadTable(p)
	if err != nil {
		t.Fatal(err)
	}
	if tb.Name != "Test" || tb.Len() != 1 || tb.Rows[0].Int("a") != 2 {
		t.Fatalf("unexpected table: name=%q len=%d", tb.Name, tb.Len())
	}
}
