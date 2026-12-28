# 架构与协议说明

## 1. 连接与协议

客户端（Cocos Creator 2.4.12 web 构建）通过 WebSocket 连接游戏服（默认端口 10004；Go 本地开发配置用 10014）。

- 每个 WebSocket **二进制帧** = 一个序列化的 `pb.MessageWrapper`：

```proto
message MessageWrapper {
    int32 id = 1;        // 请求序号，服务端响应原样回传；服务端主动推送为 0
    int32 proto_id = 2;  // 协议号
    bytes data = 3;      // 具体消息（Proto3 序列化）
}
```

- **协议号**：每个消息内部声明 `enum Proto { UNKNOWN = 0; ID = 200001; }`，Java 侧用 `XxxMessage.Proto.ID.getNumber()`；Go 侧 `internal/pbmap` 直接从 protobuf descriptor 读取同一个嵌套枚举，因此新增/修改 proto 只要重新 `make proto`，无需另外维护映射表。
- 请求/响应通常共用同一个 `proto_id`（如 `LoginRequest` 与 `LoginResponse` 都是 200001）。Go 侧 handler 按**请求消息类型**注册（`reg.Register(&pb.LoginRequest{}, ...)`），响应使用请求的 `proto_id` 和 `id` 回写。
- 错误：handler 返回 `*bizerr.Error`（或任意 error）时，网关推送 `TipsMessage{proto_id=100001, id=请求 id, code, params, dev_tips}`，对应 Java `TipsHelper.onException`；`dev_tips` 由 `YLanguageTips_LanguageTips`（按 `game.language` 取 `cn`/`en` 列）解析，`bizerr.WithText` 的自定义诊断文案优先保留。

### 设计表（CSV）加载

`deploy/config/server-csv/<前缀>_<Name>.csv` 的布局：row0 `#name/#unique id/#index...`、row1 列名（首列 `id`，`Equip.csv` 为 `equipId`，`LoadTable` 同样兼容）、row2 类型、row3 `*`/`S`、row4 中文说明、row5 起为数据。Go 侧 `internal/design.LoadTable` 按列名取值（不依赖列序），`Tables` 在启动时加载：

| 表 | 用途 |
|---|---|
| `3常量表_BattleConst` | 常量：`hero_on_create`、`mainline_box_time`、`troop_init_num`、`hero_init_attr`、`equip_attr_numbr`… |
| `G功能开启表_FunctionOpen` | 功能开启条件（`openCondition` keyv[]：1 等级 / 2 主线开启(废弃) / 3 训练营 / 4 开服天数 / 5 副本 / 6 主线任务） |
| `J家园产出池等级表_HomeProducePool` | 产出池 `maxStore/produceGap/produce` |
| `J家园仓库容量表_HomeStoreHouse` | 仓库容量（肉/木/矿） |
| `X引导配置表_Guide` | 引导步骤校验（group + subId） |
| `Z主线场景任务表_MainlineTask` | 主线任务（首个 `preTask=0` 为当前任务，其余进 `parallelTasks`） |
| `Z主线场景表_MainlineScene` | 主线场景（首行 id 为首个主线场景） |
| `Y英雄类型表_HeroType` | 英雄类型列表 |
| `1道具表_Item` | 道具/资源定义（`kind` 决定 Storer：1 金币…7 VIP、100 英雄、200 道具、300 装备…） |
| `Y英雄等级表_HeroLevel` | 英雄各等级属性/技能/全局属性（团队属性） |
| `2技能表_SkillLevel` | 技能等级属性（`nailAttr`）与战力 |
| `Y英雄觉醒表_HeroAwaken` | 英雄觉醒等级属性 |
| `M名字随机_NameRandom` | 随机昵称（失败回退内置字库） |
| `C场景区域表_SceneZone` | 场景区域（`mapData` 对应 map-server JSON） |
| `Z主线野外迷雾表_SceneFog` / `Z主线野外传送点表_SceneTeleport` / `Z主线野外NPC表_SceneNpc` | 主线迷雾/传送点/NPC 解锁消耗与奖励 |
| `S收割资源类型表_Harvest` | 主线收割物刷新与产出 |
| `C场景宝箱配置表_MainlineTreasureBox` | 宝箱（type 1 BOSS / 2 地图时间宝箱）随机组 |
| `D掉落表_ItemRandomPack` | 随机掉落组（`randomPackRow` + `randomPackItem` 1..10000 概率） |
| `G怪物表_Monster` | 怪物属性/刷新/掉落/固定产出 |
| `L离线收益表_OfflineBenefits` / `J角色经验获取限制_ExpLimit` | 离线挂机收益与经验衰减 |
| `J角色等级表_PlayerLevel` | 角色升级经验 |
| `Z装备表_Equip` / `Z装备品质概率表_EquipRate` | 装备配置（基础属性/附加属性库/分解/套装）与鉴定品质区间权重 |
| `Z装备附加属性库_EquipattrStash` / `Z装备套装属性表_EquipSuitAttr` | 装备随机词条候选（按 stashId 分组）与套装件数属性 |
| `K快捷购买表_QuickBuying` | 快捷购买（道具 id → 每份数量 + 消耗） |
| `L礼品组_GiftGroup` | 礼品组（type+groupId 按文件顺序，等级档位、固定/随机/自选奖励；随机礼包与自动使用礼包） |
| `P1005限时礼包_XianShiLiBao` | 限时礼包（type 触发类型 0..12、vipLevel、condition、diffReward、countdown 分钟） |
| `D兑换码礼包表_GiftCode` | 兑换码礼包（name/startTime/endTime 原始日期字符串、rewards） |
| `YLanguageTips_LanguageTips` | Tips 文案多语言（按 langId 索引，cn/en 两列） |
| `D登录豪礼表_LoginGift` / `Q签到表_SignGift` / `VIP配置表_Vip` | 登录豪礼天数奖励（单 reward + bigGift）、签到天数奖励、VIP 升级所需经验/特权/礼包/现价 |
| `Y邮件表_Mail` | 邮件模板（过期天数 `ExpirDay`、标题/内容参数格式 `SHOW`/`PLAYER`/`ITEM`、模板标题/内容） |
| `R日常周常任务表_DailyWeeklyTask` | 日常/周常任务（`type` 1 日常 / 2 周常；`taskType` + `taskParams int[]` + `taskTargetNum`；`rewardPoints` 活跃度） |
| `R日常周常活跃宝箱_DailyWeeklyGiftBox` | 活跃宝箱（`type` 1 日常 / 2 周常；`rewardNum` 第几个宝箱、`points` 所需活跃度、`rewards`） |
| `C成就任务表_AchievementTask` | 成就任务（id/preTask/taskType/taskParams/taskTargetNum/rewards；索引 preTask（文件顺序后者覆盖）与按 taskType 分组） |
| `C成就点数奖励表_AchievementPoints` | 成就点数奖励（id/needPoint/rewards） |
| `S商店类型_ShopType` | 商店类型（首列 `shopId`/shopName/resetType 1 每日 2 每周 3 每月 4 每 3 天 5 开服每 7 天 其它远期；`Get(shopId)`） |
| `D兑换商店_ExchangeShop` | 兑换商品（id/shopId/round/productId/product 单 reward/condition 单 keyv（空 → 0#0）/limitType/limit/cost 单 cost/freeTimes/advertising/closeDay；索引 shopId/round/productId 与 shopId/round 收集器） |
| `P普通特权表_PrivilegeNormal` | 普通特权（id/rechargeId/days/active/rechargeRewards/dailyRewards/chooseRewards/itemBg/itemlistBg；索引 id 与 rechargeId） |
| `Z战斗类型表_BattleType` | 战斗类型（id/name/mapData/battleTime/sumKill/canAuto/freeTicket `item#num`/defaultScene；`Get(id)`，6 为黄金猪） |
| `H黄金猪挑战难度表_GoldenPigStage` | 黄金猪挑战难度（id/reward `item#num|..`/monsters `pos#monsterId#num|..`/refreshType/sceneId；`All`/`Get`） |
| `C充值商品表_RechargeProduct` | 充值商品（id/name/productType 1..14/productParam/money/productCode/rewards[]/firstRewards[]/noble 单奖励/describe；`Get`/`All`/`InProductType`/`FindInProductType`） |
| `M敏感词库表统计_SensitiveWords` | 敏感词库（id/word；`NewService` 启动时按 `SensitiveUtil` 语义加载为 首字→后缀列表（按长度降序），文件缺失/读取失败时降级为空词库并告警） |
| `VIP特权表_PrivilegeBoost` / `VIP特权加成类型表_PrivilegeBoostType` | 特权配置（首列 `type`：名称 + privilege keyv[]）与特权加成类型（首列 `type` + path 产出途径 int[]，空表示不限制途径） |
| `X训练营普通属性加成表_TrainingGeneralCamp` / `X训练营高级属性加成表_TrainingExpertCamp` | 训练营等级属性（按 id 累加 `levelAttr`；高级仅 type 1 行有属性，buff 为 `BattleAttr` id） |
| `T图鉴层级表_HandbookCatalog` / `T图鉴列表配置表_HandbookIdentity` | 图鉴类型/层级与元素（catalog、suit 索引、品质、升级方式） |
| `T图鉴等级表_HandbookLevel` / `T图鉴套装属性表_HandbookSuit` / `T图鉴收集进度奖励表_HandbookProcessor` | 图鉴等级属性/积分/消耗（首列 `level`）、套装属性、总览进度奖励 |
| `Y妖录_EvilCatalog` / `Y妖傀类型_EvilType` | 妖傀各阶级属性与升级消耗（identity+level）、系列/品质（首列 `identity`） |
| `Y妖傀套装_EvilSuit` / `Y妖魂_EvilSoul` | 妖傀系列套装档位属性、妖魂炼化时长/固定/权重/随机奖励 |
| `map-server/*.json` | 区域刷怪/资源点（`MapCache`） |

