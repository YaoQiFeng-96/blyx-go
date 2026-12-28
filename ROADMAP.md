# 重写路线图（Java → Go）

## 目标与原则

1. **协议不动**：继续使用原 `proto/src` 的 55 个 `.proto`，`MessageWrapper{id, proto_id, data}` 二进制帧、消息号（嵌套 `enum Proto { ID = ... }`）完全一致，客户端零改动。
2. **表结构不动**：继续使用现有 MySQL 库（`x1_4_game`、`x1_4_log`、`x1_backstage` 等），Go 服与原 Java 服可以指向同一个库，便于对照和灰度切换。
3. **行为对齐**：每个 handler 以 Java 源码为对照逐行移植，错误码/Tips 文案对齐 `TipsCode`；先只读、后写库；关键数值/结算逻辑配单元测试或与 Java 服抓包 diff。
4. **不搬框架，只搬语义**：不照搬 Netty/Akka/Spring/gaming-db 的实现，用 Go 惯用方式复刻语义（每会话串行邮箱、显式 SQL、显式注册 handler）。
5. **分期交付**：每个里程碑结束时仓库可编译、测试通过、有可运行的验证方式。

## 模块规模（Java 原仓库统计）

| 模块 | Java 文件数 | 说明 | Go 处理方式 |
|---|---|---|---|
| x1-game-server | 506 | 游戏主服（Netty + Spring + Akka） | 重写，工作量最大 |
| x1-backstage | 259 | 管理后台后端（Spring Boot + RuoYi 风格） | 阶段 M5 用 gin 重写 |
| x1-design | 269 | 配置表 Cache（CSV 加载 + 生成类） | 按需逐表迁到 `internal/design` |
| x1-battle | 97 | 战斗（客户端为主，服端校验） | 按需迁 |
| x1-pojo | 64 | 前后台 DTO | 由 proto / 手写 struct 替代 |
| x1-protobuf | 55 | protoc 生成的 Java 类 | 由 `gen/pb`（protoc-gen-go）替代 |
| x1-cross-server | 51 | 跨服进程 | 阶段 M6 |
| x1-simulator / x1-excel-export | 19 | 工具 | 不迁 |
| gaming-ruler | 95 | Netty/Akka/事件总线/定时器/生命周期 | 标准库 + 轻量自研替代 |
| gaming-db | 76 | ORM、自动建表、缓存 | `internal/store` 显式 SQL 替代 |
| gaming-backstage | 69 | 后台框架（权限/日志/接口） | 后台重写时按需实现 |
| gaming-prefab | 56 | 预制工具类（异常/工具/常量） | 按需移植到 `internal/` |
| gaming-agent | 1（+ 字节码增强） | Java agent：热更/埋点 | **放弃**，Go 不支持运行时字节码增强，能力用其他方案替代 |
| 其余 gaming-* | 约 100 | 模拟器/设计工具 | 暂不迁 |

## 里程碑

### M0 工程骨架 ✅
- Go module `github.com/YaoQiFeng-96/blyx-go`、Makefile、`.gitignore`
- `proto/src` 复制 + `scripts/gen-proto.sh`（protoc + protoc-gen-go，生成 `gen/pb` 单一包）
- `internal/config`：properties + `database.db` 解析（对齐 `ApplicationSettings`）
- `internal/logx`：slog
- `internal/store`：MySQL 连接池 + `player` / `server_info` / `forbid_list` 三张表
- `internal/pbmap`：从 protobuf descriptor 读取嵌套 `Proto.ID`，免代码生成注册表
- `internal/protocol`：`MessageWrapper` 编解码

### M1 登录链路 ✅
- `internal/gateway`：WebSocket 服务（可配置读空闲超时）、每会话 inbox + worker 串行处理、在线会话表、异地登录踢人、断开/登出统一收尾
- `internal/session`：连接封装 + 身份（playerID/openID/loggedIn/device/channelData）
- `internal/handler`：handler 注册表（按请求消息类型注册，自动取 proto_id）、`NeedLogin` 校验、`AfterResponse` 顺序推送
- `internal/bizerr`：业务错误 + TipsCode，网关转 `TipsMessage(100001)` 推送
- `internal/game`：`Login` / `EasyLogin` / `Logout` / `ChangeName`（首次免费）
  - 校验服务器 ID、openId 非空、维护/未开服状态、封禁名单
  - 自动创号：昵称随机（读 `M名字随机_NameRandom.csv`，失败回退内置字库）、玩家 ID = `(platformid*10000 + serverId) << 25 + 1..n`
  - 更新 `online/last_login_time/login_ip/...`，登出累计 `daily_online`
