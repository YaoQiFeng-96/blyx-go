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
- 错误：handler 返回 `*bizerr.Error`（或任意 error）时，网关推送 `TipsMessage{proto_id=100001, id=请求 id, code, params, dev_tips}`，对应 Java `TipsHelper.onException`。

### 设计表（CSV）加载

`deploy/config/server-csv/<前缀>_<Name>.csv` 的布局：row0 `#name/#unique id/#index...`、row1 列名（首列 `id`）、row2 类型、row3 `*`/`S`、row4 中文说明、row5 起为数据。Go 侧 `internal/design.LoadTable` 按列名取值（不依赖列序），`Tables` 在启动时加载：

| 表 | 用途 |
|---|---|
| `3常量表_BattleConst` | 常量：`hero_on_create`、`mainline_box_time`、`troop_init_num`、`hero_init_attr`… |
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
| `Z主线野外迷雾表_SceneFog` / `Z主线野外传送点表_SceneTeleport` / `Z主线野外NPC表_SceneNpc` | 主线场景交互点（开启消耗/奖励/等级、NPC 交付与奖励及所属区域） |
| `H采集表_Harvest` | 采集物产出与刷新时间 |
| `C场景宝箱配置表_MainlineTreasureBox` | Boss 宝箱（type 1，参数为怪物 ID）与地图宝箱（type 2，参数为区域 ID）的随机掉落组（首列为 `idx`，`LoadTable` 兼容） |
| `D掉落表_ItemRandomPack` | 掉落组：权重行 + `rate#item#num|...`（万分之一概率） |
| `G怪物表_Monster` | 怪物属性/等级/类型/刷新/固定产出/随机掉落组/技能 |
| `L离线收益表_OfflineBenefits` | 离线挂机每分钟收益（按挂机 Boss 分组） |
| `L经验上限表_ExpLimit` | 每日杀怪数区间对应的经验倍率 |
| `C场景区域表_SceneZone` | 场景区域（`mapData` 地图文件、`safeZone` 复活重置） |
| `J角色等级表_PlayerLevel` | 角色升级经验（`expStorer` 使用） |
| `configs/map-server/*.json` | 地图刷怪点 `monster_point` / 采集点 `resource_point`（`internal/design/mapdata.go`，`LoadMapCache` 启动加载；`map.file.path` 配置） |

主线任务/奖励等事件由 `internal/game/task.go` 统一分发（`taskChange{Type, Conditions, TargetNum}`，对应 Java `TaskChange`/`EventBus` 的任务事件；后续玩法模块迁入时直接调用 `emitTaskChanges`）。主线战斗/交互实现集中在 `internal/game/battle.go`、`internal/game/mainline_handler.go`、`internal/game/drop.go`。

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
5. 创号事件：`createPlayer` 成功后调用 `onPlayerCreate`（Java `PlayerCreateEvent`：先 `ThingAdd(hero_on_create)` 赠送默认英雄 1020001，再创建主线编队 + 主线首场景 + `mainline_player.curr_scene=1000`，顺序与 Java 一致）。
6. 道具/货币统一走 `ThingAdd`/`ThingCost`（`internal/game/thing.go`，对应 Java `ThingService`）：按 `Item.kind` 分组到 `thingStorer`，不足时返回对应 TipsCode（金币/钻石/木/肉/矿/背包道具/英雄碎片缺失）；改动后推 `ThingChangeMessage(500002)` 到在线会话（`cmd/gameserver` 启动时通过 `svc.SetPusher` 注入）。
7. 英雄属性：`heroFightingSystem` 对应 Java 各 `AbstractHeroFightingSystem`（当前仅 `HeroFightingService` 完整，训练营/图鉴/装备/邪物为占位），`settleAttr` + `calculateFighting` 用 float32 运算对齐 Java，`hero.panel_attr` 存 `PbBattleAttr` 的 JSON（键为 proto 字段名）。
8. 定时/事件：后续提供 `internal/schedule`、`internal/eventbus`。

## 6. 已知差异 / TODO

- 同一账号的并发消息目前按“会话”串行，尚未按 `playerID` 归并 actor（Java 为每玩家一个 actor）；同号两个连接同时操作时靠 `lockPlayer` 兜底。
- 尚未实现：渠道登录校验、维护白名单、训练营/图鉴/装备/邪物属性系统、`equip`、`player_detail`、`LanguageTips`、其余玩法模块（副本/招募/商店/爬塔/训练营等）handler，以及创号时其余关联表建行。
- 主线战斗/交互（M3-C3）已实现：战斗上下文保存在 `Service.battleCtxs`（进程内存，`battleMu` 保护），仅 MAINLINE 战斗类型迁移，其他 `battleType` 返回 `RequestFailed("战斗类型N暂未迁移")`；`cleanBattle`（离线 30 分钟回收上下文）、主线每日重置（在线玩家）待补。
- 地图宝箱（`boxType=2`）随机掉落组 `501501~501505` 含装备（`Item.kind=300`），装备 Storer 迁移前命中装备组会失败；Boss 宝箱（`boxType=1` 的 400501~ 组）仅含资源/道具/英雄/金币可正常领取。
- 怪物掉落/任务奖励中的角色经验走 `expStorer`（`PlayerLevel` 升级、`OpenFunction` 检查、`ROLE_LEVEL` 任务事件），经验不能作为消耗项。
- 英雄升级/觉醒已实现；`calculateAttr` 在团队属性变化时会重算全部英雄并推 `HeroFightingChangeMessage`，编队战力同步更新并推 `FormationChangeMessage`；`HeroLogger` 战力日志（x1_4_log）与 `GetNewHeroEvent`/`HeroAwakenEvent` 等事件订阅者待对应模块迁入。
- `BagInfoResponse.equips` 暂为空（待装备模块）；资源类 `ItemType` 中招募/村庄/炼狱/日常/周常/成就积分通过 `ResourceRepo` 读取对应模块表。
- `OpenFunction` 的副本条件（type 5）待副本模块迁入；`onFunctionOpen` 已接 `OFFLINE_BENEFITS(10055)`（置 `mainline_player.hang_opened`），其余模块钩子待迁入。
- 改名：敏感词待接入；非首次消耗已接入（`ThingCost` 改名卡）。
- `gaming-agent` 热更能力不复刻。