复合单元格用 `#` 分隔字段、`|` 分隔对象（对应 Java `X1SeparatorDesignParser`：`reward`/`cost`/`keyv`/`attr` 为 `item#num|item#num`，`int[]` 为 `1#1#1`）。

### 帧读写流程

```
client ──binary frame──▶ gorilla/websocket
   └─ readLoop: DecodeWrapper → Registry.Lookup(proto_id) → proto.Unmarshal(data, newMsg)
        └─ enqueue → per-session inbox (chan, 256)          ← 对应 PlayerContext.tell(actor)
             └─ worker goroutine: 顺序执行 handler
                  ├─ 成功后 SendResponse(req, resp)          ← 对应 wrapper.id 回传
                  ├─ AfterResponse 队列依次 SendPush(msg)    ← 对应 PlayerContext.write(...)
                  └─ 失败 → TipsMessage 推送
```

- `NettyHandler.channelRead` → `gateway.readLoop`
- `PlayerActor`（Akka actor，串行处理消息）→ 每会话一个 `worker` goroutine + 有界 inbox channel
- `NettyHandler.channelInactive / exceptionCaught / IdleStateEvent` → `readLoop` 退出 / 读超时，统一走 `endSession`
- `PlayerContext.write` → `session.Session.Send / SendPush / SendResponse`
- `PlayerContextManager` 在线表 → `gateway.Server.online`（`playerID → *session.Session`）

### 登出类型（`LogoutType`，与 Java 一致）

1 异地登录、2 闲时过长、3 连接异常、4 玩家登出、5 连接断开、6 账号封禁、7 后台强制下线、8 服务器维护。
每个连接结束时 `endSession` 只执行一次：确定登出类型 → 发 `LogoutMessage{type}`（如由 `RequestLogout` 触发）→ 关闭连接 → 回调 `onLogout` 更新数据库（`online`、`last_logout_time`、`daily_online`）。

## 2. 登录流程（M1 已实现）

```
客户端                         Go 游戏服                              MySQL
  │ LoginRequest(200001)          │                                     │
  ├──────────────────────────────▶│ 1. server_id 校验 / openId 非空       │
  │                               │ 2. server_info: 维护中/未开服→MAINTAIN │──▶ server_info
  │                               │ 3. forbid_list 黑名单                 │──▶ forbid_list
  │                               │ 4. 查 player(open_id, server_id)      │──▶ player
  │                               │    不存在 → 随机昵称 + 生成 ID + INSERT│◀──
  │                               │    存在   → 封号检查 + 更新登录信息      │
  │                               │ 5. BindPlayer: 旧连接发 LogoutMessage(1)│
  │◀──────────────────────────────┤ 6. LoginResponse(200001, 同 wrapper id)│
  │◀──────────────────────────────┤ 7. PlayerPushEndMessage(200008)       │
  │ HeartBeatRequest(200005)      │                                       │
  ├──────────────────────────────▶│ ...                                   │
```

- 玩家 ID：`idBase = platformid*10000 + serverId`，`id = (idBase << 25) + seq`（Java `Player.idGenerator()`，`seq` 从 1 起；Go 版以 `MAX(id)+1` 实现，同一库同一时间只允许一个服写）。
- 创号字段默认值对齐 Java `Player` + `PlayerHandler.login`：`level=1`、`sex=0`、`head=""`、`online=true`、`last_login_time=now`、`last_logout_time=now`、`forbid_end_time=now`、`daily_time=now`。
- 昵称：读 `csv.file.path` 下 `M名字随机_NameRandom.csv`（`SexTypeCollector`，`type=1` 姓 + `type=2` 名），重名时加 5 位随机数；CSV 加载失败时回退内置字库。
- `easyLogin(200013)`：仅允许已存在玩家，否则 `PLAYER_NOT_EXIST`。
- `changeName(200006)`：非空、重名校验（对齐 Java `hasNick`），首次免费；敏感词与非首次消耗待后续模块。
- `open_day`：按 `TimeSetting.daysFromTimeToNow`（每日 5 点切日）计算。

## 3. 包结构

| 包 | 职责 | 对应 Java |
|---|---|---|
| `internal/config` | 读取 properties + `database.db`（JSON lines），解析 DSN | `ApplicationSettings`、`DatabaseLifecycle` |
| `internal/logx` | slog 文本日志 | log4j2 |
| `internal/pbmap` | 消息 → `proto_id`（读 descriptor 嵌套 `Proto.ID`） | `XxxMessage.Proto.ID.getNumber()` |
| `internal/protocol` | `MessageWrapper` 编解码、`Request` | `MessageWrapper`、`ProtocolMessage` |
| `internal/session` | 单连接会话与身份字段 | `PlayerContext` |
| `internal/handler` | handler 注册表、`Context`、`Runtime` 接口 | `@PlayerCmd`、`PlayerCmdRegister`、`PlayerHandler` |
| `internal/game` | 玩家业务服务 | `PlayerService`、`PlayerHandler` 业务部分 |
| `internal/bizerr` | 业务错误 + TipsCode | `BusinessException`、`Asserts`、`TipsCode` |
| `internal/gateway` | WebSocket 网关、会话管理、分发 | `NettyLifecycle`、`NettyHandler`、`PlayerActor`、`PlayerContextManager` |
| `internal/store` | MySQL 表访问（显式 SQL） | `gaming-db` DAO/Entity |
| `internal/design` | CSV 设计表加载 | `x1-design` `*Cache` |
| `gen/pb` | protoc-gen-go 产物（单一 package `pb`） | `x1-protobuf` |
| `internal/gameapi` | 游戏服内嵌 HTTP API（充值回调/虚拟充值/商品配置更新，`server.port`） | 内嵌 Tomcat `RechargeApi`/`RechargeProductCfgApi` |
| `cmd/gameserver` | 启动入口 | `X1GameServer` |
| `cmd/testclient` | 协议冒烟工具 | — |

## 4. 数据层约定

- 沿用现有表，不自动建表；日期时间列可空（`sql.NullTime`），布尔列是 `char(5)` 的 `"true"/"false"`（与 Java `gaming-db` 存储一致），由 `store` 包统一转换。
- 插入/更新时维护 `insert_time`/`update_time`（Java ORM 的隐式行为）。
- 并发：同一玩家的写操作用 `game.Service.lockPlayer(playerID)` 串行；创号用 `createMu` + 唯一索引 `openid_serverid` 冲突重试。

## 5. 模块接入方式（M3-A 起）