- 协议：`LoginRequest/Response(200001)`、`LogoutRequest(200003)`、`LogoutMessage(200004)`、`HeartBeatRequest/Response(200005)`、`ChangeNameRequest/Response(200006)`、`PlayerPushEndMessage(200008)`、`EasyLoginRequest(200013)`、`TipsMessage(100001)`
- `cmd/testclient` 冒烟客户端 + `internal/gateway/server_test.go` 网关端到端测试

**M1 遗留 TODO（随对应模块补齐）**
- 维护/未开服时的后台白名单校验（`PlayerService.isWhite`）
- 渠道登录校验 `difChannelManager.checkLogin`（`channel.identity=other` 时为无操作）
- 创号事件 `PlayerCreateEvent` / 登录事件 `PlayerLoginEvent`（涉及首充、新手背包、主线等模块）
- 登录后各模块 BASE 数据推送（目前只推 `PlayerPushEndMessage`）
- 改名：敏感词校验（`SensitiveUtil` / 渠道 `checkName`）；非首次改名的消耗（改名卡）已在 M3-B 接入
- `PlayerOneToOneService` 的关联表建行（`player_detail`、`bag` 等）
- 玩家 actor 按 playerID 维度归并（目前是“每会话一个 worker”，同号并发登录瞬间由 `lockPlayer` 兜底；后续模块共享玩家内存态时再引入按 playerID 的 actor/mailbox）

### M2 后台 HTTP 兼容层 ✅
- `internal/backstage`：Go 版后台 HTTP 层（默认 9002），对齐 `x1-backstage` 客户端接口（`/api/versionInfo`、`/api/serversList`、`/api/serverInRegion`、`/api/clientLog`、`/api/loginDot`、`/api/playerReport`），直接读写 `x1_backstage` 库
- 返回结构对齐 `ResponseResultAdvice`：`{code:0,message:"SUCCESS",data}`；业务错误 `{code:<TipsCode>,message:<desc + params>,data:""}`
- 游戏服通过 `backstage.url` 异步上报玩家快照（`playerReport`），支持不启 Java backstage 跑通“版本检查 → 服务器列表 → 公告 → 登录界面”
- `cmd/backstage` 独立进程；`configs/backstage.properties` + `configs/backstage.db`

### M3 设计表加载框架 + 玩家基础模块（进行中）

#### M3-A 设计表框架 + BASE 登录推送 ✅
- `internal/design`：通用 CSV 表解析（5 行表头元信息 + 类型行；`#` 字段分隔、`|` 对象分隔，对应 `X1SeparatorDesignParser`），`Tables` 启动加载：
  `BattleConst`、`FunctionOpen`、`HomeProducePool`、`HomeStoreHouse`、`Guide`、`MainlineTask`、`MainlineScene`、`HeroType`、`NameRandom`
- `internal/store/module.go`：`formation` / `home` / `open_function` / `mainline_player` / `mainline_scene` / `hero`（读）/ `training_camp`（读）表访问（JSON 列原样存取，字段名对齐 Java 实体）
- 登录推送注册表（`internal/game/push.go`，对应 `AbstractModuleHandler.InfoPriority.BASE/DETAIL`）：
  - `Formation`：`FormationInfoResponse(1000001)`，缺失的 BattleType(1..11) 按战力自动布阵并建行；`FormationSaveRequest(1000003)` 保存阵容（校验/战力/历史最高）
  - `Home`：`HomeInfoResponse(1500001)`，按 `HomeProducePool` 结算产出池并持久化
  - `Mainline`：`MainlineInfoResponse(400001)`，`mainline_player` 懒建行（首个任务 + 并行任务）、`checkFixTask`、`next_box_time = now + mainline_box_time`；创号时创建首个主线场景并设 `curr_scene`
  - `OpenFunction`：`OpenFunctionInfoResponse(1100001)`，按 `FunctionOpen` 条件（等级/开服天数/主线任务/训练营/主线开启）结算并持久化，`new_open_function_ids`；`FinishGuideRequest(1100003)`
  - `PlayerMoreInfoRequest(200010)`：推 DETAIL 模块 + `PlayerMoreInfoEndMessage(200011)`
- 创号初始化：`onPlayerCreate`（主线首个场景 + `mainline_player`）

#### M3-B 道具/货币 + 英雄 ✅
- `internal/design`：新增 `Item`（道具/资源类型）、`HeroLevel`（等级属性/技能/全局属性）、`SkillLevel`（技能属性/战力）、`HeroAwaken`（觉醒属性）
- `internal/game/thing.go`：`ThingService` 语义（`ThingAdd`/`ThingCost`，合并道具、按 `Item.kind` 分组到 Storer，不足抛对应 TipsCode）：
  - 资源 Storer：金币/钻石（`player.gold/diamond`，含后台上报）、木/肉/矿（`home` 字段 + `HomeStoreHouse` 容量上限 + 露营高级仓库加成）、英雄碎片（新建英雄行/已有英雄加碎片，附带首获 `PbHero`）、背包道具（`bag.id_grid_map`）
  - `ThingChangeMessage(500002)` 推送（接入网关在线会话 `SetPusher`）
  - `PushBag`：`BagInfoResponse(500001)`（DETAIL 推送；背包格子 + 按 `ItemType` 顺序的 12 种货币，装备列表待 equip 模块）
  - 改名非首次消耗 `player_renick_cost`（改名卡，`ThingCost`）
