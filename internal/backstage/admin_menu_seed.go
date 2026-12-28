package backstage

import (
	"context"
	"database/sql"
	"time"
)

// Menu definitions mirror the Java @SystemPage/@ModulePage/@FunctionPage
// annotations on BaseMenuController (gaming-backstage) and MenuController
// (x1-backstage). MenuService.menuGenerate() syncs them into the menu tables
// at startup.
type systemMenuDef struct {
	ID        int64
	Title     string
	Sort      int64
	RouteName string
	Component string
}

type moduleMenuDef struct {
	ID        int64
	SystemID  int64
	Title     string
	Sort      int64
	RouteName string
	Component string
}

type functionMenuDef struct {
	ModuleID  int64
	Title     string
	Sort      int64
	RouteName string
	AuthClazz string
}

var systemMenuDefs = []systemMenuDef{
	{1, "系统设置", 1, "systemSettings", "Layout"},
	{2, "游戏管理", 2, "gameSettings", "Layout"},
}

var moduleMenuDefs = []moduleMenuDef{
	{1, 1, "菜单设置", 1, "menuSettings", "layout/secondaryLayout"},
	{2, 1, "用户设置", 2, "userSettings", "layout/secondaryLayout"},
	{3, 1, "接口说明", 3, "apiSettings", "layout/secondaryLayout"},
	{10001, 2, "服务器管理", 0, "serverSettings", "layout/secondaryLayout"},
	{10002, 2, "玩家管理", 0, "loginSettings", "layout/secondaryLayout"},
	{10003, 2, "游戏统计数据", 0, "censusSettings", "layout/secondaryLayout"},
	{10004, 2, "邮件相关", 0, "mailSettings", "layout/secondaryLayout"},
	{10005, 2, "玩家流水查询", 0, "logSettings", "layout/secondaryLayout"},
	{10006, 2, "特殊操作", 0, "fixSettings", "layout/secondaryLayout"},
	{10007, 2, "充值相关", 0, "rechargeSettings", "layout/secondaryLayout"},
}