1. 在 `internal/game/<module>.go` 写 service（读 `internal/design` 配置 + `internal/store` DAO）。
2. 在 `internal/handler/module.go` 的 `RegisterModules` 写 handler：`r.Register(&pb.XxxRequest{}, needLogin, fn)`；返回响应消息，需要紧跟响应后的推送用 `ctx.AfterResponse(...)`。
3. 登录推送：在 `NewService` → `registerModulePushes()` 中 `RegisterPush(PriorityBase|PriorityDetail, order, name, fn)`，fn 返回该模块的消息；`handleLogin` 在响应后依次推 BASE 消息 + `PlayerPushEndMessage`，`PlayerMoreInfoRequest(200010)` 推 DETAIL 消息 + `PlayerMoreInfoEndMessage(200011)`。单个模块出错只记日志跳过（对齐 Java 每 handler try/catch）。
4. 模块行数据（`formation`/`home`/`open_function`/`mainline_player`/`mainline_scene`）按 Java `createWhenNull` 语义懒建行；JSON 列（`positions`、`producers`、`building_opening`、`function_ids`、`guides`、`task`、`parallel_tasks`、opening 等）字段名与 Java 实体一致，未修改的列原样写回。
5. 创号事件：`createPlayer` 成功后调用 `onPlayerCreate`（Java `PlayerCreateEvent`：先 `createPlayerOneToOneRows` 建已迁移模块的一对一行 `player_detail`/`login_sign`/`privilege_boost`/`bag`/`equip_wear`/`evil_furnace`/`hero_troop`/`home`/`open_function`/`training_camp`/`p1005_xslb_player`/`mail_player`/`daily_task`/`weekly_task`/`achievement`/`privilege_normal`/`golden_pig`/`recharge_player`，再 `ThingAdd(hero_on_create)` 赠送默认英雄 1020001，再创建主线编队 + 主线首场景 + `mainline_player.curr_scene=1000`，顺序与 Java 一致）。
6. 道具/货币统一走 `ThingAdd`/`ThingCost`（`internal/game/thing.go`，对应 Java `ThingService`）：按 `Item.kind` 分组到 `thingStorer`，不足时返回对应 TipsCode（金币/钻石/木/肉/矿/背包道具/英雄碎片缺失）；改动后推 `ThingChangeMessage(500002)` 到在线会话（`cmd/gameserver` 启动时通过 `svc.SetPusher` 注入）。`ThingAddCause` 可额外传 `GameCause`/remark（装备 Storer 用于写 `equip_log`）。
7. 英雄属性：`heroFightingSystem` 对应 Java 各 `AbstractHeroFightingSystem`（`HeroFightingService`、`TrainingCampAttrService`、`HandbookFightingService`、`EquipAttrService` 与 `EvilAttrService` 均已实现），`settleAttr` + `calculateFighting` 用 float32 运算对齐 Java，`hero.panel_attr` 存 `PbBattleAttr` 的 JSON（键为 proto 字段名）。
8. 定时/事件：`internal/schedule` 提供轻量 `Manager.AddLoop(name, initialDelay, interval, fn)`（对齐 `LoopTask` 固定延迟语义，panic 记录日志不退出；`cmd/gameserver` 启动 `MainlineTimer-清理主线战斗`，初始延迟 0、每 10 分钟调用 `Service.CleanBattle`，`-clean-interval` 可覆盖间隔供测试）；`internal/eventbus` 提供泛型同步事件总线（`Subscribe[T]` 按注册顺序调用、`Post[T]` 同步分发，handler panic 记录日志不中断；`events.go` 定义 `PlayerUpLevelEvent`/`CostGoldEvent`/`HeroUpLevelEvent`/`HeroAwakenEvent`/`GetNewHeroEvent`，Java 中 `ITaskEvent` 监听者（任务系统）与模块监听者（限时礼包）按 Java `EventDispatcher` 顺序注册）。`Service.SetOnlineChecker` 注入网关 `OnlineSession` 供 `cleanBattle` 判断在线。
9. 装备模块（`internal/game/equip.go`）：`EquipStorer`(kind 300) 每件装备生成 `equip` 实例行（上限 200，add/delete 写 `x1_4_log.equip_log_YYYYMM`，`ThingChangeMessage` 的 `PbThing.data` 为 `PbEquip`）；`EquipAttrService` 汇总穿戴装备随机词条 + 配置基础属性 + 套装件数属性（`settleBaseAttr`）；`EquipChange/Verify/Lock/OneClick/Salvage/BatchSalvage` 对齐 `EquipHandler`；`WEAR_EQUIP`/`SALVAGE_EQUIP` 走主线任务事件总线；`EquipWearInfoResponse(1200002)` 为 DETAIL 推送，`BagInfoResponse.equips` 已填充。装备日志使用 `cfg.LogMySQLDSN`（`database.db` 的 `log` 别名），表不存在时自动建 `equip_log_YYYYMM`。
10. 训练营模块（`internal/game/trainingcamp.go`）：`training_camp` 行按 `createWhenNull` 懒建（`daily_time=now`，Java `doDailyReset` 已注释无行为）；`TrainingCampAttrService` 把普通训练营累计属性 + 高级训练营 type 1 累计属性（buff 即 `BattleAttr` id）并入团队属性；`TrainingCampActivateTalentRequest(900002)` 普通(1)/高级(2)：等级校验、`ThingCost` 消耗、高级 type 3 重算 `max_peoples`（所有 type 3 且 id ≤ 当前等级求和）、type 2 检查推送新开功能、`calculateAllHeroAttr` 重算、触发 `TrainingCampUpLevelEvent`（`TRAININGCAMP_UP_LEVEL`/`TROOP_NUM` 主线任务）；`TrainingCampInfoResponse(900001)` DETAIL 推送，`max_peoples` 显示值 = `max_peoples + troop_init_num`；编队人数上限与 `FunctionOpen` 条件 3 均读取该实体。
11. 图鉴模块（`internal/game/handbook.go`）：`hand_book` 按图鉴类型懒建行（type 0 总览 / 1 英雄 / 2 怪物，`book_details` JSON map、`suits` JSON 数组）；`HandbookFightingService` 汇总每个元素当前等级属性（`attrs` 为该等级总属性，不累加）与总览已激活套装属性，并入团队属性；`HandbookLevelUpRequest(3900002)` 英雄图鉴 upType1 校验拥有英雄及等级、upType2/怪物图鉴走 `ThingCost` 消耗元素道具 id；`HandbookIdentityRewardRequest(3900004)` 按元素等级领取积分并累加到总览；`HandbookTakeRewardRequest(3900003)` 消耗总览积分领取 `HandbookProcessor` 奖励（`ThingAdd` NORMAL）；`HandbookSuitActiveRequest(3900005)` 校验套装全部元素等级 >0 后记录套装并重算属性；`HandbookInfoResponse(3900001)` DETAIL 推送。
12. 妖录/炼妖模块（`internal/game/evil.go`）：`evil_furnace` 懒建行（`refine_detail` JSON 数组 `{identity,startTime,endTime}`，`speed_up_time` 分钟数）；`EvilAttrService` 把每个妖傀当前阶级属性 + 按 `EvilType.series` 统计拥有妖傀数量取满足的最高一档 `EvilSuit` 属性并入团队属性；`ThingService` 新增 `EvilStorer`(kind 400：首次获得插入 `level=1, fragment=num-1` 并重算全英雄属性，已有则累加碎片) 与 `EvilSpeedUpStorer`(kind 600：`speed_up_time` 按 `kindParam * num` 增减)；`RefineEvilSoul/Onclick/Reward/UpLevel/SpeedUp` 对齐 `RefineEvilHandler`（奖励 = 固定 + `DropUtil.randomDrop` 权重 + `randomIn10000Ratio` 随机；加速消耗 = 加速卡分钟数 + `buy_time` 时 `evil_speed_cost` 钻石 × `ceil(剩余分钟/60)`，float32 除法）；`RefineEvilInfoResponse(2500001)` DETAIL 推送。
13. 战力日志（`internal/game/hero.go` + `store.HeroFightingLogRepo`）：`calculateAttr(hero, cause)` / `calculateAllHeroAttr(pid, cause)` 透传 `GameCause` 与 `remark`（单体 `"by"+identity`，全体 `""`）；`afterHerosFightingChange` 在推送 `HeroFightingChangeMessage` 后按变化英雄写 `x1_4_log.hero_fighting_log_YYYYMM`（表不存在自动建表，`owner_name` 对齐 Java 不赋值写 NULL），随后再触发表单/编队重算（`FormationService.listen` 等价逻辑）。
14. 主线每日重置与战斗清理：`loadMainlinePlayer` 对齐 `PlayerOneToOneResetableService.getEntity`，`now > daily_time` 时将 `daily_time` 设为下一个 05:00（`nextDayOTime`）并清零 `camp_time`/`camp_adv_num`/`kill_num`/`treasure_num`；`Service.CleanBattle` 对齐 `MainlineBattleProcessor.cleanBattle`，移除离线超过 30 分钟玩家的主线战斗上下文（`battleCtxs`/`currBattle`），在线玩家跳过。
15. 背包道具使用 / 快捷购买（`internal/game/bag.go`）：`GiftGroup` 按 type+groupId 分组，等级取最后一行满足 `level <= player.level`（遇更高 break），随机奖励走 `randomIn10000Ratio`；`BagUseItem` 分派 useType 1 随机礼包 / 2 自选礼包（其余 500005），随机礼包按数量循环取组并 `ThingCost`+`ThingAddCause`，自选礼包匹配 `optionReward.thingId == option` 并按 int 倍数放大；`BagQuickBuying` 用 float32 除法 `ceil(num/cfg.num)` 计算份数，消耗 `cost * multiple`、奖励 `cfg.num * multiple`；`AutoUseItemStorer`(kind 500) 展开 `GiftGroup(type 1, kindParam)` 后以 `NoticeNo` 嵌套 `ThingAddCause` 并把实际奖励回执返回外层推送。
16. 限时礼包（`internal/game/xianshilibao.go`）：`p1005_xslb_player` 按 `PlayerOneToOneResetableService` 懒建行并每日重置（`now > daily_time` 时 `daily_time = nextDayOTime` 即下一个 05:00，清空 `daily_limits`）；`xslbActiveGifts` 删除 `end_time <= now` 的礼包；`checkXianShiLiBaoGiftConditions` 按触发类型扫描 `P1005限时礼包_XianShiLiBao`（1 玩家等级、2 指定英雄等级、3 主线已完成任务、5 金币低于阈值、6 通天塔层数未迁、7 主线全死次数、8 仙玉低于阈值、9-12 直接触发；`vipLevel` 门槛；终生 `life_limits`、每日 `daily_limits`（type 5/7/8 上限 3/1/3））；满足条件的礼包入库并推送 `XianShiLiPushDetailMessage(2100502)`，`XianShiLiBaoInfoResponse(2100501)` 为 DETAIL 推送（过滤过期/已购买；`game.arraign.type=true` 且 `IOS` 返回空，`config.GameArraignType`）。事件触发：`PlayerUpLevelEvent -> LEVEL`、`HeroUpLevelEvent`/`GetNewHeroEvent -> HERO_LEVEL`、`CostGoldEvent -> GOLD`；`MainlineTaskRewardEvent` 在 Java 中从未被 post，保持一致不触发；充值购买 `XianShiLiBaoRechargeService` 已于 M4-H 接入（RechargeProduct 类型 8，`productData` 为 `{"giftId":N}`）。
17. Tips 多语言 / 兑换码 / 玩家杂项（`internal/design/tips.go`、`giftcodetables.go`、`internal/game/playerspace.go`、`player_detail.go`）：`LanguageTipsTable.Lookup(language, langId)` 对齐 `LanguageTipsCache.getText`（`en` 取 en 列，其余取 cn 列；缺失 `ok=false`），网关 `SetTipsText` 在 `cmd/gameserver` 注入 `cfg.Language`；`GiftCodeUseRequest(210001)` handler 调 `GiftCodeUse`：表单 POST `backstage.url + /api/canUseCode`（`channelId`/`code`/`playerId`/`playerName`，失败或非 2xx 返回 `CODE_UNUSABLE(210001)`），解析 `{giftConfigId,tipsCode}`（1/2/3 → 210002/210003/210004，JSON 解析失败/null → 10002），取 `GiftCode` 配置（缺失 → 10001），日期按宽松 `yyyy-MM-dd` 本地零点解析并闭区间判断过期（210005），奖励 `ThingAddCause(NORMAL, GIFTCODE_USE=210001)`；`player_detail` 由 `PlayerDetailRepo` 读写（`chat_cds` JSON），创号时由 `getPlayerDetailEntity` 建行 `chat_cds={}`。
18. 登录豪礼 / 签到 / VIP 经验（`internal/game/loginsign.go`、`vip.go`、`internal/design/loginSignTables.go`）：`login_sign` 行由 `LoginSignRepo` 读写，创号时创建，`getLoginSignEntity` 按 `PlayerOneToOneResetableService` 语义每日重置（`daily_time` 推进下一个 05:00、`sign_day >= SignGift 行数` 归零、清空两个领取标记）；`LoginSignTakeLoginReward`（TIPS 推送、`LoginGift` 按 `login_day+1` 取奖励）与 `LoginSignTakeSignReward`（NORMAL 推送、`SignGift` 按 `sign_day+1` 取奖励）对齐 `LoginSignHandler`；`LoginSignInfoResponse(3300001)` 为 DETAIL 推送；`vipExpStorer`(kind 7) 给 `player.vip_exp` 加经验并按 `Vip.needExp` 循环升级，升级发 `PlayerVipUpLevelEvent`（限时礼包 ALL 扫描订阅）并附带 `PbPlayerVipExp`。
19. VIP 特权加成 / 等级礼包（`internal/game/vip.go`、`internal/design/vipTables.go`）：`privilege_boost` 行（`privilege_list`/`vip_gift` 为 JSON int 数组）由 `PrivilegeBoostRepo` 读写，创号时由 `getVipEntity` 建行（缺行懒建）；`VipInfoResponse(3100001)` 为 DETAIL 推送（order 80）：已开通特权、已购等级礼包、`boosts`（VIP 等级特权 + 已开通特权配置的 Keyv）；`VipBuyGiftRequest(3100002)` 校验 VIP 等级（3100001）与重复购买（3100002），缺 `Vip` 配置 10001，消耗仙玉 `currentPrice`（静默推送）并记录等级后 `ThingAdd` 奖励（NORMAL，`VIP_BUY_LEVEL_GIFT=3100001`）；`boostRate(pid, VipFuncType, cause)` 先按 `PrivilegeBoostType.path` 过滤 GameCause（空 path 不过滤），再累加 VIP 等级与已开通特权的 Keyv 值 `/10000`（float32），缺 `Vip`/`PrivilegeBoost` 配置对齐 `getOrThrow` 返回 `DESIGN_NOT_FOUND`，已接入 `goldStorer`（101 `MAINLINE_GOLD_RATE`）与 `expStorer`（102 `MAINLINE_EXP_RATE`）：`total = int64(float32(total) * (1 + rate))`，金币回执保持原奖励列表、经验回执为加成后 total；`boostTimes` 同口径不带 path 过滤（待黄金猪等模块使用）。
20. 邮件模块（`internal/game/mail.go`、`internal/store/mail.go`、`internal/design/mailTables.go`）：`mail`/`mail_player`/`mail_system`/`mail_system_result` 表由 `MailRepo`/`MailPlayerRepo`/`MailSystemRepo`/`MailSystemResultRepo` 读写；`mail_player` 创号时由 `createMailPlayerRow` 建行（`read_time=now`、`last_read_time=0`），`getMailPlayerEntity` 对齐 `MailPlayerService.getEntity` 的 `onGet`（`last_read_time==0` 时回填 `epoch(read_time)`）；`mails()` 先 `pullMailFromSystem` 拉取系统邮件池（`mail_system`：未过期 `expire_time > now`、`post_time > last_read_time`、`EVERYONE` 或 `SOMEONE` 且 receivers 含自己、`player.level >= level`；新邮件过期时间按模板 `ExpirDay` 重算、`from_pool_id` 记录池 id，水位推进到 `max(post_time)` 并回写 `last_read_time`/`read_time`）；`newMail`/`createMailPoolSystem` 按模板 `serverTitleFormat`/`serverContentFormat` 转换参数（仅 `PLAYER` 规则把玩家 id 转为昵称，其余 `SHOW`/`ITEM`/CSV 中拼写 `PlAYER` 原样保留），附件为 Gson `[{"item":..,"num":..}]`（nil → `""`，空列表 → `[]`）；`MailInfoResponse(600001)` 为 DETAIL 推送（order 90）；handlers：`MailRead(600006)`、`MailReceiveOne(600002)`（600001/600003/600002 校验，`ThingTryAdd` 容量校验失败 600006，`ThingAddCause(TIPS, MAIL_TAKE_REWARD=600001, remark="<cause>:<text>")`，标记已读已领）、`MailReceiveBatch(600003)`（逐封 `ThingTryAdd`，超限跳过并置 `has_full`，成功则 `ThingAddCause(SLIENT)` 合并回执 things）、`MailDeleteOne(600005)`（未读 600005、附件未领 600004；Java 对不存在邮件 NPE，Go 返回 600001）、`MailDeleteBatch(600004)`（删除所有已读且无未领附件的邮件），删除写 `x1_4_log.mail_log_YYYYMM`（表不存在自动建表，`owner_name` 取当前昵称）；`ThingTryAdd` 对应 Java `ThingService.tryAdd`（仅 `equipStorer` 重写：`equip` 现有数量 + 新增数量 ≤ `BattleConst.equip_capacity_limit`）；`equipStorer.doAdd` 超过 200 的溢出装备合并后按 `MailTemplate.EQUIP_LIMIT(1200001)` + `GameCause.EQUIP_BAG_LIMIT(1200003)` 发邮件（NORMAL 推送 `MailPushMessage(600007)`）；`PushMail`/`CheckMail`（系统邮件保存后拉取并推送）与 `FixMailSystemPostTime`（启动时 `post_time=0` 的池邮件以 `insert_time` 回填）已备好，后台 `/mailApi/*` HTTP 接口与 `mail_system_result` 去重在 M5 接入。