- `internal/game/hero.go` + `battleattr.go`：
  - 属性 ID → `PbBattleAttr` 映射、`settleBaseAttr`/`settleAttr` 结算、`calculateFighting`（`fighting_factor`，float32 运算对齐 Java）、技能战力、`buildAttrCalculator`
  - `heroFightingSystem` 体系：`HeroFightingService` 已移植（等级属性 + 技能 + 觉醒 + 全局团队属性），训练营/图鉴/装备/邪物属性暂为占位（各自模块迁入后补）
  - `HeroListResponse(700001)`（BASE 推送；拥有英雄 + 未激活英雄默认数据，对齐 `HeroService.start()` 预计算）
  - 创号事件：`hero_on_create`（默认 1020001）+ 主线编队初始化 + 主线首场景
- 验收（已 e2e 验证）：现有玩家登录推送英雄列表/背包；新号创号自动获得英雄 1020001（战力 540，面板属性与 Java 一致）、11 个编队全部初始化；二次改名因缺改名卡返回 Tips 500001。

#### M3-C 英雄养成（进行中）
- ✅ 英雄升级 `HeroLevelUpRequest/Response(700002)`：校验英雄存在、取 `HeroLevel(identity, level+1)` 消耗（材料 + 本体碎片）走 `ThingCost`，升级后重算属性
- ✅ 英雄觉醒 `HeroAwakenRequest/Response(700004)`：本体碎片 / 素材英雄品质与碎片校验（700005/700007/700008/700009）、消耗走 `ThingCost`、觉醒等级 +1 重算属性
- ✅ `HeroService.calculateAttr`：团队属性变化时重算全部英雄，否则只重算当前英雄；`HeroFightingChangeMessage(700003)` 推送；`FormationService.listen(SomeHeroFightingChangeEvent)` 同步编队战力并推 `FormationChangeMessage(1000002)`
- ✅ 家园交互 handler：`HomeBuildingActivateRequest(1500002)`（建筑解锁交付 `checkSceneOpening` 累计支付，产出池/仓库解锁）、`HomeProducerLevelUpRequest(1500003)`、`HomeTakeProduceRewardRequest(1500004)`（仓库上限截断、`ThingAdd` 领取）；新增 `NpcBuilding` 建筑表、`ThingEnough`/`ThingCount`
- ✅ 主线战斗 + 主线交互 handler + 任务系统（M3-C3）：
  - 新设计表（`internal/design/battletables.go`）：`SceneFog`、`SceneTeleport`、`SceneNpc`、`Harvest`、`MainlineTreasureBox`（首列为 `idx`，`LoadTable` 兼容）、`ItemRandomPack`、`Monster`、`OfflineBenefits`、`ExpLimit`、`SceneZone`、`PlayerLevel`；地图刷怪数据 `internal/design/mapdata.go`（`LoadMapCache` 读取 `map.file.path` 下 `*.json`，`mainline` 区域按 `monster_point`/`resource_point` × `max_num` 生成精灵/收割物）
  - 掉落/随机奖励 `internal/game/drop.go`：`randomRewards`（按掉落组加权抽行再按 rate/10000 抽道具）、`multiplyRewardFloat`（`(int)(long*float)` float32 语义）
  - 战斗上下文 `internal/game/battle.go`：`battleContext`/`battleTeam`/`battleSprite`，`EnterBattle(300001)`（仅 MAINLINE，其他战斗类型返回“暂未迁移”）、`EnterZone(300002)`、`ZoneInfo(300003)`（安全区重置复活次数并复活英雄、按 `kill_monsters` 移除已击杀 Boss）、`SwitchBattleHero(300101)`、`BattleRevive(300006)`（扣 `mainline_revive_cost`）、`BattleGiveUp(300007)`（主线不允许放弃）、`BattleKillSprite(300008)`（英雄死亡/怪物击杀/掉落/经验/任务事件/Boss 宝箱/开启下一场景推送 `MainlineOpenNextMessage`）、`BattleSettle(300012)`、`BattleRebornSprite(300011)`、`BattleSyncKillMonster(300009)`；`checkBattleEnd`（BATTLING/WAIT_REVIVE/FAIL/ATK_ALL_DEAD_CAMPING）
  - 主线交互 `internal/game/mainline_handler.go`：`FogOpen(400004)`、`TeleportOpen(400005)`、`NpcOpen(400006)`（奖励与英雄自动上阵）、`SetPortal(400007)`、`UsePortal(400008)`、`Harvest(400010)`、`TaskReward(400011)`、`BoxInfo(400013)`、`TakeBox(400014)`（看广告双倍）、`RefreshBox(400015)`、`StartCamp(400016)`、`EndCamp(400017)`、`ChallengeBoss(400018)`、`OpenCampAdv(400019)`、`KillNum(400020)`、`TakeHangReward(400022)`（离线挂机收益 + 经验上限）、`TimeBoxFaraway(400023)`；登出结算露营时长并准备离线挂机（`onMainlineLogout`）
  - 任务系统 `internal/game/task.go`：主线任务容器（当前任务 + 并行任务 + 已完成），各 TaskType 处理器（击杀/交互/迷雾/传送/建筑/收集/资源持有/等级/上阵人数等）、`PlayerTaskChangeMessage(1300001)` 推送、`MainlineTaskReward` 切任务与 `OpenFunction` 检查；各事件源已接入（击杀怪物、迷雾、传送、NPC、家园资源变化、升级、领取宝箱、露营、看广告、编队人数、英雄升级/进阶等）
  - 资源 Storer 补齐：`expStorer`（角色经验 + `PlayerLevel` 自动升级 + `OpenFunction` 检查 + 推送 `PbPlayerExp` + `ROLE_LEVEL` 任务事件）；`OpenFunction` 的 `onFunctionOpen` 钩子接入 `OFFLINE_BENEFITS(10055)` → `mainline_player.hang_opened=true`
  - 验收：`e2e_mainline.sh`（152 项断言）覆盖建号 → 主线任务 10001~10009 全链路（击杀/领奖/NPC/迷雾/采集/资源持有）→ 下一场景开启 → 场景 1001 迷雾/传送/部分交付/传送门 → 露营击杀 58 怪 + 高级修行 → Boss 宝箱（广告双倍）→ 切换英雄/阵亡/复活/超时复活 → 离线挂机奖励 → FAIL 结算 → 挂机时间上限 → 地图宝箱刷新/超时/远离清除等
  - 已知限制：`MainlineTreasureBox` 地图宝箱（type 2）的随机组含装备（kind 300），装备模块迁移前 `TakeBox` 命中装备组会失败（e2e 仅覆盖刷新/信息/超时/清除）；`cleanBattle`（离线 30 分钟回收战斗上下文）与主线每日重置（在线玩家）待补