var functionMenuDefs = []functionMenuDef{
	{10001, "平台管理", 1, "gamePlatform", "GamePlatformController"},
	{10001, "渠道管理", 2, "gameChannel", "GameChannelController"},
	{10001, "服务器管理", 3, "gameServer", "GameServerController"},
	{10001, "渠道与服务器关系", 4, "gameChannelServer", "GameChannelServerController"},
	{10001, "渠道大区管理", 5, "gameRegion", "GameRegionController"},
	{10001, "开服管理", 6, "serverOpen", "ServerOpenController"},
	{10001, "渠道权限管理", 7, "userChannel", "UserChannelController"},
	{10001, "游戏公告管理", 8, "bulletin", "BulletinController"},
	{10001, "服务器维护管理", 9, "gameServerMaintain", "GameServerMaintainController"},
	{10001, "客户端版本管理", 10, "clientVersion", "ClientVersionController"},
	{10002, "玩家信息管理", 1, "player", "PlayerController"},
	{10002, "白名单管理", 2, "whiteList", "WhiteListController"},
	{10002, "金手指名单", 3, "godFinger", "GodFingerController"},
	{10002, "封禁账号", 4, "forbidList", "ForbidListController"},
	{10003, "注册分时", 1, "playerTimeLog", "PlayerTimeLogController"},
	{10003, "在线人数", 2, "playerOnlineLog", "PlayerOnlineLogController"},
	{10003, "在线时长占比", 3, "playerScatterLog", "PlayerScatterLogController"},
	{10003, "玩家留存", 4, "playerRemain", "PlayerRemainController"},
	{10003, "付费留存", 5, "playerPayRemain", "PlayerPayRemainController"},
	{10003, "付费LTV", 6, "playerLTV", "PlayerLTVController"},
	{10003, "游戏汇总", 7, "serverResume", "ServerResumeController"},
	{10003, "货币消费统计", 8, "consume", "ConsumeController"},
	{10003, "登录数据打点", 9, "loginDotData", "LoginDotDataController"},
	{10003, "任务数据打点", 10, "taskDotData", "TaskDotDataController"},
	{10003, "引导数据打点", 11, "guideDotData", "GuideDotDataController"},
	{10003, "招募数据打点", 11, "recruitDotData", "RecruitDotDataController"},
	{10003, "招募刷新数据打点", 12, "recruitRefreshDotData", "RecruitRefreshDotDataController"},
	{10003, "BOSS击杀数据打点", 13, "bossDotData", "BossDotDataController"},
	{10003, "场景区域解锁数据打点", 14, "fogDotData", "FogDotDataController"},
	{10004, "系统邮件", 1, "mailSystem", "MailSystemController"},
	{10004, "玩家邮件", 2, "playerMail", "PlayerMailController"},
	{10005, "钻石日志", 1, "diamondLogs", "GameLogController"},
	{10005, "金币日志", 2, "goldLogs", "GameLogController"},
	{10005, "道具日志", 3, "itemLogs", "GameLogController"},
	{10005, "肉日志", 4, "meatLogs", "GameLogController"},
	{10005, "木日志", 5, "woodLogs", "GameLogController"},
	{10005, "矿日志", 6, "mineLogs", "GameLogController"},
	{10005, "英雄日志", 7, "heroLogs", "GameLogController"},
	{10005, "装备日志", 8, "equipLogs", "GameLogController"},
	{10005, "角色经验日志", 9, "playerExpLogs", "GameLogController"},
	{10005, "英雄战力日志", 10, "heroFightingLogs", "GameLogController"},
	{10005, "已删邮件日志", 11, "mailLogs", "GameLogController"},
	{10005, "玩家战力日志", 12, "playerFightingLogs", "GameLogController"},
	{10006, "热更配置", 1, "fixDesign", "FixDesignController"},
	{10006, "热更代码", 2, "fixCode", "FixCodeController"},
	{10006, "流水事件", 3, "gameCause", "GameCauseController"},
	{10006, "道具配置", 4, "itemCfg", "ItemCfgController"},
	{10006, "兑换码礼包配置", 5, "giftCodeCfg", "GiftCodeCfgController"},
	{10006, "兑换码生成", 6, "giftCode", "GiftCodeController"},
	{10006, "通用兑换码日志", 7, "giftCodeShareLog", "GiftCodeShareLogController"},
	{10006, "客户端日志", 8, "clientLog", "ClientLogController"},
	{10006, "充值商品配置", 9, "rechargeProductCfg", "RechargeProductCfgController"},
	{10007, "充值回调查询", 1, "recharge", "RechargeCallbackController"},
	{10007, "充值排名", 2, "rechargeRank", "RechargeRankController"},
	{10007, "充值项目统计", 3, "rechargeProductCount", "RechargeProductCountController"},
	{10007, "虚拟充值（内部充值）", 4, "rechargeVirtual", "RechargeVirtualController"},
	{1, "系统菜单", 1, "systemMenu", "SystemMenuController"},
	{1, "模块菜单", 2, "moduleMenu", "ModuleMenuController"},
	{1, "功能菜单", 3, "functionMenu", "FunctionMenuController"},
	{2, "用户管理", 1, "user", "UserController"},
	{2, "用户权限管理", 2, "userFunction", "UserFunctionController"},
	{2, "用户操作日志", 3, "userLog", "UserLogController"},
	{3, "接口说明", 1, "apidoc", "ApiDocController"},
	{3, "空白主页", 1, "home", "ApiDocController"},
}