21. 日常/周常任务（`internal/game/dailyweekly.go`、`internal/store/dailyweekly.go`、`internal/design/dailyweeklytables.go`）：`daily_task`（`day_points`/`day_point_reward`/`daily_tasks`/`daily_time`）与 `weekly_task`（`week_points`/`week_point_reward`/`weekly_tasks`/`weekly_time`）表由 `DailyTaskRepo`/`WeeklyTaskRepo` 读写，创号时由 `createPlayerOneToOneRows` 建行（`getDailyTaskEntity`/`getWeeklyTaskEntity`）；任务列表 JSON 格式与 Java 一致 `[{"id":10001,"process":1,"status":1}]`（status 0 进行中 / 1 可领取 / 2 已领取），`parseTaskList`/`newTaskList` 按设计表顺序重建；`getDailyTaskEntity`/`getWeeklyTaskEntity` 对齐 `PlayerOneToOneResetableService.getEntity`：缺行插入（重复键回读），`now > daily_time/weekly_time` 时清零积分、清空已领宝箱 `[]`、按对应 `Collector(type)` 重建任务列表并把时间推进到 `nextDayOTime`（下一个 05:00）/`nextWeekMondayOTime`（下周一 05:00，复刻 Java 8 `Calendar` 边界：`YEAR` 不随跨年周变化，2026-12-27..31 落在 WEEK_OF_YEAR=1 → 返回 2026-01-05 05:00 的过去时间，因而该周内每次取实体都会重置，与 Java 实测行为一致）；任务框架 `internal/game/task.go` 扩展为三套任务系统（1 主线 / 2 日常 / 3 周常）：`ITaskEvent` 变更同时应用到三套容器并各自推 `PlayerTaskChangeMessage`（systemType 2/3），`persistTaskChanges` 拆出 `persistTaskChangesMsg`，登录创号/已存在玩家按 Java `PlayerCreateEvent`（`LOGIN_FIRST_EVERYDAY`+`LOGIN`）/`PlayerLoginEvent.of(player, !sameDay)`（`sameDay` 比较 `theDayOTime(lastLoginTime)` 的 5 点日与当前日期）产出任务推送，经 `LoginResult.Pushes` 在响应后、BASE 推送前由 `handleLogin`/`handleEasyLogin` 以 `AfterResponse` 发出（对齐 Java 在 `Login` 内已 post 事件但会话尚未绑定的语义）；积分容器 `dayPointStorer`(kind 11)/`weekPointStorer`(kind 12) 的 `getCount` 取实体积分、`doAdd` 累加并落库（Java `zhanLingExpService.addExp` 及 `day_point_log`/`week_point_log` 日志未迁）；`DailyWeeklyReward(1400002)` 将 status=1 的任务置为 2 并累加 `rewardPoints`、落库后 `ThingAddCause(NORMAL, DAILY_WEEKLY_TASK=1400002)`、响应带最新积分与任务列表；`DailyWeeklyBox(1400003)` 遍历 `Collector(type)`：`points > 当前积分` 停止，已领（`rewardNum` 在已领列表）跳过，其余追加 `rewards` 与 `rewardNum` 后更新 `*_point_reward` JSON，最后 `ThingAddCause(NORMAL, DAILY_WEEKLY_ACTIVE_BOX_REWARD=1400001)`；`type` 仅 `==1` 为日常，其余按周常（与 Java 一致）；`DailyWeeklyInfoResponse(1400001)` 为 DETAIL 推送（order 100，含 `dailyResetTime`/`weeklyResetTime` 毫秒时间戳）。

