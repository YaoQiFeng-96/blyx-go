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