// SyncMenus reproduces MenuService.menuGenerate(): inserts missing menus and
// updates fields that differ (title/route/component/authClazz/moduleId/sort).
func (s *Server) SyncMenus(ctx context.Context) error {
	now := time.Now().Truncate(time.Second)

	systems, err := listSystemMenus(ctx, s.store.db)
	if err != nil {
		return err
	}
	sysByID := make(map[int64]*dbSystemMenu, len(systems))
	for _, m := range systems {
		sysByID[m.ID] = m
	}
	for _, def := range systemMenuDefs {
		routePath := "/" + def.RouteName
		cur := sysByID[def.ID]
		if cur == nil {
			if _, err := s.store.db.ExecContext(ctx, `INSERT INTO menu1_system (insert_time, update_time, id, title, sort, icon, route_name, route_path, component) VALUES (?,?,?,?,?,'',?,?,?)`,
				now, now, def.ID, def.Title, def.Sort, def.RouteName, routePath, def.Component); err != nil {
				return err
			}
			continue
		}
		if cur.Title != def.Title || cur.RouteName != def.RouteName || cur.RoutePath != routePath || cur.Component != def.Component {
			if _, err := s.store.db.ExecContext(ctx, `UPDATE menu1_system SET title=?, route_name=?, route_path=?, component=?, update_time=? WHERE id=?`,
				def.Title, def.RouteName, routePath, def.Component, now, def.ID); err != nil {
				return err
			}
		}
	}

	modules, err := listModuleMenus(ctx, s.store.db)
	if err != nil {
		return err
	}
	modByID := make(map[int64]*dbModuleMenu, len(modules))
	for _, m := range modules {
		modByID[m.ID] = m
	}
	for _, def := range moduleMenuDefs {
		cur := modByID[def.ID]
		if cur == nil {
			if _, err := s.store.db.ExecContext(ctx, `INSERT INTO menu2_module (insert_time, update_time, id, system_id, title, sort, icon, route_name, route_path, component) VALUES (?,?,?,?,?,?,'',?,?,?)`,
				now, now, def.ID, def.SystemID, def.Title, def.Sort, def.RouteName, def.RouteName, def.Component); err != nil {
				return err
			}
			continue
		}
		if cur.SystemID != def.SystemID || cur.Title != def.Title || cur.RouteName != def.RouteName || cur.RoutePath != def.RouteName || cur.Component != def.Component {
			if _, err := s.store.db.ExecContext(ctx, `UPDATE menu2_module SET system_id=?, title=?, route_name=?, route_path=?, component=?, update_time=? WHERE id=?`,
				def.SystemID, def.Title, def.RouteName, def.RouteName, def.Component, now, def.ID); err != nil {
				return err
			}
		}
	}

	funcs, err := listFunctionMenus(ctx, s.store.db)
	if err != nil {
		return err
	}
	funcByTitle := make(map[string]*dbFunctionMenu, len(funcs))
	for _, m := range funcs {
		funcByTitle[m.Title] = m
	}
	for _, def := range functionMenuDefs {
		cur := funcByTitle[def.Title]
		if cur == nil {
			if _, err := s.store.db.ExecContext(ctx, `INSERT INTO menu3_function (insert_time, update_time, module_id, title, sort, icon, route_name, route_path, auth_clazz) VALUES (?,?,?,?,?,'',?,?,?)`,
				now, now, def.ModuleID, def.Title, def.Sort, def.RouteName, def.RouteName, def.AuthClazz); err != nil {
				return err
			}
			continue
		}
		if cur.ModuleID != def.ModuleID || cur.Sort != def.Sort || cur.RouteName != def.RouteName || cur.RoutePath != def.RouteName || cur.AuthClazz != def.AuthClazz {
			if _, err := s.store.db.ExecContext(ctx, `UPDATE menu3_function SET module_id=?, title=?, route_path=?, route_name=?, auth_clazz=?, sort=?, update_time=? WHERE id=?`,
				def.ModuleID, def.Title, def.RouteName, def.RouteName, def.AuthClazz, def.Sort, now, cur.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

var _ = sql.ErrNoRows