22. 成就模块（`internal/game/achievement.go`、`internal/store/achievement.go`、`internal/design/achievementtables.go`）：`achievement` 表（`point` 成就点数、`task_map` JSON 对象 `{任务id: {id,process,status}}`、`over_tasks` JSON int 数组、`point_reward_id`）由 `AchievementRepo` 读写；`getAchievementEntity` 对齐 `AchievementService.getEntity`：`createWhenNull` 为每个 `AchievementTask` 配置建立 0 进度任务并插入，`onGet` 的 `checkTask` 在配置数 > 已领 + 当前任务数时补齐缺失任务并落库（已领任务在 `over_tasks` 中不再补）；任务事件容器（`TaskSystem.ACHIEVEMENT=7`）：`applyAchievementTaskChanges` 对齐 `AchievementTaskSystem.listen`/`AbstractTaskSystem.getTasks`，对 `task_map` 中每个未完成/未领取的任务按 `taskType` 与事件匹配并走通用 `taskProcessorHandle`（同一事件并行推进所有同类型成就任务），有变更时只落库不推送（Java `AchievementTaskSystem.onChangeTask` 仅 update，与 `PlayerTaskSystem` 不同）；挂钩在 `collectTaskChangeMessages`/`emitTaskChangesOnPlayer` 末尾，因此登录创号/首登/同日登录事件与所有 `ITaskEvent` 都会同步成就进度；`achievementPointStorer`(kind 13，道具 id 103)：`getCount` 返回 `achievement.point`，`doAdd` 累加并落库；`AchievementTaskReward(3700002)`：已领/不存在任务 `ACHIEVEMENT_TASK_REWARD_TOOK(3700001)`，未达成 `ACHIEVEMENT_TASK_UN_DONE(3700002)`，将任务置 `EMPTY`(2)、从 `task_map` 移除、追加 `over_tasks`、落库，`next_task` 取 `AchievementTask.FindByPreTask(taskId)` 配置在 `task_map` 中的任务，奖励 `ThingAddCause(NORMAL, ACHIEVEMENT_TASK=3700001)`；`AchievementPointReward(3700003)`：取 `AchievementPoints.Get(point_reward_id+1)`，缺失 `ACHIEVEMENT_POINT_NO_MORE(3700003)`，`point < needPoint` `ACHIEVEMENT_POINT_LACK(3700004)`，`point_reward_id++` 落库后 `ThingAddCause(NORMAL, ACHIEVEMENT_POINT=3700002)`；`PushAchievement`（DETAIL，order 110）：`AchievementInfoResponse(3700001)` 含 point/point_reward_id/over_tasks 及每个 taskType 收集器中第一个仍在 `task_map` 的任务（顺序按 CSV 首次出现类型）。

23. 聊天模块（`internal/game/chat.go`、`internal/game/chat_test.go`、`internal/store/chat.go`）：`sensitiveMatcher` 对齐 `SensitiveUtil` 词库部分（`SensitiveService.start` 从 `M敏感词库表统计_SensitiveWords.csv` 加载，按首字分组、后缀去重并按长度降序；`has(content)` 先去空白再从左到右返回首个最长敏感词；当前服无任何渠道注册正则 `filterPatterns`，`matchAnyPattern` 恒不匹配，`doubt` 恒为 false；`hasSensitive`（改名用）未接）；`chat_world` 行由 `ChatWorldRepo.Insert` 写入（`doubt` 为 char(5) 的 `false`，回填自增 id 与秒级 `insert_time`）；`chatState` 在 `Service` 内存保存世界频道历史（`PbChatData` 队列，上限 100，启动不读库，对齐 `ChatingToWorldService.hisChatDatas`）与 `player_detail.chat_cds` 冷却表（首次访问从库读入，`markChatCd` 写入 `now+30000` 毫秒但不回写库，对齐 Java 仅改 JvmCache 实体未调用 `update(detail)` 的行为）；`ChatChannelInfo(3600001)`：频道 1 返回历史副本 + `getChatCd`，频道 2 对齐 `ChatingToCrossService`（写跨服 RPC 后返回 null，Go 在 M6 前记录日志并返回无响应），其余 `CHAT_CHANNEL_MISS(3600002, channel)`；`ChatSend(3600002)`：`has` 命中 `CHAT_HAS_SENSITIVE(3600001)`；频道 1 查玩家行组装 `PbChatData`（`time=insert_time` 毫秒）、`chat_world` 插入、追加历史并 `pushToAll` 推 `ChatToMessage(3600003)`（`doubt` 时仅推本人），频道 2 无本地推送（M6），随后 `markChatCd` 并返回 `ChatToResponse{channel, chat_cd}`；`gateway.Server.BroadcastPush`（`cmd/gameserver` 注入 `Service.SetBroadcaster`）向所有在线会话广播，对应 `PlayerContextManager.pushAll`。