- 下一步：`equip`（装备 Storer/背包/穿戴/强化，解除地图宝箱装备奖励限制）；`TrainingCampAttrService`/`HandbookFightingService`/`EquipAttrService`/`EvilAttrService` 四个属性系统；`HeroLogger` 战力日志（x1_4_log）；`GetNewHeroEvent`/`HeroAwakenEvent` 订阅者；`cleanBattle` 定时回收与每日重置
- 后续：`bag` 使用道具/快捷购买、`player_detail`、`PlayerSpace`、`LanguageTips`（Tips 文案多语言）
- 后续：创号补齐各 `PlayerOneToOneService` 关联表行（`training_camp`、`equip_wear` 等）

### M4 玩法模块逐个迁移
按客户端功能面板逐模块移植（achievement/arena/chat/dailyWeekly/dayRecharge/dungeon/evil/firstRecharge/friend/goldenpig/handbook/home/loginsign/mail/mainline/openFunction/privilege/promotion/purgatory/rank/recharge/recruit/shop/task/tower/trainingCamp/treasure/village/vip 等）。
- 每迁一个模块：handler + service + model + 事件监听 + 定时任务 + 测试。
- 事件总线：Go 实现轻量 `EventBus`（`internal/eventbus`），对齐 `@Subscribe` 语义。
- 定时任务：`internal/schedule`（cron/每日 5 点重置、每周重置等，对齐 `ScheduleManager` 与 `TimeSetting`）。

### M5 管理后台（backstage）
- Go 重写 `x1-backstage`（RuoYi 风格）+ `gaming-backstage`（鉴权 `.auth/.do/.gate`、权限、操作日志）
- 现有 Vue 前端（`/prod-api`）接口保持兼容
- 渠道登录校验接口按 `issueplatform` 现有模式扩展（37wan/yile/wabo/fushun + 后续 QQ 登录）
- 充值回调、订单、发货、封号、邮件、公告等

### M6 跨服 / 可选
- 重写 `x1-cross-server`（独立进程、独立协议）
- 若不做跨服，可在配置中关闭相关模块（原 Java 服不启 cross 也能跑）

### 明确不做
- `gaming-agent` 字节码热更：Go 静态编译不支持运行时改代码；热更需求改为“重启滚动更新 / 配置热加载”（设计表 CSV 可热加载，代码不支持热替换）。
- 模拟器/Excel 导出等工具模块。
