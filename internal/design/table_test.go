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
			"\"6\",\"final_skill_factor\",\"int[]\",\"1#1\"\n")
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