24. 兑换商店模块（`internal/game/shop.go`、`internal/game/shop_test.go`、`internal/store/shop.go`、`internal/design/shoptables.go`）：`shop_player`（pid/shop_id/increase_round/`product_detail` JSON 对象 `{商品id:{productId,buyNum,freeNum,advNum}}`）与全局 `shop_system`（shop_id/config_round/increase_round/next_reset）由 `ShopPlayerRepo`/`ShopSystemRepo` 读写；`ShopEnum` 10 个商店 id 中已注册服务 10001/10002/10003/10004/10010（按枚举声明顺序遍历，对应 Java `AbstractShopService.shopService` 的 HashMap 枚举键集合）；`calculateShopResetTime` 对齐 `ShopSystemService.calculateResetTime`（resetType 1 明天 05:00；2 `nextWeekMondayOTime` 含 Java 8 Calendar 跨年边界 quirk；3 下月 1 日 05:00；4 明天 05:00+2 天；5 `openTime + (openedDay + 7 - openedDay%7)` 天；其它 `nextMonthZero + 400 周`；`ShopType` 缺失 `DESIGN_NOT_FOUND`）；`getShopSystem` 缺行建行（configRound=1/increaseRound=1/nextReset 计算值），`now > nextReset` 时两个 round 自增（新 configRound 无 productId=1 配置则回退 1）并落库；`getShopPlayer` 缺行建行（`product_detail="{}"`、increaseRound=0），`shop_system.increase_round != shop_player.increase_round` 时清空商品并同步；`product_detail` 解析/编码保持 Gson 字段名，输出按商品 id 数值升序；`PushExchangeShop`（DETAIL order 120）`ExchangeShopInfoResponse(2400001)` 输出 5 个 `PbShop`（resetTime=next_reset UnixMilli、round=config_round、products）与 `open_day`，推送时懒建 `shop_player`/`shop_system` 行；`ExchangeShopExchange(2400002)`：商店 id 不在 `ShopEnum` → `EXCHANGE_SHOP_ID_WRONG(2400006, shopId)`；无注册服务 / 当前期数无商品配置（Java NPE）→ `REQUEST_FAILED`；`closeDay > 0 && openedDay > closeDay` → `EXCHANGE_PRODUCT_CANNOT_BUY(2400008)`；`limitCondition`（key 0 恒真；1 `recharge_player.buy_products` 含 value；2 角色等级；3 VIP 等级；4 开服天数；5 炼狱阶数；6 仙境阶数；7 `first_recharge.recharge_datas` 非空；其它 false；1/5/6/7 经 `ShopConditionRepo` 只读依赖表，缺行取默认值不建行）失败 → `EXCHANGE_CONDITION_INCORRECT(2400009)`；免费次数 → 广告次数（`watch_adv=true`）→ 付费（`limit != 0` 校验 `buyNum+num <= limit` 否则 `EXCHANGE_ACHIEVE_LIMIT(2400005)`；`cost.num > 0` 时 `ThingCost(SLIENT)`）；新出现的商品条目在检查前即落库（模拟 Java JvmCache 实体保留新条目，后续 DETAIL 展示 0 值条目）；更新 `shop_player` 后 `ThingAddCause(TIPS, EXCHANGE_PRODUCT=2400001)` 发奖，`emitTaskChanges` 发 `EXCHANGE_SHOP(num)`，广告分支追加 `WATCH_ADV`（对应 `ExchangeShopEvent`，主线/日常/周常/成就任务系统共同处理）；`bizerr` 收录 2400001..2400010 兑换商店错误码，`GameCause` 增加 `EXCHANGE_PRODUCT(2400001)`。

25. 普通特权模块（`internal/game/privilegenormal.go`、`internal/game/privilegenormal_test.go`、`internal/store/privilegenormal.go`、`internal/design/privilegenormaltables.go`）：`privilege_normal` 表（pid 主键、daily_time、exp_pool、`datas` JSON 对象 `{特权id:{id,rewarded,endTime}}`）由 `PrivilegeNormalRepo` 读写；`getPrivilegeNormalEntity` 对齐 `PrivilegeNormalService.getEntity`（`PlayerOneToOneResetableService`）：缺行按 `createWhenNull` 建行（`daily_time=now`、`exp_pool=0`、`datas={}`），随后 `now > daily_time` 时 `daily_time=nextDayOTime()`、所有 `data.rewarded=false`（`endTime` 保留）并落库，新行创建后立即推进到下一个 05:00（与 `login_sign` 一致）；`parsePrivilegeNormalDatas`/`encodePrivilegeNormalDatas` 保持 Gson 字段名 `id/rewarded/endTime`，输出按 id 数值升序（Java HashMap 小整数键桶序）；模型辅助 `isEquipSalvageDouble`/`isDungeonDropDouble`/`canGetExpPool` = `datas[3] != nil`，`isRecruitDiscount` = `datas[2] != nil && endTime > now`；`equipSalvage` 已接入 `privilegeNormalIsEquipSalvageDouble`（`datas[3]` 存在时按 `battleConst.privilege_normal_equip_salvage` 对每条分解奖励 `Math.ceil(num * multiply)`，对齐 `ThingUtil.multiplyReward(list, float)`）；`PushPrivilegeNormal`（DETAIL order 130）`PrivilegeNormalInfoResponse(3400001)` 输出 `exp_pool` 与按 id 升序的 `PbPrivilegeNormalData`；`PrivilegeNormalTakeReward(3400002)`：数据不存在/已过期（`endTime != 0 && endTime <= now`）→ `PRIVILEGE_NORMAL_NOT_OPEN(3400003)`，已领取 → `PRIVILEGE_NORMAL_TOOK(3400004)`，配置缺失 → `DESIGN_NOT_FOUND`，先置 `rewarded=true` 落库再 `ThingAddCause(NORMAL, PRIVILEGE_NORMAL_DAILY=3400001)`；`PrivilegeNormalTakeExp(3400003)`：`player.level >= len(PlayerLevel)` → `PLAYER_MAX_LV(200016)`，`datas[3]` 不存在 → `PRIVILEGE_NORMAL_NOT_OPEN`，`exp_pool < battleConst.privilege_normal_exp_pool_max(500000)` → `PRIVILEGE_NORMAL_EXP_NOT_FULL(3400005)`，否则 `ThingAddCause(NORMAL, PRIVILEGE_NORMAL_EXP=3400002)` 发放 EXP item 3（数量 `exp_pool`，不重置经验池）并返回原 `exp_pool`；`bizerr` 收录 3400001..3400005 与 200016。

26. 黄金猪模块（`internal/game/goldenpig.go`、`internal/store/goldenpig.go`、`internal/design/goldpigtable.go`）：`golden_pig` 表（pid 主键、max_stage、challenge_num、daily_time、init_ticket）由 `GoldenPigRepo` 读写，创号时由 `getGoldenPigEntity` 建行；`getGoldenPigEntity` 对齐 `GoldenPigService.getEntity`（`PlayerOneToOneResetableService`）：缺行建行（`daily_time=now`、`max_stage=0`、`challenge_num=0`、`init_ticket=false`），`now > daily_time` 时 `daily_time=nextDayOTime()`，若 `challenge_num != 0` 则清零并发放门票 = 免费门票 + 免费门票 × `min(boostTimes(pid, 103), challenge_num-1)`（`BattleType(6).freeTicket`，合并同道具，`NoticeSilent` + `GameCause.GOLDENPIG_TICKET=1700002`），先发奖再落库；`PushGoldenPig`（DETAIL order 140）`GoldenPigInfoResponse(1700001)`；`onFunctionOpen(10029)` 首次开启置 `init_ticket=true` 落库并按 `freeTicket` 以 `NoticeTips` 发门票；`EnterBattle` 按 `battleType` 分派主线/黄金猪（`battleType=6` 读取 `PbGoldenPigBattleParam`，缺失 `BattleParamMiss`），`canEnter` 顺序：门票不足 `1700004`、`stage` 超出 `GoldenPigStage` 行数 `1700007`、`stage > maxStage+1` `1700005`、已有黄金猪上下文 `1700006`；`updateFormation` 写 `battle_type=6`；`stage = params.Stage`（stage 0 取配置 `DesignNotFound`）；`buildZone` 黄金猪场景按 `map_monster_point` 位置匹配 `GoldenPigStage.Monsters` 的 `pos` 调 `spawnMonster`（ctype=`refreshType`，忽略 num）；`getGoldenPigZoneInfo` 校验 `zoneID == 1` 否则 `1700001`，`startTime=nowMillis`；`SwitchBattleHero` 返回 `BattleCantSwitchHero(300007)` params `[6]`，`BattleRevive` 返回 `1700003`（黄金猪挑战中不能团灭复活），`BattleGiveUp` 移除上下文并 `returnToMainlineScene`；`goldenPigOnKillSprite` 无侧过滤、`Alive=false`、`RebornTime=-1`、无掉落；`checkGoldenPigBattleEnd`：`endTime=startTime+battleTime`，超时或攻方全灭（`isTeamAllDeadNoReborn`）→ 移除上下文、`returnToMainlineScene`、`post(GoldenPigLoseEvent)`（限时礼包 type 12 `checkXianShiLiBaoGiftConditions(XSLBTypeGoldenPigDead)`）、`FAIL`；守方未全灭 → `BATTLING`；通关 → `ThingCost` 门票（SLIENT）、`getGoldenPigEntity`、`maxStage=max`、`challengeNum++` 落库、`ThingAddCause(SLIENT, GOLDENPIG_PASS=1700001)` 发 `GoldenPigStage.Reward`、`post(ChallengeGoldenPigEvent)`（任务/成就 `TaskCompleteDuplicate` params `[6]` +1）、移除上下文、`returnToMainlineScene`、`WIN` 携带 `PbGoldenPigBattleResult`；`returnToMainlineScene` 仅在有主线上下文时切回主线（无主线保留黄金猪 curr，对齐 Java）；`onGoldenPigLogout` 登出（`cleanOnLogout`）清理黄金猪上下文及 `battleType==6` 的 curr；`bizerr` 收录 1700001..1700007，`GameCause` 增加 `GOLDENPIG_PASS(1700001)`/`GOLDENPIG_TICKET(1700002)`，`formation.go` 新增 `BattleTypeGoldenPig=6`。

27. 充值模块（`internal/game/recharge.go`、`internal/game/recharge_test.go`、`internal/store/recharge.go`、`internal/design/rechargetables.go`、`internal/gameapi/server.go`）：`recharge` 订单表（`RechargeRepo`，`test`/`virtual` 为保留字需反引号）、`recharge_player`（`RechargePlayerRepo`，`buy_products` Gson Set<Integer> JSON 数组、`daily_time`）与 `x1_4_log.player_recharge_log`（`PlayerRechargeLogRepo`）由 store 读写；`RechargeProduct` 设计表提供商品配置与首充/贵族奖励；`getRechargePlayerEntity` 对齐 `RechargePlayerService.getEntity`（`PlayerOneToOneResetableService`：缺行建行并立即推进 05:00，`now > daily_time` 时 `daily_pay=0`/`real_daily_pay=0` 并推进）；`PushRecharge`（DETAIL order 150）`RechargeInfoResponse(1900001){product_ids}` 输出 `buy_products`（Go 按 id 数值升序，Java HashSet 迭代序）；`RechargeOrder(1900002)`：`checkRechargeOrdering`（商品缺失 10001、商品类型未注册 `RECHARGE_SERVICE_MISS(1900001)`、再调订购服务）→ `createRechargeOrder(virtual=false, RECHARGE=1900001)`（订单号 `R+yyyyMMddHHmmss+3位毫秒+5位随机`，`extra_info` = `RechargeExtra` 的 `productId#orderId#money#openId#playerId#sign#level`，`sign` = 按 key 字典序拼接 value + `backstage.key` 的 MD5）→ 响应 `productId/orderId/extraInfo`；`RechargeVoucherOrderRequest/Response(1900003)`：先校验订购 → `ThingCost` 代金券 `2000011` 数量 `cfg.Money`（Silent）→ `createRechargeOrder(virtual=true, RECHARGE_VOUCHER=1900003)` → `orderSuccess` → 空响应；`rechargeOrderSuccess`：取配置 → `getRechargePlayerEntity` → 奖励 = `rewards` + 首购 `firstRewards` + `noble` → 各订购服务 `buySuccess`（异常只记日志）→ `recordRecharge`（`total_pay`/`daily_pay` += `pay_money`，非 virtual 同时 `real_*`，`buy_products` 加入商品 id，`post(RechargeEvent)`）→ 按 productType 升序执行 `afterAnyBuySuccess`（try/catch）→ `ThingAddCause(NORMAL, virtual ? RECHARGE_VIRTUAL : RECHARGE)` → 推 `RechargeGivingMessage(1900004){productId}`；`RechargeEvent.PayMoney()` = virtual ? `pre_pay_money` : `pay_money`，订阅者同日（本地日历日，非 5 点切日）置 `player.create_pay=true` 并落库，ITaskEvent 监听 `ACCUMULATE_RECHARGE`；`RechargeCallback` 按玩家 `lockPlayer` 串行、`status==SUCCESS` 返回重复码 1900001（HTTP 层记 ERROR `充值订单已发货`、返回 `{"code":1900001,"message":"订单重复"}`）、否则写 `backstage_order_id/test/pay_money/give_time/status=1` 落库 → `orderSuccess`（异常记日志仍返回 SUCCESS，对齐 Java 异步 actor）→ 写 `player_recharge_log`；`VirtualRecharge`（`/rechargeApi/virtualRecharge`）校验后 `createRechargeOrder(virtual=true, RECHARGE_VIRTUAL=1900002)` → `orderSuccess`；已注册订购服务：1 Normal（无操作）、8 XianShiLiBao（`xslbActiveGifts` 校验礼包未过期未购买 `XSLB_NOT_EMPTY_CONDITION=2100501`/`XSLB_EXPIRED=2100502`，发货置 `buy=true` 并附加 `diffReward`）、11 PrivilegeNormal（`datas[cfg.ID]` 过期可重购否则 `PRIVILEGE_NORMAL_NOT_END=3400002`，发货附加 `rechargeRewards+dailyRewards`、建 `{Id}`/`Rewarded=true`/`EndTime=now+Days 天`、推 `PrivilegeNormalRechargeMessage(3400004)`）；其余商品类型 2..7/9/10/12..14 暂返回 `RECHARGE_SERVICE_MISS`；`internal/gameapi` 监听 `server.port`（Go 配置 20014，Java 20004 避免本地冲突），提供 `/rechargeApi/rechargeCallback`、`/rechargeApi/virtualRecharge`、`/rechargeProductCfgApi/update`（`ServerResponse{code,message,data}`）；`bizerr` 收录 1900001/2100501/2100502，`GameCause` 增加 `RECHARGE(1900001)`/`RECHARGE_VIRTUAL(1900002)`/`RECHARGE_VOUCHER(1900003)`。

## 6. 已知差异 / TODO

- 同一账号的并发消息目前按“会话”串行，尚未按 `playerID` 归并 actor（Java 为每玩家一个 actor）；同号两个连接同时操作时靠 `lockPlayer` 兜底。
- 尚未实现：渠道登录校验、维护白名单、各玩法 handler，以及创号时未迁移模块的一对一关联表建行（已迁移模块的 `player_detail`/`login_sign`/`privilege_boost`/`bag`/`equip_wear`/`evil_furnace`/`hero_troop`/`home`/`open_function`/`training_camp`/`p1005_xslb_player`/`mail_player`/`daily_task`/`weekly_task`/`achievement`/`privilege_normal`/`golden_pig`/`recharge_player` 已随创号创建；`hand_book`/`equip`/`evil` 等按需懒建；`shop_player` 由 ExchangeShop DETAIL 推送/兑换懒建；arena_player/day_recharge/dungeon/first_recharge/p1007_qi_ri_mu_biao/purgatory/rank_player/recruit/tower/village 随各自模块迁移补齐）。
- 邮件模块：后台 `/mailApi/sendMailSystem`、`/mailApi/deleteMailSystem`、`/mailApi/queryPlayerMails`、`/mailApi/deletePlayerMail` 与 backstage 邮件管理页面随 M5 接入（`createMailPoolSystem`/`saveMailSystem`/`deleteMailSystem`/`mail_system_result` 仓库已实现；`internal/gameapi` 已提供游戏服 HTTP 端口 `server.port`，M5 可直接在其上注册 mailApi 路由）；`mail_system` 通知在线玩家依赖 `SetOnlineLister`（已由网关注入），系统邮件创建/`PLAYER` 参数转换的端到端用例待 M5 HTTP 接口接入后补充。
- 成就模块：`x1_4_log.achievement_point_log_YYYYMM`（`NumberThingStorer.afterAdd` 审计日志）未写；原版 `1道具表_Item.csv` 缺少道具 103（成就点数，kind 13），Java 在同配置下用 `ThingAdd` 发放 103 也会 `DesignNotFound`，e2e 用临时 CSV 补该行验证；`task_map` JSON 在 Go 中按任务 id 升序输出（Java Gson 为 HashMap 迭代序，读入兼容）；`over_tasks` 按领取先后追加保留（Java HashSet 迭代序不定）；`AchievementInfoResponse.tasks` 按任务类型在 CSV 中首次出现顺序输出（Java 为 HashMap 迭代序）。
- 日常/周常模块：`zhanLingExpService.addExp`（战令经验）与 `day_point_log`/`week_point_log` 日志未写；`PlayerTaskChangeMessage` 的 `DailyWeekly` 与主线任务在同一事件内按 主线→日常→周常 顺序推送（Java 监听者顺序）；登录时的任务推送排在 `LoginResponse` 之后、BASE 推送之前（Java 在响应前写出，客户端均在收到后处理，内容一致）。
- VIP 模块剩余未迁：`player_exp_log` 日志；家园产出加成（110/111/112）等其余 `VipFuncType` 随对应模块接入；`privilege_boost.privilege_list` 的开通来源（特权系统模块未迁）；`boostTimes` 已由黄金猪模块接入（`GOLD_PIG_TIME=103`）。
- 兑换码后台接口 `/api/canUseCode` 的 Go 管理后台实现待 M5（当前对接原 Java backstage 或测试 mock）。
- 兑换商店：10001/10003/10004 积分消耗道具 kind 8（招募积分）/9（村庄积分）/10（炼狱积分）的 `ResourceRepo` 读取已支持但 `ThingStorer`（`RecruitPointStorer`/`VillageStorer`/`PurgatoryPointsStorer`）随招募/仙境守卫/炼狱模块迁入，当前在这三个商店用对应积分支付会因无 storer 报错；商品条件 key 1/5/6/7 仅只读 `recharge_player`/`purgatory`/`village`/`first_recharge` 表（缺行按空/0 处理，不触发这些模块 `getEntity` 的 createWhenNull 与每日重置副作用）；`purgatory_points_log` 日志未写；未注册服务的商店 id（10005..10009）兑换对齐 Java NPE 返回 `REQUEST_FAILED`；`product_detail` JSON 键按数值升序输出（Java Gson Map 迭代序，读入兼容）；`PushExchangeShop` 中 `PbShop` 顺序按 `ShopEnum` 声明顺序输出（Java 为 HashMap 枚举键迭代序）。
- 聊天模块：跨服频道（`CROSS_CHAT=2`）的 RPC（`ChatingToCrossService`/`ChatToRpcRequest`/`ChatToRpcResponse`）随 M6 跨服迁入，当前 Go 侧频道 2 的 `channelInfo` 返回无响应、`chatto` 不推送仅返回冷却（与无跨服时的 Java 端表现接近但不完全一致）；`doubt` 正则匹配因当前无 `filterPatterns` 恒为 false；敏感词按 Unicode 字符（rune）切分，Java 按 UTF-16 码元切分（对 BMP 内中文一致，emoji 等增补字符边界略有差异）；`ChangeName` 的敏感词校验（`hasSensitive`）待接入。
- 道具流水日志（`item_log`/`hero_log` 等 `x1_4_log` 表）尚未迁移；`AutoUseItemStorer` 的 `ItemLog` 与 `HeroStorer` 的 `HeroLog` 暂不写日志，不影响业务数据。
- 妖录/炼妖：原版 `1道具表_Item.csv` 缺少妖魂道具 2001101..2001103、妖魂权重奖励 2002001、加速道具 2006005 的道具行；Go 与 Java 行为一致（缺配置返回 `DesignNotFound`），完整炼妖流程在 `e2e_evil.sh` 中用临时 CSV 副本补齐验证；`EVI_POSITION_FURNACE_EMPTY` 与 `EVI_SPEEDUP_TIME_UNSPENT` 在 Java 中都为 2500008（未使用，Go 未收录）。
- 英雄升级/觉醒已实现；`calculateAttr` 在团队属性变化时会重算全部英雄并推 `HeroFightingChangeMessage`，编队战力同步更新并推 `FormationChangeMessage`；`calculateAllHeroAttr` 用于装备/训练营/图鉴/妖傀变更并带 cause；`HeroFightingLog` 战力日志已接入；`PlayerUpLevelEvent`/`HeroUpLevelEvent`/`HeroAwakenEvent`/`GetNewHeroEvent`/`CostGoldEvent`/`PlayerVipUpLevelEvent` 已通过 `internal/eventbus` 分发（任务系统与限时礼包已接入），其余事件（塔/副本/招募/主线死亡等）的订阅者随对应模块迁入。限时礼包 type 6 依赖通天塔层数（塔模块未迁，不触发）；type 12 黄金猪阵亡已由 M4-G `GoldenPigLoseEvent` 接入；`XianShiLiBaoRechargeService` 已由 M4-H 充值模块接入。
- 装备模块：`BagInfoResponse.equips` 已填充（按 `equip.id` 排序）；装备超 200 上限时溢出装备合并后按 `MailTemplate.EQUIP_LIMIT` 发邮件（M4-A 接入）；`PrivilegeNormal.isEquipSalvageDouble` 分解翻倍已在 M4-F 接入；`EquipHandler.godFinger`/GM 删除未迁；`WEAR_EQUIP`/`SALVAGE_EQUIP` 主线任务没有对应配置（处理器已按 Java 实现）；资源类 `ItemType` 中招募/村庄/炼狱/日常/周常/成就积分通过 `ResourceRepo` 读取对应模块表。
- 普通特权模块：`PrivilegeNormalOrderingService` 已由 M4-H 充值模块接入（商品类型 `PRIVILEGE_NORMAL`、`PrivilegeNormalRechargeMessage(3400004)` 推送、购买校验 `PRIVILEGE_NORMAL_NOT_END(3400002)`）；`isDungeonDropDouble`/`isRecruitDiscount` 调用方随副本/招募模块迁入；经验池在 Java 全工程未找到写入点（当前仅能由存库/GM 写入）；`chooseRewards` 自选逻辑在 Java 中已注释废弃。
- 主线战斗上下文保存在内存（`mainline` battleType）；`cleanBattle`（离线 >30 分钟）由 `internal/schedule` 的 `MainlineTimer` 周期执行，`mainline_player` 每日 05:00 重置（露营时间/高级露营次数/击杀数/宝箱数）已接入；`ThingAdd`/`ThingCost` 已带 GameCause 参数（`ThingAddCause`），其余调用点按需补 cause。
- `OpenFunction` 的副本条件（type 5）待副本模块迁入；`onFunctionOpen` 目前处理 10055 离线收益开启与 10029 黄金猪开启（发放免费门票）。
- 黄金猪模块：战斗 `battleType` 分派仅迁移了黄金猪（其余自定义副本类型随对应模块迁入，当前返回未迁移错误）；`GoldenPigService` GM/调试接口未迁；`GoldenPigLoseEvent` 仅触发限时礼包 type 12 检查（Java 其它监听者未迁）。
- 充值模块：仅注册了商品类型 1（普通）/8（限时礼包）/11（普通特权）订购服务，其余类型（2 通行证/4 每日充值/5 寻宝/6 练神令/7 通天塔/9 成长基金/10 首充/12 直购/13-14 战令经验与目标）返回 `RECHARGE_SERVICE_MISS(1900001)` 随对应模块迁入；`RechargeCallback` 为同步执行（Java 经 Akka actor 异步发货），发货异常时仅记录 ERROR 仍返回 SUCCESS；`buy_products`/`RechargeInfoResponse.product_ids` 在 Go 中按 id 数值升序输出（Java 为 HashSet 迭代序）；HTTP API 监听 `server.port`（Go 配置默认 20014，Java 为 20004 避免本地端口冲突）；渠道差异回调（`difChannel` 微信/支付宝等 onRecharge 逻辑）未迁，仅 channel "other" 无操作分支；`player_exp_log` 等日志表未迁；`recharge_player` 每日重置在 `getRechargePlayerEntity` 内完成（对齐 `PlayerOneToOneResetableService.getEntity`）；兑换商店条件 key 1 仍只读 `recharge_player` 原始表（不触发 getEntity 重置副作用，待后续统一替换）。
- 改名：敏感词待接入；非首次消耗已接入（`ThingCost` 改名卡）。
- `gaming-agent` 热更能力不复刻。
