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
- `PlayerOneToOneService` 的关联表建行（已迁移模块的一对一行已在 M3-C11/C12/C13/C14 创号时建行；未迁移模块的一对一行在各模块迁移时补齐）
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
  - `PushBag`：`BagInfoResponse(500001)`（DETAIL 推送；背包格子 + 按 `ItemType` 顺序的 12 种货币 + 装备列表，装备在 M3-C 补齐）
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
- ✅ 主线战斗/交互 + 任务系统（`6df5a54`）：主线 EnterBattle/EnterZone/ZoneInfo/Kill/Switch/Revive/Settle/GiveUp/Reborn、Fog/Teleport/NPC/Portal/Harvest/TaskReward/BoxInfo/TakeBox/RefreshBox/StartCamp/EndCamp/ChallengeBoss/OpenCampAdv/KillNum/TakeHangReward/TimeBoxFaraway；主线任务容器与处理器、掉落/经验/怪物刷新、地图宝箱、离线挂机（e2e_mainline 152 项）
- ✅ 装备模块 `M3-C4`：
  - 设计表：`Equip`（首列 `equipId`，`LoadTable` 兼容）、`EquipRate`、`EquipattrStash`、`EquipSuitAttr`、`QuickBuying`
  - `internal/store`：`equip`、`equip_wear` 表读写；`EquipLogRepo` 写入 `x1_4_log.equip_log_YYYYMM`（`cfg.LogMySQLDSN`，按月建表）；新增 `IsNoSuchTable`
  - `internal/game/equip.go`：`EquipService.create`（`appraise=0` 获取时自动鉴定 + 随机词条/评分，`verifyEquip` 对齐 `DropUtil.randomDrop` 权重与 float32 评分）、`EquipAttrService`（穿戴中装备词条/基础属性/套装加成 + `settleBaseAttr`，已接入 `heroFightingSystems` 替换占位）、`EquipWearService`（懒建 `equip_wear`）、`EquipStorer`（kind 300；每件生成实例 + `ThingChangeMessage` 附带 `PbEquip`，200 上限校验，add/delete 写装备日志）
  - Handler：`EquipChangeRequest(1200003)`（换装/替换/校验 1200009/1200002/1200005/1200010）、`EquipVerifyRequest(1200004)`、`EquipLockRequest(1200005)`、`EquipOneClickRequest(1200006)`（逐部位最高分、无变化返回空）、`EquipSalvageRequest(1200007)`、`EquipBatchSalvageRequest(1200008)`（跳过穿戴/锁定/未鉴定），分解奖励 `NoticeTips`，触发 `WEAR_EQUIP`/`SALVAGE_EQUIP` 任务事件，`calculateAllHeroAttr` 重算全英雄并同步编队战力/装备战力
  - 推送：`EquipWearInfoResponse(1200002)` DETAIL 推送；`BagInfoResponse.equips` 补齐；`ThingAddCause` 传递 GameCause/remark 写日志（主线各奖励已接入对应 cause）
  - 验收：e2e_equip.sh 111 项通过（地图宝箱掉落装备、鉴定词条校验、锁/换装/替换/一键/单件与批量分解、套装 2 件属性精确增量、装备日志、DETAIL 推送）
  - TODO：装备超 200 上限时 Java 走邮件 `MailTemplate.EQUIP_LIMIT`（已于 M4-A 接入溢出发邮件）；`PrivilegeNormal.isEquipSalvageDouble` 分解翻倍已于 M4-F 接入（`privilege_normal.datas[3]` 存在时按 `privilege_normal_equip_salvage` 向上取整）；`EquipHandler.godFinger`/GM 删除未迁
- ✅ 训练营模块 `M3-C5`：
  - 设计表：`TrainingGeneralCamp`（按 id 累加 `levelAttr`）、`TrainingExpertCamp`（type 1 行按 BattleAttr buff 累加 `levelAttr`，非 type 1 为 null，与 Java `loadAfterAllReady` 一致）
  - `internal/store`：`training_camp` 完整读写（`Get/Insert/Update`，JSON 字段语义对齐 Java 实体，`daily_time` 懒建时取当前时间）
  - `internal/game/trainingcamp.go`：`getTrainingCampEntity`（懒建行）、`TrainingCampAttrService`（普通 + 高级训练营属性并入团队属性并 `settleBaseAttr`，已接入 `heroFightingSystems` 替换占位）、`TrainingCampActivate`（普通 1 / 高级 2：等级校验 `900002`、`ThingCost` 扣消耗、高级 type 3 重算 `maxPeoples`、type 2 检查并推送新功能、升级后 `calculateAllHeroAttr`、触发 `TrainingCampUpLevelEvent` 的 `TRAININGCAMP_UP_LEVEL` + `TROOP_NUM` 任务事件）
  - Handler：`TrainingCampActivateTalentRequest(900002)`；DETAIL 推送 `TrainingCampInfoResponse(900001)`（`max_peoples + troop_init_num`）；`Formation` 上限与 `FunctionOpen` 条件 type 3 改用 `training_camp` 实体
  - `GameCause` 新增 `CAMP_ACTIVATE_TALENT(900001)`；`TipsCode` 新增 `COST_IS_EMPTY(900001)`/`LEVEL_NOT_ENOUGH(900002)`
  - 验收：e2e_tc.sh 108 项通过（懒建行、普通/高级逐级激活与消耗、等级不足/消耗不足/满级/非法类型错误码、累计属性与高级非 type1 属性清空对齐 Java、atkRate/hpRate float32 缩放、maxPeoples 重算、TROOP_NUM/TRAININGCAMP_UP_LEVEL 任务事件、10055 功能开启、DETAIL 推送）
  - TODO：训练营 `daily_time` 的每日重置逻辑 Java 已注释（无行为）；无
- ✅ 图鉴模块 `M3-C6`：
  - 设计表：`HandbookCatalog`（按 type 分组）、`HandbookIdentity`（catalog/suit 索引）、`HandbookLevel`（quality/upType/level 索引，attrs 为该等级总属性）、`HandbookSuit`、`HandbookProcessor`（首列 `level`，`LoadTable` 兼容）
  - `internal/store`：`hand_book` 表读写（`book_details` JSON map / `suits` JSON 数组与原 Java 格式一致，`pid+identity` 唯一键）
  - `internal/game/handbook.go`：`getHandbookEntities` 按图鉴类型懒建行；`HandbookFightingService`（元素当前等级属性 + 已激活套装属性并入团队属性，已接入 `heroFightingSystems` 替换占位）；`HandbookLevelUp`（英雄图鉴 upType1 校验英雄等级、upType2/怪物图鉴消耗元素道具；类型 3/4 Java TODO 无操作）、`HandbookTakeReward`（总览进度奖励，`ThingAdd` NORMAL 推送；超出奖励表时按 Java `getOrThrow` 返回 DesignNotFound）、`HandbookIdentityReward`（领取元素奖励并累加总览积分）、`HandbookSuitActive`（校验套装全部元素已激活后记录并重算属性）
  - Handler：`HandbookLevelUpRequest(3900002)`、`HandbookTakeRewardRequest(3900003)`、`HandbookIdentityRewardRequest(3900004)`、`HandbookSuitActiveRequest(3900005)`；DETAIL 推送 `HandbookInfoResponse(3900001)`
  - `GameCause` 新增 `HANDBOOK_LEVEL_UP(3900001)`/`HANDBOOK_REWARD(3900002)`/`HANDBOOK_SUIT(3900003)`；`TipsCode` 新增 `ERROR_PARAM(200013)` 与 `HANDBOOK_*` 3900001..3900009
  - 验收：e2e_hb.sh 91 项通过（懒建三行、英雄/怪物图鉴升级与消耗、等级不足/英雄未拥有/元素不属于图鉴/满级/道具不足/参数错误、元素奖励与重复领取/未升级、总览积分奖励与钻石发放、套装未满足/激活/重复激活、图鉴属性与套装属性精确面板增量、DETAIL 推送、JSON 落库格式）
- ✅ 妖录/炼妖模块 `M3-C7`：
  - 设计表：`EvilCatalog`（identity+level 索引，末阶 `costBody=0` 表示满级）、`EvilType`（`identity` 首列，`LoadTable` 兼容）、`EvilSuit`（suitId 分组，档位 `suitNum` 递增）、`EvilSoul`（按品质降序排序列表对齐 `EvilSoulCache.getSortList`）
  - `internal/store`：`evil`（pid+identity，level/fragment）、`evil_furnace`（`speed_up_time`、`refine_detail` JSON 数组 `{identity,startTime,endTime}`，懒建行 `[]`）
  - `internal/game/evil.go`：`EvilAttrSystem`（已接入 `heroFightingSystems` 替换占位：每个妖傀当前阶级属性 + 按系列拥有数量取满足的最高一档套装属性，`settleBaseAttr`）；`EvilStorer`（kind 400：首次获得插入 `level=1, fragment=num-1` 并 `calculateAllHeroAttr`，重复获得累加碎片，消耗扣碎片）；`EvilSpeedUpStorer`（kind 600：`speed_up_time` 增减 `kindParam * num` 分钟）
  - Handler：`RefineEvilSoulRequest(2500002)`（满炉校验、消耗妖魂入队、按前一位置结束时间顺延）、`RefineEvilRewardRequest(2500003)`（位置/未结束校验、固定 + 权重 `randomDrop` + 随机 `randomIn10000Ratio` 奖励、`ThingAdd` SLIENT 回执、移除位置）、`RefineEvilOnclickRequest(2500004)`（按品质降序从背包补满剩余位置，一次 `ThingCost`）、`RefineEvilUpLevelRequest(2500005)`（校验妖傀存在/满级、消耗本体碎片、升级后 `calculateAllHeroAttr`）、`RefineEvilSpeedUpRequest(2500006)`（加速当前 0 / 全部 1，加速卡分钟数 + 不足部分按 `evil_speed_cost` 钻石 `ceil(分钟/60)` 购买，`speedUpTime` 与队列时间重算与 Java 一致）
  - 推送：`RefineEvilInfoResponse(2500001)` DETAIL 推送
  - `GameCause` 新增 `EVIL_*` 2500001..2500006；`TipsCode` 新增 `EVI_*` 2500001..2500007/2500009/2500010
  - 验收：e2e_evil.sh 126 项通过（创号获得妖傀与属性、升级与碎片不足/满级/未知 ID、套装 12/13 件档位替换与再计算、炼妖排队/一键补位/品质排序、领奖回执与妖录首次插入/碎片累加/背包奖励、加速当前/全部之纯加速卡/混合购买/纯钻石，DETAIL 推送）
  - 备注：原版 `server-csv/1道具表_Item.csv` 缺少妖魂道具 2001101..2001103、妖魂奖励 2002001、加速道具 2006005 的道具行（Java 在同配置下也会 `DesignNotFound`），e2e 使用临时 CSV 副本补齐这些行并固定妖魂奖励做确定性断言
- ✅ 战力日志 / 定时清理 / 主线每日重置 `M3-C8`：
  - `internal/store`：新增 `HeroFightingLogRepo`（`x1_4_log.hero_fighting_log_YYYYMM`，表不存在自动建表；字段对齐 `NumberThingLog` + `hero_id`，`owner_name` 与 Java `HeroLogger` 一致不赋值写 NULL）
  - `internal/game/hero.go`：`calculateAttr` / `calculateAllHeroAttr` 透传 `GameCause` 与 `remark`（单体默认 `"by"+identity`、全体默认 `""`）；`afterHerosFightingChange` 推送后写 `HeroFightingLog`（每个变化英雄一行：`delta/curr/thing_id/thing_name/game_cause/game_cause_text/remark/time`），全部调用点补齐 cause（升级 700002、觉醒 700003、训练营 900001、图鉴 3900001/3900003、装备 1200001、妖傀 2500003/ThingAdd cause）
  - `internal/game/mainline.go`：`loadMainlinePlayer` 对齐 `PlayerOneToOneResetableService.getEntity`，`now > daily_time` 时把 `daily_time` 推进到下一个 05:00（`nextDayOTime`）并清零 `camp_time`/`camp_adv_num`/`kill_num`/`treasure_num`
  - `internal/schedule`：新增轻量 `Manager.AddLoop`（初始延迟 + 固定间隔，panic recover），`cmd/gameserver` 启动 `MainlineTimer-清理主线战斗`（初始立即执行，间隔 10 分钟，可用 `-clean-interval` 覆盖用于测试）；`Service.CleanBattle` 对齐 `MainlineBattleProcessor.cleanBattle`：跳过在线玩家，离线 `last_logout_time + 30min < now` 时移除主线战斗上下文并清 curr 上下文，日志 `玩家离线后回收战斗上下文`
  - `cmd/gameserver`：`SetOnlineChecker` 注入网关 `OnlineSession` 判断在线
  - 验收：e2e_m3d.sh 30 项通过（战力日志升级/训练营/装备三行字段与 cause/remark/owner_name NULL、每日重置跨天清零与同日不变、cleanBattle 在线跳过/离线回收后 400011/近期登出保留、服务端日志干净）
- ✅ 背包道具使用 / 快捷购买 `M3-C9`：
  - 设计表：新增 `L礼品组_GiftGroup`（type+groupId 分组按文件顺序，`fixationReward`/`randomReward`/`optionReward`）
  - `internal/game/bag.go`：`giftGroupRewardByGiftID`（type 必须为 1；按等级取最后一行 `level <= 玩家等级`，遇更高等级 break；奖励 = 固定奖励 + `randomIn10000Ratio` 随机）；`BagUseItem`（按 `Item.useType` 分派：1 随机礼包 / 2 自选礼包，其余 `BAG_ITEM_CANT_USE 500005`；随机礼包 `useData` 为 giftId，按数量循环取礼品组并 `ThingCost` + `ThingAdd`；自选礼包 `useData` 为 groupId，匹配 `optionReward` 中 `thingId == option`，`multiplyReward` int 乘法后 `ThingCost` + `ThingAdd`；缺失配置/选项/等级不满足分别 `DesignNotFound 10001` / `BAG_GIFT_CONFIG_ERROR 500006`）；`BagQuickBuying`（`num<=0 -> ERROR_PARAM 200013`，`multiple = ceil(float32(num)/cfg.num)`，消耗 `cfg.cost * multiple`，奖励 `cfg.num * multiple`）
  - `AutoUseItemStorer`（ItemKind 500）：获得自动使用礼包时按玩家等级与 `kindParam` 展开 `GiftGroup(type 1)` 每份奖励，再以 `NoticeNo` + remark `来自道具：<id>#<num>|...` 调 `ThingAddCause`，外层回执返回实际奖励并入外层推送（`ItemLog` 日志未迁，暂不写）
  - Handler：`BagUseItemRequest(500003)`、`QuickBuyingRequest(500004)`
  - `GameCause` 新增 `BAG_AUTO_USE_ITEM(500001)`/`BAG_RANDOM_USE_ITEM(500002)`/`BAG_OPTION_ITEM(500003)`；`TipsCode` 新增 `ITEM_TYPE_NOT_USE(500003)`/`BAG_OPTION_ITEM(500004)`/`BAG_ITEM_CANT_USE(500005)`/`BAG_GIFT_CONFIG_ERROR(500006)`/`BAG_FULL(500007)`
  - 验收：e2e_bag.sh 50 项通过（随机/自选礼包、固定+随机奖励、自动使用礼包嵌套展开、等级档位选择、快捷购买 ceil 份数与消耗奖励、参数/配置/道具不足/钻石不足错误码、背包推送）
- ✅ 事件总线 / 限时礼包 `M3-C10`：
  - `internal/eventbus`：泛型同步 `Bus`（`Subscribe[T]` 按注册顺序调用、`Post[T]` 同步分发，handler panic 记日志不中断，对齐 Java `EventBus` + `EventDispatcher.executeIn`）；`internal/game/events.go` 定义 `PlayerUpLevelEvent`/`CostGoldEvent`/`HeroUpLevelEvent`/`HeroAwakenEvent`/`GetNewHeroEvent` 并注册 ITaskEvent 监听（`PlayerUpLevelEvent -> ROLE_LEVEL`、`HeroUpLevelEvent -> HERO_UP_LEVEL + HERO_REACH_LEVEL`）
  - 触发点：玩家升级（`expStorer`）发 `PlayerUpLevelEvent`、英雄升级/觉醒发 `HeroUpLevelEvent`/`HeroAwakenEvent`、`heroStorer` 首次获得英雄发 `GetNewHeroEvent`、金币消耗（`goldStorer.doCost`）发 `CostGoldEvent`；`MainlineTaskRewardEvent` 在 Java 中只有监听者从未 `post`，保持一致不发送
  - 设计表：新增 `P1005限时礼包_XianShiLiBao`（id/type/chargeProductId/vipLevel/condition/diffReward/countdown，按 type 分组按文件顺序）
  - `internal/store`：`p1005_xian_shi_li_bao`（`XianShiLiBaoRepo` 列表/插入/按 id 删除/更新 buy）与 `p1005_xslb_player`（`XianShiLiBaoPlayerRepo`，`daily_limits`/`life_limits` JSON map）
  - `internal/game/xianshilibao.go`：`getXslbPlayerEntity`（懒建行 + 每日重置：`now > daily_time` 时推进到下一个 05:00 并清空 `daily_limits`，新建行同样立即推进）；`xslbActiveGifts`（删除 `end_time <= now` 的过期礼包并按 giftId 索引）；`checkXianShiLiBaoGiftConditions` 对齐 `XianShiLiBaoService.checkGiftConditions`（vipLevel 门槛；type1 等级/type2 指定英雄等级/type3 主线已完成任务/type5 金币低于阈值/type6 通天塔(TODO 未迁移)/type7 主线全死次数/type8 仙玉低于阈值/type9-12，lifeLimits 为终生各一次、type5/7/8 dailyLimits 每日上限 3/1/3 按 type 计数）；`addXianShiLiBao` 入库并推送 `XianShiLiPushDetailMessage(2100502)`；`PushXianShiLiBao` 为 DETAIL 推送 `XianShiLiBaoInfoResponse(2100501)`（过滤过期/已购买，`game.arraign.type=true` 且 IOS 设备返回空）
  - 订阅：`PlayerUpLevelEvent -> LEVEL`、`HeroUpLevelEvent`/`GetNewHeroEvent -> HERO_LEVEL`、`CostGoldEvent -> GOLD`；`config.GameArraignType` 读取 `game.arraign.type`
  - 验收：e2e_xslb.sh 62 项通过（创号 GetNewHeroEvent 建 xslb_player 且 daily_time 推进 05:00；主线任务发英雄触发 HERO_LEVEL 礼包 99020、推送与 30 分钟有效期；英雄升级触发 99021 与 life_limits；玩家升级触发等级礼包 99010 且 vip 门槛 99012 不触发；过期礼包在下一次事件删除；life 上限阻止过期后再触发；更信息只返回有效礼包并过滤已购买/过期；金币消耗触发 type5、每日上限 3 与过期重建；xslb_player 每日重置清空 daily_limits；服务端日志干净）
  - 未迁：`XianShiLiBaoRechargeService`（已于 M4-H 接入充值商品类型 `XIAN_SHI_LI_BAO` 直购校验/发货）、塔/副本/招募/主线死亡等事件的礼包监听（黄金猪阵亡监听已于 M4-G 接入，VIP 升级监听已于 M3-C12 接入）、type 6 通天塔层数判断
- ✅ Tips 多语言 / 兑换码 / 玩家杂项 `M3-C11`：
  - 设计表：新增 `YLanguageTips_LanguageTips`（按 `langId` 索引，`Lookup(language, langId)` 对齐 `LanguageTipsCache.getText`：`language=="en"` 取 `en`，否则 `cn`，缺失返回 `ok=false`；`GetText` 缺失回退 `langId` 字符串）与 `D兑换码礼包表_GiftCode`（id/name/startTime/endTime/rewards）
  - 网关 Tips 文案：`gateway.Server.SetTipsText` 注入 `LanguageTips.Lookup(cfg.Language, code)`，`TipsMessage.dev_tips` 对齐 `TipsHelper.onException`；`bizerr.Error.WithText` 自定义文案保留（用于未迁移功能的诊断），其余业务错误未命中表时回退内置中文；`bizerr` 新增 `CODE_UNUSABLE(210001)`/`CODE_NOT_FOUND(210002)`/`CODE_USED(210003)`/`CODE_USE_SAME_TYPE(210004)`/`CODE_EXPIRE(210005)`
  - `internal/store`：`player_detail`（`PlayerDetailRepo`，`chat_cds` JSON，懒建/创号建行）；`internal/game/player_detail.go` `getPlayerDetailEntity` 对齐 `PlayerOneToOneService.createWhenNull`，`onPlayerCreate` 创号时建 `player_detail` 行（`chat_cds={}`）
  - `internal/game/playerspace.go`：`GiftCodeUse` 对齐 `PlayerSpaceHandler.useCode`：表单 POST `backstage.url + /api/canUseCode`（`channelId`=CreateChannel、`code`、`playerId`、`playerName`=nick，`application/x-www-form-urlencoded`）；连接失败/非 2xx → `CODE_UNUSABLE`；返回 JSON `{giftConfigId,tipsCode}`，tipsCode 1/2/3 → `CODE_NOT_FOUND`/`CODE_USED`/`CODE_USE_SAME_TYPE`；JSON 解析失败/null → `REQUEST_FAILED`；`GiftCode` 配置缺失 → `DesignNotFound`；`startTime/endTime` 按 Java 宽松 `yyyy-MM-dd` 本地零点解析（`2024-1-1` 与 `2024-01-01` 均可，空/非法回退当前时间），`now` 不在闭区间 → `CODE_EXPIRE`；奖励 `ThingAddCause(..., NORMAL, GIFTCODE_USE)`（`GameCause` 新增 `GIFTCODE_USE(210001)`）
  - Handler：`GiftCodeUseRequest/Response(210001)`（PlayerSpace）；`testclient` 新增 `giftcode:<code>` 与 210001 打印
  - 验收：e2e_m3c11.sh 31 项通过（mock backstage HTTP 服务校验表单字段/路径/方法/Content-Type；成功奖励金币+100 仙玉+5 与 `ThingChangeMessage` showType=2；tipsCode 1/2/3、未知/空兑换码、配置缺失、过期/未开始日期、HTTP 500、非法 JSON、`null` 响应各错误码与中文 DevTips；`game.language=en` 时 DevTips 取英文列（为空）；创号建 `player_detail.chat_cds={}`；日志无 ERROR/panic）
  - 未迁：后台 `/api/canUseCode` 的 Go 管理后台实现（当前由原 Java backstage 或 mock 提供，M5 迁移）；聊天冷却已由 M4-D 聊天模块接入 `player_detail`（内存态对齐 Java JvmCache）
- ✅ 登录豪礼 / 签到 / VIP 经验 `M3-C12`：
  - 设计表：新增 `LoginGift`（`D登录豪礼表_LoginGift`：id/reward 单奖励/bigGift）、`SignGift`（`Q签到表_SignGift`：id/reward）、`Vip`（`VIP配置表_Vip`：首个 `level` 列、needExp/privilege/rewards/currentPrice）
  - `internal/store`：`login_sign`（`LoginSignRepo`，GET/INSERT/UPDATE，`take_*_reward` char(5) bool）；`internal/game/player_detail.go` 同批在 `onPlayerCreate` 创建 `login_sign` 行
  - `internal/game/loginsign.go`：`getLoginSignEntity` 对齐 `PlayerOneToOneResetableService.getEntity`（缺行建行后第二次 `time.Now()` 立即触发每日重置：`daily_time=nextDayOTime` 即下一个 05:00、`sign_day >= SignGift 行数` 归零、清空 `take_login_reward`/`take_sign_reward`）；`PushLoginSign` DETAIL 推送 `LoginSignInfoResponse(3300001)`（`open_server_day`：未领=login_day+1/已领=login_day；`can_sign_day`：未签=sign_day+1/已签=0）；`LoginSignTakeLoginReward`（重复领 `LOGINSIGN_LOGIN_REWARD_TOOK 3300001`、无更多天 `LOGINSIGN_LOGIN_REWARD_MAX 3300003`、`ThingAddCause(..., TIPS, LOGINSIGN_LOGIN=3300001)`）；`LoginSignTakeSignReward`（重复签 `LOGINSIGN_SIGN_REWARD_TOOK 3300002`、先更新行再取 SignGift 配置，配置缺失对齐 Java NPE → `REQUEST_FAILED 10002`、奖励 `ThingAddCause(..., NORMAL, LOGINSIGN_SIGN=3300002)`；`take_sign` 响应默认 false）
  - `internal/game/vip.go`：`vipExpStorer`（ItemKind.VIP/道具 7）对齐 `PlayerVipExpStorer`：`player.vip_exp += total`，按 `Vip` 表 `needExp > 0 && vipExp >= needExp` 循环升级扣经验；升级时发 `PlayerVipUpLevelEvent`（`events.go` 新增）并携带 `PbPlayerVipExp`；`player_exp_log` 日志未迁
  - `PlayerVipUpLevelEvent` 订阅：`XianShiLiBaoService.listen(PlayerVipUpLevelEvent)` → `checkXianShiLiBaoGiftConditions(..., XSLBTypeAll)`（ALL 扫描全表并按其自身 type 规则判定，如仙玉不足触发 type 8 礼包）
  - Handler：`LoginSignTakeLoginRewardRequest/Response(3300002)`、`LoginSignTakeSignRewardRequest/Response(3300003)`；`testclient` 新增 `loginreward`/`signreward` 与 3300001/3300002/3300003 打印
  - 验收：e2e_loginsign.sh 47 项通过（创号建 login_sign 行并推进 05:00；领取登录奖励 TIPS 推送/金币+300/重复领 3300001；签到 NORMAL 推送/仙玉+20/重复签 3300002；跨日重置清空两个标记并推进 05:00；登录第 2 天发放英雄 1040007#50 且 GetNewHeroEvent 触发 type2 礼包 20007；签到第 2 天金币+200；第 3 天 VIP 经验 60 升 VIP1 并触发 ALL 扫描 type8 礼包 80001/daily_limits 8=1；sign_day=28 跨日归零；无 daily_time 重置时越界 10002 且行先更新；日志无 ERROR/panic）
  - 未迁：VIP 模块其余部分（`VipInfoResponse` DETAIL 推送、`buyVipGift`、`VipService.boostRate/boostTimes` 特权加成、`privilege_boost` 表读写；已于 M3-C13 补齐）；`player_exp_log` 日志
- ✅ VIP 特权加成 / 等级礼包 / 信息推送 `M3-C13`：
  - 设计表：新增 `PrivilegeBoost`（`VIP特权表_PrivilegeBoost`：首列 `type`/name/privilege `keyv[]`）与 `PrivilegeBoostType`（`VIP特权加成类型表_PrivilegeBoostType`：首列 `type`/path `int[]`；`design.LoadTable` 首列识别增加 `type`）；`Get/All` 索引与 Java Cache 一致
  - `internal/store`：`privilege_boost`（`PrivilegeBoostRepo`，Get/INSERT/UPDATE；`privilege_list`/`vip_gift` 为 JSON int 数组）；`internal/game/vip.go` `getVipEntity` 对齐 `VipService.getEntity`（缺行插入 `[]`/`[]`，重复键回读），`onPlayerCreate` 创号时建行
  - `VipInfoResponse(3100001)` DETAIL 推送（priority DETAIL order 80 `PushVip`）：`privilege_id`/`vip_level_gift` 来自行 JSON，`boosts` = 玩家 VIP 等级 `Vip.privilege` 的 `PbKeyV` + 每个已开通特权 `PrivilegeBoost.privilege`；配置缺失 → `DESIGN_NOT_FOUND`
  - `VipBuyGiftRequest/Response(3100002)` 对齐 `VipHandler.buyVipGift`：`player.vip_level >= req.vip_level` 否则 `VIP_LEVEL_NOT_ENOUGH(3100001)`；`vip_gift` 已含该等级 → `VIP_GIFT_ALREADY_BOUGHT(3100002)`；`Vip.Get(level)` 缺失 → `DESIGN_NOT_FOUND(10001)`；`ThingCost` 仙玉（ItemType.DIAMOND thingId 2）`currentPrice` 静默推送；写入 `vip_gift` 后 `ThingAddCause(cfg.Rewards, NORMAL, VIP_BUY_LEVEL_GIFT=3100001)`
  - `boostRate(pid, VipFuncType, causeCode)` 对齐 `VipService.boostRate`：`PrivilegeBoostType.Get(funcType)` 缺失返回 0；`path` 非空且不含 `causeCode` 返回 0（先于玩家/VIP 配置读取）；否则累加 `Vip(level).privilege` + 已开通 `PrivilegeBoost.privilege` 中 key 匹配的 value，`/ 10000.0`（float32）；`getOrThrow` 缺失 → `DESIGN_NOT_FOUND`；`boostTimes` 同口径实现（无 path 过滤，供后续黄金猪等模块）
  - 接入 `GoldStorer`/`PlayerExpStorer`：`total = int64(float32(total) * (1 + boostRate))`（金币 `MAINLINE_GOLD_RATE=101`、经验 `MAINLINE_EXP_RATE=102`）；金币回执保持原始未加成奖励列表（Java `RewardReceipt(rewardThings)`），经验回执使用加成后的 total；`bizerr` 新增 `VIP_LEVEL_NOT_ENOUGH(3100001)`/`VIP_GIFT_ALREADY_BOUGHT(3100002)`，`GameCause` 新增 `VIP_BUY_LEVEL_GIFT(3100001)`
  - Handler：`VipBuyGiftRequest/Response(3100002)`；`testclient` 新增 `vipbuy:<level>` 与 3100001/3100002 打印
  - 验收：e2e_vip.sh 48 项通过（临时 CSV：VIP0 特权 `101#10000|102#10000`、新增特权 10003 `101#2500|102#5000`、101 path 追加 3300002；创号建 privilege_boost 行 `[]`/`[]`；VipInfoResponse boosts 随 VIP 等级与已开通特权变化；vipbuy 等级不足 3100001/仙玉不足 200007/购买成功扣 188 仙玉+奖励推送 `[6 x300,1 x1000,5 x600]`+vip_gift `[1]`/重复 3100002/缺配置 10001；签到第 2 天金币 200×2.25=450 且推送保持 200；登录奖励 cause 3300001 不在 path 金币+300 原样；主线击杀经验 8×2.5=20 且推送用加成值；VIP 经验 60 升 VIP1 后 boosts 更新；删行后懒重建；boostRate 缺 Vip/PrivilegeBoost 配置 10001 且行先更新；日志无 ERROR/panic）
  - 未迁：`player_exp_log` 日志；`boostTimes` 调用方（黄金猪 GOLD_PIG_TIME=103 待黄金猪模块迁入）；家园产出加成（110/111/112）等其余 VipFuncType 随对应模块接入；`privilege_boost.privilege_list` 的开通来源（特权系统模块未迁）
- ✅ 创号关联表建行（`PlayerOneToOneService.createPlayerDatas` 对齐）`M3-C14`：
  - `internal/game/mainline.go` `onPlayerCreate` 新增 `createPlayerOneToOneRows`：在 `PlayerCreateEvent`（hero_on_create / 首编队 / 首场景）之前创建已迁移模块的一对一行：`player_detail`（`chat_cds={}`）、`login_sign`（每日重置推进 05:00）、`privilege_boost`（`[]`/`[]`）、`bag`（`id_grid_map={}`）、`equip_wear`（`wearing={}`）、`evil_furnace`（`refine_detail=[]`）、`hero_troop`（空 `troop_attr` JSON）、`home`（`store_lv=0`、资源 0、`producers={}`、`building_opening={}`）、`open_function`（`function_ids=[]`、`guides={}`，登录后按原逻辑开启初始功能）、`training_camp`（`level/expert_level/max_peoples=0`、`daily_time=now`）、`p1005_xslb_player`（`daily_limits={}`/`life_limits={}`、`daily_time` 推进 05:00）；`mainline_player`/首场景/首编队/默认英雄仍由后续步骤创建
  - 未迁移模块的一对一行（arena_player、dungeon、p1007_qi_ri_mu_biao、purgatory、rank_player、tower、village 等；`mail_player` 已于 M4-A 接入，`daily_task`/`weekly_task` 已于 M4-B 接入，`achievement` 已于 M4-C 接入，`privilege_normal` 已于 M4-F 接入，`golden_pig` 已于 M4-G 接入，`recharge_player` 已于 M4-H 接入，`first_recharge`/`day_recharge` 已于 M4-I 接入，`recruit` 已于 M4-J 接入）在各模块迁移时按其 `createWhenNull` 补齐并在 `createPlayerOneToOneRows` 接入；`shop_player` 是 OneToMany (pid, shop_id) 表，由 M4-E 的 ExchangeShop DETAIL 推送/兑换按需懒建，不在创号建行
  - 测试脚本：所有 e2e 清理循环与孤儿清理统一为已迁移 pid 表全集（formation/home/open_function/mainline_player/mainline_scene/hero/hero_troop/training_camp/hand_book/bag/equip/equip_wear/evil/evil_furnace/p1005_xslb_player/p1005_xian_shi_li_bao/player_detail/login_sign/privilege_boost/mail_player/daily_task/weekly_task/achievement/shop_player/privilege_normal/golden_pig/recharge_player/first_recharge/day_recharge）；`cleanup_logs.sh` 清理并统计全部孤立行（含 `mail` 按 receiver 清理、`recharge` 按 player_id 与 `player_recharge_log` 按 pid 清理、`mail_log_`/`equip_log_` 日志孤儿）；e2e 各脚本按 pid 清理 `recharge` 与 `x1_4_log.player_recharge_log`；e2e_m2 清理链同步补全
  - 验收：e2e_create.sh 45 项通过（创号后各一对一行存在且默认值正确、mainline_player/mainline_scene/hero/formation 就绪；登录任务推送与 DETAIL 推送 Bag/EquipWear/TrainingCamp/Home/OpenFunction/LoginSign/Vip/DailyWeekly/Achievement 正常；重登行数不重复；删除 bag/equip_wear 后懒重建 `{}`；日志无 ERROR/panic；清理后已迁移 pid 表孤儿行 0）
  - 未迁：上述未迁移模块的创号行；`player_exp_log` 等日志表
- 下一步：继续 M4 玩法模块（`recruit`、`village`、`purgatory` 等；迁移各模块时一并接入其 `createWhenNull` 创号行）

#### M4-D 聊天模块 ✅
- `internal/store/chat.go`：`chat_world` 表 `ChatWorldRepo.Insert`（自动 id、`insert_time` 秒级、`doubt` char(5) `false`）
- `internal/game/chat.go`：
  - `sensitiveMatcher` 对齐 `SensitiveUtil`（`SensitiveService.start` 从 `M敏感词库表统计_SensitiveWords.csv` 加载，首字分组 + 后缀去重 + 长度降序，`has` 去空白后返回首个最长敏感词；`matchAnyPattern` 无正则模式恒 false → `doubt=false`）；`internal/game/chat_test.go` 单测
  - `chatState`：世界频道历史队列（上限 100，启动不读库，对齐 `hisChatDatas`）与 `player_detail.chat_cds` 冷却表（首次从库读入、`markChatCd` 写 `now+30000` 但不回写库，对齐 Java JvmCache 未 update）
  - `ChatChannelInfo(3600001)`：频道 1 返回历史 + `getChatCd`；频道 2 跨服（M6）无响应；其余 `CHAT_CHANNEL_MISS(3600002, channel)`
  - `ChatSend(3600002)`：敏感词 `CHAT_HAS_SENSITIVE(3600001)`；频道 1 写 `chat_world`、组装 `PbChatData`（`time=insert_time` ms）、追加历史并 `pushToAll` 推 `ChatToMessage(3600003)`（doubt 仅本人）；频道 2 不推送（M6）；`markChatCd` 返回 `ChatToResponse{channel, chat_cd}`
  - `SetBroadcaster`/`pushToAll` 对应 `PlayerContextManager.pushAll`；`gateway.Server.BroadcastPush` 向全部在线会话广播，`cmd/gameserver` 注入
- `internal/bizerr`：`CHAT_HAS_SENSITIVE(3600001)`/`CHAT_CHANNEL_MISS(3600002)`；Handler：`ChatChannelInfoRequest(3600001)`、`ChatToRequest(3600002)`；`testclient` 新增 3600001..3600003 打印与 `chatinfo:<channel>`/`chatto:<channel>:<content>`/`recv:<ms>` 与 `readOneTimeout`
- 验收：e2e_chat.sh 29 项通过（真实敏感词表；空历史与 cd=0、player_detail `{}`；发送世界消息 ChatToResponse cd≈now+30000、ChatToMessage 推给发送者与第二个在线客户端、chat_world 行字段与 pb time=insert_time ms、player_detail 不被回写；channelInfo 返回历史与缓存 cd；敏感词 `习二狗` 3600001 不入库不改 cd；频道 3 `CHAT_CHANNEL_MISS` params=[3]；第二条消息历史顺序与 cd2>cd1；日志无 panic/ERROR；孤儿 0）；21 个 e2e 套件全量回归通过
- 未迁：跨服频道 2 的 `ChatingToCrossService`/`ChatToRpcRequest`/`ChatToRpcResponse`（M6）；`doubt` 正则（当前无配置）；`ChangeName` 敏感词校验（`SensitiveUtil.hasSensitive`）

#### M4-E 兑换商店模块（ExchangeShop） ✅
- 设计表：新增 `ShopType`（`S商店类型_ShopType`，首列 `shopId` — `design.LoadTable` 首列识别加入 `shopId`；`Get(shopId)`）与 `ExchangeShop`（`D兑换商店_ExchangeShop`：id/shopId/round/productId/product 单 reward/condition 单 keyv（空单元格 → `Keyv{0,0}` 对齐 `SeparatorDesignParser.parseStruct`）/limitType/limit/cost 单 cost/freeTimes/advertising/closeDay；`FindInShopIdRoundProductId`、`FindInShopIdRoundCollector`）
- `internal/store/shop.go`：`shop_player`（`ShopPlayerRepo` GetByKeys/Insert（自增 id）/Update；`product_detail` 保持 Gson `Map<Integer, ProductDetailData>` JSON 文本）、`shop_system`（`ShopSystemRepo` Get/Insert/Update）；`ShopConditionRepo` 只读条件依赖表：`purgatory.level`、`village.level`（缺行按 createWhenNull 默认值处理但不建行，待对应模块迁移后替换为其 getEntity）；条件 key 1（`recharge_player`）与 key 7（`first_recharge`）已分别在 M4-H/M4-I 改为调用 `getRechargePlayerEntity`/`getFirstRechargeEntity` 对齐 Java `getEntity` 副作用
- `internal/game/shop.go`：
  - 常量 `ShopEnum` 10 个商店 id 与已注册 5 个服务（10001/10002/10003/10004/10010，`ShopEnum` 声明顺序）；`shopEnumIDs` 校验、未注册的 10005..10009 对齐 Java NPE → `REQUEST_FAILED`
  - 期数重置 `calculateShopResetTime` 对齐 `ShopSystemService.calculateResetTime`：1 明天 05:00、2 `nextWeekMondayOTime`（沿用 Java 8 Calendar 跨年边界 quirk，2026-12-27..31 返回 2026-01-05 05:00 过去时间 → 每次 get 都重置）、3 下月 1 日 05:00、4 明天 05:00 +2 天、5 开服 `openTime + (openedDay + 7 - openedDay%7)` 天、其余 `nextMonthZero + 400 周`；`ShopType` 缺失 → `DESIGN_NOT_FOUND`
  - `getShopSystem`：缺行建行（config_round=1/increase_round=1/next_reset 计算值），`now > next_reset` 时 increase_round++、config_round++（新期数无 product 1 配置则回退 1）并重算 next_reset 落库
  - `getShopPlayer`：缺行建行（`product_detail="{}"`、increase_round=0），`shop_system.increase_round != shop_player.increase_round` 时清空 `product_detail` 并同步 increase_round；`parseProductDetail`/`encodeProductDetail` 按 Gson 字段名 `productId/buyNum/freeNum/advNum`，输出按 productId 数值升序（对齐 Java HashMap 小整数键桶序）
  - `PushExchangeShop`（DETAIL order 120）`ExchangeShopInfoResponse(2400001)`：按服务顺序输出 5 个 `PbShop`（shop_id/round/resetTime UnixMilli/products 升序）与 openDay；推送过程会懒建 `shop_player` 行与全局 `shop_system` 行
  - `ExchangeShopExchange(2400002)`：shopId 非 ShopEnum → `EXCHANGE_SHOP_ID_WRONG(2400006, shopId)`；未注册服务/当前期数无商品配置 → `REQUEST_FAILED`（Java NPE）；`closeDay > 0 && openedDay > closeDay` → `EXCHANGE_PRODUCT_CANNOT_BUY(2400008)`；`limitCondition` 对齐（key 0 恒真；1 recharge 已购商品含 value；2 角色等级；3 VIP 等级；4 开服天数；5 炼狱阶数；6 仙境阶数；7 首充数据非空；其余 false）不满足 → `EXCHANGE_CONDITION_INCORRECT(2400009)`；免费次数 → 广告次数（`watchAdv=true`）→ 付费（limit != 0 校验 `buyNum+num <= limit` 否则 `EXCHANGE_ACHIEVE_LIMIT(2400005)`；cost.num > 0 时 `ThingCost(SLIENT)`）；新建商品条目先落库（对齐 Java JvmCache 实体在失败后仍保留新条目，后续 DETAIL 会展示 0 值条目）；发奖 `ThingAddCause(TIPS, EXCHANGE_PRODUCT=2400001)`；`emitTaskChanges` 发 `EXCHANGE_SHOP(num)`，广告分支追加 `WATCH_ADV`
- `internal/bizerr`：`FAIRY_PEARL_LACK(2400001)`/`EQUIP_MATERIALS_LACK(2400002)`/`EXCHANGE_POINTS_LACK(2400003)`/`PURGATORY_POINTS_LACK(2400004)`/`EXCHANGE_ACHIEVE_LIMIT(2400005)`/`EXCHANGE_SHOP_ID_WRONG(2400006)`/`EXCHANGE_PRODUCT_ID_WRONG(2400007)`/`EXCHANGE_PRODUCT_CANNOT_BUY(2400008)`/`EXCHANGE_CONDITION_INCORRECT(2400009)`/`EXCHANGE_NOT_RIGHT_ROUND(2400010)`；`GameCause` 新增 `EXCHANGE_PRODUCT(2400001)`（"兑换商品"）
- Handler：`ExchangeShopExchangeRequest/Response(2400002)`；`testclient` 新增 `exshop:<shopId>:<productId>:<num>` 与 2400001/2400002 打印；`internal/game/shop_test.go` 单测（product_detail JSON 往返/空值/非法 JSON、`tomorrowOTime`/`nextMonthOTime`）
- 测试脚本：所有 e2e 清理表全集与 `cleanup_logs.sh` 加入 `shop_player`（`e2e_create.sh`/`e2e_mail.sh` 的 `TABLES`、`e2e_m2.sh` 删除链同步）；`e2e_shop.sh` 加入 `run_regress2.sh`；`shop_system` 为全局表，e2e_shop 用 mysqldump 快照并在结束时恢复
- 验收：e2e_shop.sh 140 项通过（临时 CSV：ShopType 5 种 resetType 1..5、ExchangeShop 13 行改写条件/免费/广告/限购/closeDay、AchievementTask 追加 EXCHANGE_SHOP/WATCH_ADV 任务；T0 登录无商店推送/无 shop 行；T1 DETAIL 建 5 条 shop_system 与 5 条 shop_player 行、重置时间计算（含 10001 周重置 quirk 每次推送 +2）、openDay；T2 10010 p1 免费→广告（推 WATCH_ADV 日常任务 10005 + 成就 99002）→付费两次→限购 2400005，SLIENT 扣费与 TIPS 奖励推送、product_detail/成就 99001 进度；T3 closeDay 2400008 且新商品条目保留；T4 未知商店 2400006/未注册 10005 RequestFailed/缺商品配置 RequestFailed 且 999 条目保留；T4b 多商品按 productId 数值升序；T5 10002 条件 key 2/5/6/3/0/4 通过与失败、key 1 recharge、key 7 first_recharge、未知 key、cost=0/limit=0、金币不足 200006、仙玉不足 200007、一次兑换 2 个数量与限购、家园矿 +200；T6 DETAIL 全商店产品与顺序、10001 被周重置 quirk 清空；T7 10001 兑换时两次重置与下一推送清空；T8 10004 进入第 2 期不清回退；T9 10010 无第 4 期回退第 1 期；日志无 ERROR/panic；清理后 shop_player 孤儿 0、总行数恢复、10004 等全局表恢复）；22 个 e2e 套件全量回归通过
- 未迁：10001/10003/10004 积分消耗道具 kind 8/9/10 的 storer（`RecruitPointStorer` 已于 M4-J 接入，`VillageStorer`/`PurgatoryPointsStorer` 随仙境守卫/炼狱模块迁入；当前 10003/10004 商店用对应积分支付会返回未支持 kind 错误）；条件 key 1/5/6/7 只读依赖表不触发对应模块 getEntity 建行/每日重置副作用；`PurgatoryPointsLog`（`purgatory_points_log`）日志未写；`ShopGmHandler` GM 命令未迁

#### M4-F 普通特权模块（PrivilegeNormal） ✅
- 设计表：新增 `PrivilegeNormal`（`P普通特权表_PrivilegeNormal`：id/rechargeId/days/active/rechargeRewards/dailyRewards/chooseRewards/itemBg/itemlistBg；`Get(id)`、`GetByRechargeID(rechargeId)`）；`design.Tables` 加载 `PrivilegeNormal`
- `internal/store/privilegenormal.go`：`privilege_normal` 表（pid 主键、daily_time、exp_pool、datas JSON）由 `PrivilegeNormalRepo` Get/Insert/Update 读写；`datas` 保持 Gson `Map<Integer, PrivilegeNormalData>` JSON 文本（`{id, rewarded, endTime}`）
- `internal/game/privilegenormal.go`：
  - `getPrivilegeNormalEntity` 对齐 `PrivilegeNormalService.getEntity`（`PlayerOneToOneResetableService`）：缺行按 `createWhenNull` 建行（`daily_time=now`、`exp_pool=0`、`datas={}`），随后 `now > daily_time` 时每日重置（`daily_time=nextDayOTime()`，所有 `data.rewarded=false`，`endTime` 保留）并落库；新行创建后立即推进到下一个 05:00（与 `login_sign` 一致）
  - `datas` 解析/编码保持 Gson 字段名 `id/rewarded/endTime`，输出按权限 id 数值升序（对齐 Java HashMap 小整数键桶序）；模型辅助 `isEquipSalvageDouble`/`isDungeonDropDouble`/`canGetExpPool` = `datas[3] != nil`，`isRecruitDiscount` = `datas[2] != nil && endTime > now`（`Service` 提供 `privilegeNormalIsEquipSalvageDouble`/`privilegeNormalIsDungeonDropDouble`/`privilegeNormalIsRecruitDiscount` 供装备/副本/招募模块调用；装备分解翻倍已在 M4-F 接入：`equipSalvage` 在 `datas[3]` 存在时按 `battleConst.privilege_normal_equip_salvage` 对每条分解奖励 `Math.ceil(num * multiply)`）
  - `PushPrivilegeNormal`（DETAIL order 130）`PrivilegeNormalInfoResponse(3400001)`：输出 `exp_pool` 与全部 `PbPrivilegeNormalData`（按 id 升序）
  - `PrivilegeNormalTakeReward(3400002)`：特权数据不存在/已过期（`endTime != 0 && endTime <= now`）→ `PRIVILEGE_NORMAL_NOT_OPEN(3400003)`；今日已领 → `PRIVILEGE_NORMAL_TOOK(3400004)`；配置缺失 → `DESIGN_NOT_FOUND`；先置 `rewarded=true` 落库再按 `NoticeNormal` 发放 `dailyRewards`（`GameCause.PRIVILEGE_NORMAL_DAILY=3400001`）；响应 `PrivilegeId=data.id`
  - `PrivilegeNormalTakeExp(3400003)`：角色等级 `>= len(PlayerLevel)` → `PLAYER_MAX_LV(200016)`；`datas[3]` 不存在 → `PRIVILEGE_NORMAL_NOT_OPEN(3400003)`；`exp_pool < battleConst.privilege_normal_exp_pool_max(500000)` → `PRIVILEGE_NORMAL_EXP_NOT_FULL(3400005)`；按 `NoticeNormal` 发放 `RewardThing(EXP item 3, exp_pool)`（`GameCause.PRIVILEGE_NORMAL_EXP=3400002`），经验池不清空，响应 `ExpPool` 原值
- `internal/bizerr`：新增 `PLAYER_MAX_LV(200016)` 与 `PRIVILEGE_NORMAL_NOT_CHOOSE(3400001)`/`PRIVILEGE_NORMAL_NOT_END(3400002)`/`PRIVILEGE_NORMAL_NOT_OPEN(3400003)`/`PRIVILEGE_NORMAL_TOOK(3400004)`/`PRIVILEGE_NORMAL_EXP_NOT_FULL(3400005)`；`GameCause` 新增 `PRIVILEGE_NORMAL_DAILY(3400001)`/`PRIVILEGE_NORMAL_EXP(3400002)`
- 创号：`createPlayerOneToOneRows` 增加 `privilege_normal` 建行（经 `getPrivilegeNormalEntity` 立即推进每日重置）
- Handler：`PrivilegeNormalTakeRewardRequest/Response(3400002)`、`PrivilegeNormalTakeExpRequest/Response(3400003)`；`testclient` 新增 `privreward:<privilegeId>`/`privexp` 与 3400001..3400004 打印；`internal/game/privilegenormal_test.go` 单测（datas JSON 往返/空值/非法 JSON/非数字键、模型辅助）
- 测试脚本：所有 e2e 清理表全集与 `cleanup_logs.sh` 加入 `privilege_normal`（`e2e_m2.sh` 删除链同步）；`e2e_pn.sh` 加入 `run_regress2.sh`
- 验收：e2e_pn.sh 57 项通过（T0 创号建行 daily_time=次日 05:00/exp_pool=0/datas={} 且登录无 DETAIL 推送；T1 DETAIL 空列表；T2 未开通/已过期 3400003、已领取 3400004、缺配置 DesignNotFound、永久与未来 endTime 成功领取并按 NORMAL 推送奖励（含金币 200+100 合并为 1 x300）；T3 daily_time 过期触发每日重置清 rewarded 保留 endTime 并按 id 升序推送，未来不重置，重置后可再次领取；T4 满级 200016、无 datas[3] 3400003、经验池未满 3400005、500000/600000 成功发放经验且 level 提升、经验池不清空；T5 装备分解无/有 datas[3] 奖励金币 1→2 向上取整；日志无 ERROR/panic；清理后 privilege_normal 孤儿 0 且行数恢复）；23 个 e2e 套件全量回归通过
- 未迁：`PrivilegeNormalOrderingService`（已于 M4-H 接入：充值商品类型 `PRIVILEGE_NORMAL` 直购校验与发货、`PrivilegeNormalRechargeMessage(3400004)` 推送）；`isDungeonDropDouble`/`isRecruitDiscount` 调用方随副本/招募模块迁入；经验池来源（Java 全工程未找到 `setExpPool`/累加调用，当前仅能由存库/GM 写入）；`PrivilegeNormal.chooseRewards` 自选逻辑在 Java 中已注释废弃

#### M4-G 黄金猪模块（GoldenPig） ✅
- 设计表：新增 `BattleType`（`Z战斗类型表_BattleType`：id/name/mapData/battleTime/sumKill/canAuto/freeTicket `item#num`/defaultScene；`Get(6)`）与 `GoldenPigStage`（`H黄金猪挑战难度表_GoldenPigStage`：id/reward `item#num|..`/monsters `pos#monsterId#num|..`/refreshType/sceneId；`All`/`Get`）；`parseMonsterCell` 按 `|` 拆点再按 `#` 拆字段
- `internal/store/goldenpig.go`：`golden_pig` 表（pid 主键、max_stage、challenge_num、daily_time、init_ticket）`GoldenPigRepo` Get/Insert/Update
- `internal/game/goldenpig.go`：
  - `getGoldenPigEntity` 对齐 `GoldenPigService.getEntity`（`PlayerOneToOneResetableService`）：缺行按 `createWhenNull` 建行（`daily_time=now`、`max_stage=0`、`challenge_num=0`、`init_ticket=false`），随后 `now > daily_time` 每日重置：`daily_time=nextDayOTime()`，若 `challenge_num != 0` 则清零并发放门票 = 免费门票 + 免费门票 × `min(boostTimes(pid, GOLDEN_PIG_TIME=103), challenge_num-1)`（合并发放，`GameCause.GOLDENPIG_TICKET=1700002`，`NoticeSilent`），先发奖后落库（新行创建后同样立即推进每日重置）
  - `PushGoldenPig`（DETAIL order 140）`GoldenPigInfoResponse(1700001)`：challengeNum/maxStage/dailyTime(UnixMilli)
  - `onFunctionOpen(10029)`（`FunctionEnum.GOLDEN_PIG`）：`getGoldenPigEntity` 后若 `!init_ticket` 置 true 落库并按 `BattleType(6).FreeTicket` 以 `NoticeTips` + `GameCause.GOLDENPIG_TICKET` 发放免费门票
  - 战斗接入：`EnterBattle` 按 `battleType` 分派主线/黄金猪（其余自定义类型暂报未迁移）；`PbGoldenPigBattleParam` 缺失 → `BattleParamMiss`；`canEnter` 顺序对齐 Java：`ThingEnough(gold_pid_ticket "2001001#1")` 不足 `1700004`、`stage <= len(GoldenPigStage.All())` 否则 `1700007`、`stage <= maxStage+1` 否则 `1700005`、已有黄金猪上下文 `1700006`；`updateFormation` 写入 `battle_type=6`；上下文 `stage = params.Stage`（无 0→1 默认，stage 0 取配置走 `DesignNotFound`）
  - `buildZone` 黄金猪场景仅按 `map_monster_point` 位置与 `GoldenPigStage.Monsters` 中 `m.Pos == mp.ID` 刷新怪物（`spawnMonster` 用 `refreshType` 为 ctype、忽略 num）；`getGoldenPigZoneInfo` zoneId 必须为 1 否则 `1700001`，`startTime=nowMillis`；`EnterZone`/`ZoneInfo` 共用 `battleHasThisZone` 校验；`SwitchBattleHero` 返回 `BattleCantSwitchHero(300007)` params `[6]`；`BattleRevive` → `1700003`；`BattleGiveUp` 移除上下文并返回空响应
  - `goldenPigOnKillSprite`（无侧过滤，击杀后 `Alive=false`、`RebornTime=-1`、无掉落）；`checkGoldenPigBattleEnd`：`endTime=startTime+battleTime`，超时或攻方全灭（`isTeamAllDeadNoReborn`）→ 移除上下文、`returnToMainlineScene`、`post(GoldenPigLoseEvent)`、`FAIL`；守方未全灭 → `BATTLING`；通关 → `ThingCost` 门票（SLIENT）、`getGoldenPigEntity`、`maxStage=max`、`challengeNum++` 落库、按 `GoldenPigStage.Reward` `ThingAddCause(SLIENT, GOLDENPIG_PASS=1700001)`、`post(ChallengeGoldenPigEvent)`（任务/成就 `COMPLETE_DUPLICATE` 类型 6 进度 +1）、移除上下文、`returnToMainlineScene`、`WIN` 携带 `PbGoldenPigBattleResult{challengeNum,maxStage,rewards}`；`returnToMainlineScene` 仅在有主线上下文时切回主线（无主线时保留黄金猪 curr，对齐 Java quirk）；`onGoldenPigLogout` 移除黄金猪上下文及 `battleType==6` 的 curr
  - 事件：新增 `ChallengeGoldenPigEvent`（订阅 → `TaskCompleteDuplicate` params `[6]` +1）与 `GoldenPigLoseEvent`（订阅 → `checkXianShiLiBaoGiftConditions(..., XSLBTypeGoldenPigDead)`）
  - 创号：`createPlayerOneToOneRows` 增加 `golden_pig` 建行（经 `getGoldenPigEntity` 立即推进每日重置）
- `internal/bizerr`：新增 `GOLDENPIG_*` 1700001..1700007；`GameCause` 新增 `GOLDENPIG_PASS(1700001)`/`GOLDENPIG_TICKET(1700002)`；`formation.go` 新增 `BattleTypeGoldenPig=6`；`VipFuncTypeGoldenPigTime=103`
- Handler：`testclient` 新增 1700001 打印、`enter` 支持 `bt=6` 组装 `PbGoldenPigBattleParam`、`WIN` 且 `lastBattleType=6` 打印 `challengeNum/maxStage/freeTimes/rewards`
- 测试脚本：所有 e2e 清理表全集与 `cleanup_logs.sh` 加入 `golden_pig`（`e2e_m2.sh` 删除链同步）；`e2e_gp.sh` 加入 `run_regress2.sh`
- 验收：e2e_gp.sh 133 项通过（临时 CSV：FunctionOpen 10029 条件 `1#2`、PlayerLevel 1 行 exp=1、Vip 特权 `103#2`、BattleType 6 battleTime=3000、自定义 AchievementTask 9001 类型 6；T0 创号建行 daily_time=次日 05:00/init=false/无门票/成就 0:0；T1 DETAIL 空；T2 主线击杀升级触发 10029 开启 TIPS 推送、init=true、门票 +1；T3 前置校验 1700005/1700007/1700006 与编队 type=6、stage0 DesignNotFound、zone≠1 1700001×2、换英雄 300007 params=[6]、复活 1700003、BATTLING 结算、放弃；T4 stage1 通关（WIN challengeNum=1 maxStage=1 rewards=[1 x200]、门票 -1/奖励 +200 推送、state 1:1:true、成就 1:0、无礼包）；T5 无门票 1700004、每日重置 challengeNum=4 发 3 张门票且 daily_time 推进、challengeNum=0 不发、challengeNum=2 受 boostTimes 上限发 2 张；T6 stage2 通关（reward300、成就 2:1、门票剩余 4）；T7 连续通关 stage 3..5 奖励 400/500/600 与门票/成就保持 2:1；T8 超时 FAIL + `XianShiLiPushDetailMessage` 120001 false + 限时礼包行 buy=false 有效期 240 分钟、状态不变；T9 击杀英雄团灭 FAIL 无重复礼包；T10 放弃/登出清理上下文/重进无 1700006；T11 stage6 1700007；T12 主线与黄金猪并存时通关切回主线；T13 服务端日志干净 + 清理孤儿 0）；24 个 e2e 套件全量回归通过
- 未迁：黄金猪战斗中的自定义 `battleType` 分派仅迁移了黄金猪（其余自定义副本随对应模块迁入）；`GoldenPigService` GM/调试接口未迁；`PbGoldenPigBattleResult` 的 `freeTimes` 测试仅校验 0（无其它来源）

#### M4-H 充值模块（Recharge） ✅
- 设计表：新增 `RechargeProduct`（`C充值商品表_RechargeProduct`：id/name/productType/productParam/money/productCode/rewards[]/firstRewards[]/noble（单奖励，取首项）/describe；`Get(id)`、`All`、`InProductType(productType)`、`FindInProductType(productType, id)`）；`design.Tables` 加载 `RechargeProduct`
- `internal/store/recharge.go`：`recharge` 订单表（`RechargeRepo` Get/Insert/Update；`test`/`virtual` 为 MySQL 保留字，SQL 中以反引号引用；`virtual` 字段 Go 名为 `Virtual`）、`recharge_player`（`RechargePlayerRepo` Get/Insert/Update；`buy_products` Gson Set<Integer> JSON 数组文本，`daily_time`；`daily_pay`/`real_daily_pay`/`total_pay`/`real_total_pay`）、`x1_4_log.player_recharge_log`（`PlayerRechargeLogRepo.Insert`，pid/open_id/nick/level/recharge_time/born_time=player.insert_time/channel_id=player.create_channel/money）；`store/player.go` `PlayerRepo.Update` 补齐 `create_pay`
- `internal/game/recharge.go`：
  - 商品类型常量 `NORMAL=1/TONG_XING_ZHENG=2/ADV_PRIVILEGE=3/EVERYDAY_RECHARGE=4/TREASURE=5/TRAIN_GOD_TOKEN=6/TONG_TIAN_TA=7/XIAN_SHI_LI_BAO=8/CHENG_ZHANG_JI_JIN=9/FIRST_RECHARGE=10/PRIVILEGE_NORMAL=11/ZHI_GOU=12/ZHAN_LING_EXP=13/ZHAN_LING_GOAL=14`；已注册订购服务 1（Normal 无校验无附加奖励）、8（XianShiLiBao）、11（PrivilegeNormal），其余类型在 `checkRechargeOrdering` 返回 `RECHARGE_SERVICE_MISS(1900001, productId)`
  - `rechargeOrderingService` 接口（`productType`/`checkOrdering`/`buySuccess`/`afterAnyBuySuccess`）对应 Java 各 `AbstractRechargeOrderingService`；`sortedRechargeOrderings` 按 productType 升序执行 `afterAnyBuySuccess`（对齐 Java HashMap 小整数键迭代序）
  - `getRechargePlayerEntity` 对齐 `RechargePlayerService.getEntity`（`PlayerOneToOneResetableService`）：缺行建行（`daily_time=now`、各 pay 0、`buy_products=[]`，重复键回读），`now > daily_time` 时 `daily_pay=0`/`real_daily_pay=0`/`daily_time=nextDayOTime()`（下一个 05:00）并落库（新行创建后同样立即推进）
  - `parseRechargeBuyProducts`/`encodeRechargeBuyProducts` 去重并按 id 数值升序输出 JSON 数组；`rechargeBuyContains` 判断首充/重复购买
  - `checkRechargeOrdering`：`RechargeProduct.Get` 缺失 → `DESIGN_NOT_FOUND(10001)`；类型未注册 → `RECHARGE_SERVICE_MISS(1900001)`；再调对应订购服务 `checkOrdering`
  - PrivilegeNormal 订购（`PrivilegeNormalOrderingService`）：`cfg.RechargeID` 对应 `PrivilegeNormal` 缺失 → `DESIGN_NOT_FOUND`；`datas[cfg.ID]` 存在且 `endTime > 0 && endTime <= now` 为过期可重购，否则存在即 `PRIVILEGE_NORMAL_NOT_END(3400002)`；`buySuccess` 附加 `rechargeRewards + dailyRewards` 到奖励列表，缺 `datas[cfg.ID]` 建 `{Id:cfg.ID}`，`Rewarded=true`，`Days > 0` 时 `EndTime = nowMillis + Days*86400000`，落库并推 `PrivilegeNormalRechargeMessage(3400004){Privilege}`；`afterAnyBuySuccess` 无操作
  - XianShiLiBao 订购（`XianShiLiBaoRechargeService`）：`productData` JSON `{"giftId":N}`（空/非法/缺礼包 → `XSLB_NOT_EMPTY_CONDITION(2100501)`）；`getXianShiLiBaoGift` 复用 `xslbActiveGifts`（先删除过期礼包），礼包不存在 → `2100501`；`!(now < endTime && !buy)` → `XSLB_EXPIRED(2100502)`；`buySuccess` 取 `XianShiLiBao.Get(giftId)`（缺失 → `DESIGN_NOT_FOUND`），礼包不存在 `2100501`，置 `Buy=true` 落库并把 `DiffReward` 追加到奖励列表；`afterAnyBuySuccess` 无操作
  - `createRechargeOrder`：订单号 `"R" + yyyyMMddHHmmss + 3 位毫秒 + 5 位随机(10000..99999)`（R+22 位数字），重复冲突最多重试 10 次；字段来自玩家/配置：playerId/nick/playerLv/productId/productName/productCode/serverId/prePayMoney=cfg.money/productData/virtual/gameCause/gameCauseText/giveTime=now/pay_money=0；`extra_info` 为 `RechargeExtra` 编码 `productId=X#orderId=Y#money=Z#openId=A#playerId=B#sign=C#level=D`，`sign` 为按 key 字典序（money/openId/orderId/playerId/productId）拼接 value 后加 `backstage.key`（xiugouyouxi2023）的小写 MD5；订单先 Insert 再 Update 写 extra_info
  - `RechargeOrder(1900002)`：`checkRechargeOrdering` → `createRechargeOrder(virtual=false, GameCause.RECHARGE=1900001)` → 响应 `productId/orderId/extraInfo`；渠道 onRecharge 对 channel "other" 无操作
  - `RechargeVoucherOrderRequest/Response(1900003)`：先 `checkRechargeOrdering`（productData 为空串）→ `ThingCost` 代金券道具 `Common.VOUCHER=2000011` 数量 `cfg.Money`（`NoticeSilent`，不足 `BagItemLack 500001`）→ `createRechargeOrder(virtual=true, GameCause.RECHARGE_VOUCHER=1900003)` → `orderSuccess` → 空响应
  - `rechargeOrderSuccess`：取配置（`getOrThrow`）→ `getRechargePlayerEntity` → 奖励 = `rewards` +（`buy_products` 不含该商品时）`firstRewards` +（`noble.ThingId > 0` 时）`noble` → 按订购服务顺序执行 `buySuccess`（异常记日志继续）→ `recordRecharge`（`total_pay`/`daily_pay` 加 `pay_money`，非 virtual 时 `real_total_pay`/`real_daily_pay` 也加；`buy_products` 加入商品 id；落库；`post(RechargeEvent)`）→ 遍历订购服务 `afterAnyBuySuccess`（try/catch）→ 奖励非空时 `ThingAddCause(rewards, NORMAL, virtual ? RECHARGE_VIRTUAL : RECHARGE)` → 推 `RechargeGivingMessage(1900004){productId}`
  - `RechargeCallback`：按玩家 `lockPlayer` 串行，重读订单；未找到报错；`status == SUCCESS(1)` 返回重复码 `1900001`（HTTP 层记 ERROR `充值订单已发货` 并返回 `{"code":1900001,"message":"订单重复"}`）；否则写 `backstage_order_id/test/pay_money/give_time=now/status=1` 落库 → `orderSuccess`（异常仅记日志仍返回 SUCCESS，对齐 Java actor 异步）→ 写 `player_recharge_log`；虚拟/代金券订单保持 `status=0`、`virtual=true`、`pay_money=0`、`pre_pay_money=cfg.money`（对齐 Java）
  - `VirtualRecharge`（HTTP `/rechargeApi/virtualRecharge`）：`checkRechargeOrdering` → `createRechargeOrder(virtual=true, GameCause.RECHARGE_VIRTUAL=1900002)` → `orderSuccess`
  - `PushRecharge`（DETAIL order 150）：`RechargeInfoResponse(1900001){product_ids}` = `buy_products` 去重按 id 升序
  - 事件：`RechargeEvent{PlayerID, Recharge}`，`PayMoney()` = virtual ? `pre_pay_money` : `pay_money`；订阅者（`registerRechargeEvents`）：玩家 `insert_time` 与当前为同一本地日历日（非 5 点切日）时置 `create_pay=true` 并更新；ITaskEvent 监听：`TaskChange.of(TaskType.ACCUMULATE_RECHARGE, PayMoney())`（主线/日常/周常/成就同步处理）
- `internal/gameapi/server.go`：游戏服内嵌 HTTP API（`server.port`，Go 默认 20014，Java 为 20004 避免本地冲突）：`/rechargeApi/rechargeCallback`（orderId/payMoney/test/backstageOrderId → `ServerResponse{code,message}`，重复 `code=1900001 message=订单重复`，成功 `code=0 message=SUCCESS`，异常 `code=1 message=err`）、`/rechargeApi/virtualRecharge`（playerId/productId）、`/rechargeProductCfgApi/update`（返回 code 0 message SUCCESS，`data` 为 `[{id,name,desc,money}]` JSON 字符串列表，desc=Describe）；`cmd/gameserver` 启动/关闭该 HTTP 服务；`configs/gameserver.properties` 新增 `server.port=20014`
- `internal/bizerr`：新增 `RECHARGE_SERVICE_MISS(1900001,"充值商品%s配置错误")`、`XSLB_NOT_EMPTY_CONDITION(2100501)`、`XSLB_EXPIRED(2100502)`；`GameCause` 新增 `RECHARGE(1900001,"充值")`、`RECHARGE_VIRTUAL(1900002,"虚拟充值GM充值")`、`RECHARGE_VOUCHER(1900003,"代金券充值")`
- 创号：`createPlayerOneToOneRows` 增加 `recharge_player` 建行（经 `getRechargePlayerEntity` 立即推进每日重置）
- Handler：`RechargeOrderRequest(1900002)`、`RechargeVoucherOrderRequest(1900003)`；`testclient` 新增 1900001..1900004 打印与 `order:<productId>`/`orderjson:<productId>:<giftId>`/`vorder:<productId>`/`vorderjson:<productId>:<giftId>`；`internal/game/recharge_test.go` 单测（buy_products 解析/编码/去重排序、RechargeExtra 编码与 MD5 签名固定向量）
- 测试脚本：所有 e2e 清理表全集与 `cleanup_logs.sh` 加入 `recharge_player`，各脚本按 pid 清理 `recharge`（player_id）与 `x1_4_log.player_recharge_log`（pid），`cleanup_logs.sh` 清理并统计 `recharge`/`player_recharge_log` 孤立行；`e2e_m2.sh` 删除链同步；`e2e_shop.sh` T5.9 先删 `recharge_player` 行再插入以适配创号已建行；`e2e_recharge.sh` 加入 `run_regress2.sh`
- 验收：e2e_recharge.sh 117 项通过（临时 CSV：RechargeProduct 1001/1002/1010/2001/8001/8002/11001/11002、PrivilegeNormal id1 天数 7 与 id2 天数 0、XianShiLiBao 99020/99021、AchievementTask 9001 `ACCUMULATE_RECHARGE` 5000；T0 创号建 `recharge_player` 默认值与 05:00 推进；T1 DETAIL 空；T2 未知商品 10001、类型 2 未注册 1900001 且不建单、下单 1001 订单号格式/exta_info 精确值与签名/订单行字段/不写 recharge_player；T3 回调成功发货（奖励含首充/金币/仙玉/VIP 经验）、`create_pay=true`、成就 9001 进度、`player_recharge_log` 行字段、重复回调 1900001 不重复发奖/写日志/累计；T4 同商品二次购买无 firstRewards；T5 1002 首购/复购与 buy_products 去重；T6 DETAIL 全商品；T7 商品配置更新 HTTP；T8 virtualRecharge 11001 特权直购（days 7 校验 endTime/datas/rewarded、推送 3400004、不记 total/log）、激活期内再次购买 3400002、过期后重购 endTime 刷新；T9 order 8001 限时礼包直购（product_data `{"giftId":99020}`、购买后 gift.buy=true、diffReward 发放、已购 2100502、过期/缺失/非法 productData 2100501）；T10 virtualRecharge 1010 代金券 + voucherOrder 11001（扣 600 代金券静默推送、奖励与特权推送、RechargeGiving、不记 total/log、订单 virtual/cause 1900003/pay_money 0；激活期内 3400002 不扣费不建单；余额不足 500001 不扣费）；T11 每日重置清 `daily_pay`/`real_daily_pay` 保留累计与 buy_products；T12 服务端日志除重复回调 ERROR 外无 panic/ERROR；清理后已迁移 pid 表/订单/日志孤儿 0）；25 个 e2e 套件全量回归通过
- 未迁：其余充值商品订购服务（2 通行证/5 寻宝/6 练神令/7 通天塔/9 成长基金/12 直购/13-14 战令经验与目标；4 每日充值/10 首充已于 M4-I 接入）随对应模块迁入，当前返回 `RECHARGE_SERVICE_MISS`；`RechargeHandler.pushInfo` 之外的充值 GM/渠道回调（`difChannel` 微信/支付宝等）未迁；`recharge` 订单的 `afterAnyBuySuccess` 除已实现服务外无其它逻辑；`player_exp_log` 等日志表

#### M4-I 首充 / 每日首充模块（FirstRecharge / DayRecharge） ✅
- 设计表：新增 `FirstRecharge`（CSV 文件名后缀 `firstRecharge`，`S首充奖励_firstRecharge`：id/rechargeId/day/reward；`GetInRechargeIDDayIndex(rechargeId, day)`、`FindInRechargeIDDayIndex`、`All`）与 `DayRecharge`（`M每日充值_DayRecharge`：id/round/productId；`GetInProductIDIndex` 后者覆盖、`GetInRoundCollector`/`FindInRoundCollector` 按文件顺序收集）；`design.Tables` 加载 `firstRecharge`/`DayRecharge`
- `internal/store/fdrecharge.go`：`first_recharge` 表（pid 主键、daily_time、`recharge_datas` Gson `Map<Integer, FirstRechargeData>` JSON）`FirstRechargeRepo` Get/Insert/Update；`day_recharge` 表（pid 主键、`buy_all`/`free_reward` char(5)、`day_recharge` Gson `List<Integer>` JSON、daily_time、buy_round）`DayRechargeRepo` Get/Insert/Update
- `internal/game/fdrecharge.go`：
  - FirstRecharge：`parse/encodeFirstRechargeDatas`（字段 `rechargeId/rewardDay/canTakeDay`，key 数值升序，空 `{}`）；`getFirstRechargeEntity` 对齐 `FirstRechargeService.getEntity`（`PlayerOneToOneResetableService`：缺行建 `daily_time=now`/`{}` 并立即推进；`now > daily_time` 时 `daily_time=nextDayOTime`（下一个 05:00），每个 `rewardDay >= canTakeDay` 的 data 使 `canTakeDay++`）；`PushFirstRecharge`（DETAIL order 160）`FirstRechargeInfoResponse(2800001){daily_time=UnixMilli, recharge_data}` 按 rechargeId 升序；`FirstRechargeReward(2800002)`：未购买 `FIRST_RECHARGE_NO_BUY(2800002)`、`canTakeDay <= rewardDay` `FIRST_RECHARGE_RECEIVED_TODAY_REWARD(2800005)`、`rewardDay++` 先落库、`GetInRechargeIDDayIndex(rechargeId, rewardDay)` 缺失 `DESIGN_NOT_FOUND`、`ThingAddCause(NORMAL, FIRST_RECHARGE_REWARD=2800001)`，响应 `FirstRechargeRewardResponse{recharge_data}`
  - FirstRecharge 订购（`FirstRechargeOrderingService`，ProductType 10）：`checkOrdering` 取实体，`datas[cfg.ID] != nil` → `FIRST_RECHARGE_HAS_BUY(2800001)`；`buySuccess` 取实体写入 `{rechargeId=recharge.ProductID, rewardDay=1, canTakeDay=1}` 落库，取 day 1 配置（缺失 `DESIGN_NOT_FOUND`）奖励追加到 `outRewards`，推 `FirstRechargePushMessage(2800003){recharge_data}`；`afterAnyBuySuccess` 无操作
  - DayRecharge：`parse/encodeDayRechargeProducts`（`List<Integer>` JSON，保持顺序，空 `[]`）；`getDayRechargeEntity` 对齐 `DayRechargeService.getEntity`（缺行建 `daily_time=now`/`[]`/`buy_round=0` 并立即重置；`now > daily_time` 时 `daily_time=nextDayOTime`、`free_reward=false`、`buy_all=false`、`day_recharge=[]`、`buy_round=1`）；`PushDayRecharge`（DETAIL order 170）`DayRechargeInfoResponse(2900001){buy_all, day_recharge, free_reward, buy_round}`；`DayRechargeReward(2900002)`：已领 `DAY_RECHARGE_RECEIVED_FREE_REWARD(2900002)`，置 `free_reward=true` 落库后按 `battleConst.everyday_free_reward` `ThingAddCause(NORMAL, EVERYDAY_RECHARGE_FREE_REWARD=2900001)`，响应 `DayRechargeRewardResponse{free_reward}`
  - DayRecharge 订购（`DayRechargeRechargeService`，ProductType 4）：`checkOrdering` 取实体，`DayRecharge.GetInProductIDIndex(cfg.ID)` 缺失 `DESIGN_NOT_FOUND`，`round != buy_round` → `DAY_RECHARGE_ROUND_WRONG(2900004)`，`productParam` 非整数 → `REQUEST_FAILED`（对齐 Java `Integer.parseInt` 异常），`param == 1` 且已 `buy_all` 或散买列表已含商品 → `DAY_RECHARGE_REWARD_WRONG(2900001)`；`buySuccess` 取配置（缺失 `DESIGN_NOT_FOUND`），`param == 1` 置 `buy_all=true` 否则追加商品 id，当 `buy_all` 或散买数 `>= 当前轮商品数 - 1` 且存在下一轮时 `buy_round++`/`buy_all=false`/清空列表（否则保持），落库并推 `DayRechargeBuyMessage(2900003){buy_all, day_recharge, buy_round}`；`afterAnyBuySuccess` 无操作
  - `recharge.go` 注册订购服务类型 4 与 10；`DAY_RECHARGE_NEED_FIRST_RECHARGE(2900003)` 与 `FIRST_RECHARGE_RECEIVED_REWARD(2800003)`、`FIRST_RECHARGE_REWARD_WRONG(2800004)` 在 Java 中未使用，仅收录错误码/文案
- `internal/game/shop.go`：兑换商店条件 key 1 改为 `getRechargePlayerEntity`（`buy_products` 去重集合判断），key 7 改为 `getFirstRechargeEntity`（`len(datas) > 0`），对齐 Java `ShopSystemService.limitCondition` 的 getEntity 懒建/每日重置副作用；`store/shop.go` 删除不再使用的 `RechargeBuyProducts`/`FirstRechargeDataCount` 只读方法
- `internal/bizerr`：新增 2800001..2800005、2900001..2900004；`GameCause` 新增 `FIRST_RECHARGE_REWARD(2800001,"首充奖励")`、`EVERYDAY_RECHARGE_FREE_REWARD(2900001,"每日首充免费奖励")`
- 创号：`createPlayerOneToOneRows` 增加 `first_recharge`、`day_recharge` 建行（均经 getEntity 立即推进每日重置）
- Handler：`FirstRechargeRewardRequest(2800002)`、`DayRechargeRewardRequest(2900002)`；`testclient` 新增 2800001..2800003/2900001..2900003 打印与 `firstreward:<rechargeId>`/`dayreward`；`internal/game/fdrecharge_test.go` 单测（datas JSON 往返/排序/空/非法、day_recharge 商品数组、productParam 解析）
- 测试脚本：所有 e2e 清理表全集与 `cleanup_logs.sh` 加入 `first_recharge`/`day_recharge`（`e2e_m2.sh` 删除链同步）；`e2e_shop.sh` T5.9/T5.10 改为 UPDATE 以适配创号已建行 + 条件 key 1/7 的 getEntity；`e2e_fd.sh` 加入 `run_regress2.sh`
- 验收：e2e_fd.sh 110 项通过（临时 CSV：RechargeProduct 10001/10002 类型 10、1010 代金券、4001..4008 类型 4、firstRecharge 10001 day1..3 与 10002 day1、DayRecharge 3 轮 4001..4007；T0 创号建 `first_recharge`/`day_recharge` 默认行与 05:00 推进；T1 DETAIL 默认推送；T2 未购买首充 2800002、每日免费奖励领取（NORMAL 金币 +20、free_reward=true）与重复 2900002；T3 virtualRecharge 1010 获取代金券；T4 voucherOrder 10001 首充直购（扣 600 券、FirstRechargePushMessage、day1 奖励推送 1 x300+2 x30、RechargeGiving、行数据、buy_products `[1010,10001]`、虚拟代金券订单行）；T5 重复购买 2800001（vorder/order 均不扣券不建单）、同日领奖 2800005；T6 每日重置推进 05:00 且 canTakeDay=2；T7 领 day2（仙玉 +60）与同日重复 2800005；T8 重置 day3 领取（金币 +400）、再重置 canTakeDay=4、day4 配置缺失 DesignNotFound 且 rewardDay 已先落库为 4；T9 10002 正常 order+callback 首充（行含两商品、day1 金币 +600、recharge_player 累计/日志/create_pay）、同日领奖 2800005；T10 轮次不符 2900004、DayRecharge 缺配置 10001 不建单；T11 voucherOrder 4001 buyAll 推进 round2；T12 4004 停留 round2 `[4004]`、重复 2900001、4001/4006 错轮 2900004、4005 推进 round3；T13 4007 末轮 buyAll 保持 `buy_all=true`、重复 2900001；T14 day_recharge 每日重置回 `buy_round=1`/清空/free_reward=false 并再次领取免费奖励；T15 服务端日志无 panic/ERROR；清理后孤儿 0）；e2e_shop.sh 140 项通过；26 个 e2e 套件全量回归通过
- 未迁：首充/每日首充相关的 GM 命令（`FIRST_RECHARGE_NEXT`）；`DayRecharge` 商品解锁前置检查（`DAY_RECHARGE_NEED_FIRST_RECHARGE` Java 未使用）；其余充值订购服务类型 2/5/6/7/9/12/13/14 随对应模块迁入

#### M4-J 招募模块（Recruit / 神像酒馆） ✅
- 设计表：新增 `HeroPrizedraw`（`Y英雄抽取表_HeroPrizedraw`，首列为 `quality`：quality/weight/fragment int[]/points/gottaNum/upStageNum；`GetInQualityIndex`/`FindInQualityIndex`/`All`）、`DrawRate`（`C抽奖概率表_DrawRate`：id/drawType/group/drawId/num/weight/drawMayme/drawMust/openDay/marqueeId/needShow/precondition/drawNumMin/drawNumMax；`GetInDrawTypeCollector`/`FindInDrawTypeCollector`/`All`）、`HeroRecruitSpecial`（`Y英雄特殊招募表_HeroRecruitSpecial`：id/heroPool keyv[]；`GetInIDIndex`/`FindInIDIndex`/`All`）；`design.Tables` 加载三张表；表头识别首列白名单加入 `quality`
- `internal/store/recruit.go`：`recruit`（pid 主键，全 17 列：points/recruit_num/stage/stage_num/stage_up_weight char(5)/recruit_data Gson `List<RecruitData>`/discount_num/ad_free_num/multiple/daily_time/last_refresh_time/`draw_nums` Gson `Map<Integer,Integer>`/today_recruit/hand_refresh）`RecruitRepo` Get/Insert/Update；日志表 `x1_4_log.recruit_points_log_YYYYMM`（`RecruitPointsLogRepo.Insert([])` 批量）、`recruit_prize_draw_log_YYYYMM`、`recruit_refresh_log_YYYYMM`（后两者按行 Insert，表不存在自动建表，DDL 对齐 SHOW CREATE TABLE）
- `internal/game/recruit.go`：
  - 常量 `recruitNum=3`、`weightBase=10000`、道具 1 金币/2 仙玉/8 招募积分/2000003 刷新券、`openFunctionPub=10012`（神像）、`buildingTypeGodEffigy=100`；刷新类型 `RefreshType` 1 放弃/2 刷新券/3 钻石/4 广告/5 抽完三个/6 系统时间，`isRefreshCountHand`=1..4，非法类型 `ERROR_PARAM(200013, code)`
  - `recruitSlot` 字段顺序 `identity/fragment/weight/score/multiple/crit/take`（Gson RecruitData 顺序）；`parse/encodeRecruitSlots`；`parse/encodeRecruitDrawNums`（key 数值升序）；`getNextStage` 取下一品质若有 `upStageNum>0` 否则取首个 `upStageNum>0` 品质（`getNextStage(0)`=首个阶梯品质）；`buildRecruitSlot`：碎片 `closeClose(frag[0],frag[1])`，积分 `points`，暴击 `closeClose(1,10000) <= recruit_points_chance(2000)` 时积分 = `points + points*3`，权重 `useSpecialWeight ? drawWeight : prizedraw.weight`，`multiple=1`、`take=false`
  - `firstSystemRefresh`：HeroRecruitSpecial id=0 的 `heroPool` 按顺序以特殊权重建 3 个槽；`getRecruitEntity` 对齐 `PlayerOneToOneResetableService.getEntity`：缺行建行（`recruit_data=firstSystemRefresh`、`stage=getNextStage(0)`、`daily_time=now`、`draw_nums="{}"`，重复键回读）并立即推进每日重置；`now > daily_time` 时 `daily_time=nextDayOTime()`（05:00）、`discount_num=0`、`today_recruit=0` 并落库；创号 `createPlayerOneToOneRows` 接入
  - `getDrawRateConfig` 忠实复刻 Java：过滤结果写入局部 `result` 但返回未过滤的 drawType=1 配置列表；`randomDropDrawRate`/`randomDropRecruitSlot` 对齐 `DropUtil.randomDrop`（`closeClose(1,total)` 累加区间，权重 0 不会命中）；`resetSameGroupDrawNum`：`drawMayme<=0 && drawMust<=0` 直接返回，否则同 group 的 `drawNums[drawId]=0`
  - `getNewRefreshHeroList`：刷新类型 1..4 时 `hand_refresh++`，`HeroRecruitSpecial(id=hand_refresh)` 存在则直接按该池（特殊权重）返回（不再更新 stage/stage_num，但 hand_refresh 已 +1）；否则走 DrawRate：`isRefreshCountHand && stageUpWeight` 阶段跃迁分支（过滤 `openDay<=openedDay`、`precondition==1` 需已拥有该英雄、`heroType.quality==stage`，随机抽 1 行入结果并标记 outGroups、`resetSameGroupDrawNum`、`stageUpWeight=false`、`stage=getNextStage(stage)`、`stageNum=0`）；主循环补足 3 个：跳过 `openDay>today`/outGroups/未满足 precondition(1 需拥有英雄) 的行，`drawMayme<=0` 进随机池；否则 `drawNums[drawId] >= drawMayme` 时：`drawMust>0 && drawNums>=drawMust` 进必出池，否则进随机池（`drawMayme>0` 且次数不足的行两池都不进）；必出池非空优先随机，否则随机池；每次抽中标记 outGroups 并 `resetSameGroupDrawNum`；结果槽以 `useSpecialWeight=false` 构建（权重取 HeroPrizedraw）
  - `RecruitInfo(1600001)`：`last_refresh_time==0` 且 `isFunctionEnabled(PUB=10012)` 时置为 `now` 并落库；响应 stage/stageNum/refreshTime/discountNum/adFreeNum/multiple/activateFlag（忠实 Java 永不置位恒 false）/totalNum/recruitPoint/slots
  - `RecruitRefresh(1600003)`：解析类型 → getEntity → `checkRecruitActive`（home `building_opening[100].active`，否则 `RECRUIT_NOT_ACTIVATE 1600008`）→ 按类型校验：1 放弃池数==3 → `1600003`；2 刷新券池数!=3 → `1600012`，`ThingCostCause` 道具 2000003（cause `RECRUIT_REFRESH`）；3 钻石池数!=3 → `1600012`，`ThingCostCause` `recruit_diamond(2#5)`；4 广告池数!=3 → `1600012`，`ad_free_num >= recruit_ad_refresh_times(3)` → `1600011`，否则 `ad_free_num++`；5 抽完池数!=0 → `1600003`；6 系统刷新距 `last_refresh_time < recruit_reset_time(1800000)` → `1600005`；随后 `getNewRefreshHeroList`、写回 `recruit_data/draw_nums/last_refresh_time=now/multiple=1` 落库、`post(RecruitRefreshEvent)`、响应 refreshTime/multiple/adFreeNum/stage/stageNum/slots
  - `RecruitHero(1600002)`：`multiple>1 && recruit_num < recruit_multiplicity(10)` → `1600010`；`checkRecruitActive`；池为空 → `1600002`；池数<3：`diamondCostNum = recruit_second(100)`（池数==1 时 `recruit_third(300)`）× `rec.Multiple`，`discount_num==0` 时乘 `recruit_discount(10000)/10000`，`privilegeNormalIsRecruitDiscount`（`datas[2]!=nil && endTime>now`）时乘 `privilege_normal_recruit_discount(8000)/10000`，`ThingCostCause` 仙玉（cause RECRUIT），`discount_num==0` 时置 1；池数==3：`multiple<1` → `1600009`，扣 `recruit_gold(100) × multiple` 金币，`rec.Multiple=multiple`；然后 `recruit_num++`（忠实 Java 不累加 `today_recruit`）；`!stageUpWeight` 时 `stageNum++` 且 `>= prizedraw(stage).upStageNum` 后置 `stageUpWeight=true`；池数<3 时把权重 `<=0` 的剩余槽用 `HeroPrizedraw(quality).weight` 补齐；`randomDrop` 抽 1 个并置 `take=true`；奖励 = 该英雄碎片 `fragment × rec.Multiple` + 道具 8 招募积分 `score × rec.Multiple`（`ThingAddCause(SLIENT, RECRUIT)`）；回读积分后按已抽数量给未抽槽位设倍率（1 个 → `recruit_three_times(3)`，2 个 → `recruit_five_times(5)`）；遍历 drawType=1 且 `openDay<=openedDay && drawMayme>0` 的行 `drawNums[drawId]++`；写回 `recruit_data/draw_nums` 落库、`post(RecruitNumEvent(pid, request.multiple, costDiamond))`；响应 multiple/discountNum/stage/stageNum/totalNum/recruitPoint/slots（响应槽分数 = `score × slot.multiple`，`take` 1/2，`multipleScore=crit`）
  - `RecruitPointStorer`（道具 kind 8）：`getCount` 取 `recruit.points`，`doAdd` 累加 / `doCostCause` 扣减并落库（不足 `RECRUIT_POINTIPS_LACK 1600004`），每次变化写 `recruit_points_log_YYYYMM`（owner_id/owner_name=nick/thing_id=8/thing_name「招募积分」(ItemType 描述)/delta ±num/curr 变更后/game_cause/game_cause_text/time/remark）；`thing.go` 新增可选接口 `thingCauseCoster` 与 `ThingCostCause`，`ThingCost` 委托之，商店兑换改调 `ThingCostCause(..., GameCauseExchangeProduct, "")`
  - 日志监听：`RecruitNumEvent` → `recruit_prize_draw_log_YYYYMM`（pid/multiple=请求倍数/time/date_str=yyyyMMdd）；`RecruitRefreshEvent` 仅类型 1 或 1..4 时 → `recruit_refresh_log_YYYYMM`（pid/time/refresh_type=code/date_str）；任务订阅：`RecruitNumEvent` → 主线/日常/周常/成就 `RECRUIT_NUM` 默认 + `NUMBER_OF_DRAWS` 条件 `{1}` 值 1；`RecruitRefreshEvent` → 类型 1..4 时 `RECRUIT_REFRESH`
- `internal/game/thing.go`、`internal/game/shop.go`、`internal/game/service.go`、`internal/game/mainline.go`、`internal/game/events.go` 接入 recruit 仓库/积分 storer/创号建行/事件订阅
- `internal/bizerr`：新增 `RECRUIT_FAIL(1600001)`..`RECRUIT_NO_NEED(1600012)` 12 个错误码与文案（含 `RECRUIT_POINTIPS_LACK(1600004)`）；`GameCause` 新增 `RECRUIT(1600001,"招募")`/`RECRUIT_REFRESH(1600002,"招募刷新")`/`RECRUIT_ACTIVE(1600003,"招募解锁")`
- Handler：`RecruitInfoRequest(1600001)`、`RecruitHeroRequest(1600002)`、`RecruitRefreshRequest(1600003)`；`testclient` 新增 1600001..1600003 打印与 `recruitinfo`/`recruithero:<multiple>`/`recruitrefresh:<costType>`；`internal/game/recruit_test.go` 单测（槽 JSON 顺序、draw_nums 排序、刷新类型解析、同组次数重置、随机掉落）
- 测试脚本：所有 e2e 清理表全集与 `cleanup_logs.sh` 加入 `recruit`，各脚本按 pid 清理三张 `recruit_*_log_YYYYMM` 日志表（points 按 owner_id，其余按 pid），`cleanup_logs.sh` 增加孤立行清理与统计；`e2e_recruit.sh` 加入 `run_regress2.sh`
- 验收：e2e_recruit.sh 216 项通过（临时 CSV：HeroPrizedraw 5 品质权重 1/1e8/80/1e8/10 碎片 3#7/12#18/26#33/41#48/41#48 upStageNum 0/0/2/1/1；HeroRecruitSpecial id 0/1/2 指定池；DrawRate 1001..1006/1010/2001 覆盖权重、drawMayme/drawMust、openDay=999、precondition=1 未拥有、drawType=2 忽略；T0 创号建 recruit 行默认值/stage=3/daily_time 推进 05:00/初始池 id0 槽 JSON 精确形状；T1 PUB 未开 info refreshTime=0 不落库、开启 10012 后置 now 并落库、activateFlag=false；T2 非法刷新类型 200013 params [99]；T3 建筑 100 未激活刷新/招募均 1600008；T4 激活建筑、发金币/仙玉；T5 钻石刷新扣 5、handRefresh=1 走特殊池 id1、刷新日志 1 条类型 3；T6 无券 500001 不扣、发券后刷新扣券走特殊池 id2、日志 3,2；T7 多倍未解锁 1600010、倍率 0 1600009、金币抽 #1（扣 100、抽中 1040002 碎片/积分推送精确值、state stageNum=1 suw=false、draw_nums `{"1040001":1,"1040006":1}`、未抽槽位倍率 3、hero 行与 recruit_data JSON、积分/抽奖日志字段）；T8 handRefresh=3 无特殊池走 DrawRate（权重取 HeroPrizedraw 1e8/1e8/80、日志 3,2,1、draw_nums 不变）；T9 广告刷新 3 次 ad_free_num 1..3、第 4 次 1600011、日志 6 条；T10 抽完池 3 → 1600003、系统刷新未到 1800000ms → 1600005、回拨后成功且不增 hand_refresh/不写日志；T11 #2 抽中后 stageNum=2 suw=true、未抽倍率 3、draw_nums 2；T12 GIVE_UP 触发阶段跃迁特殊分支（stage 3 抽中 1004 置首槽，stage→4 stageNum=0 suw=false，其余补 1001/1002）；T13 #3 stage4 stageNum=1 suw=true；T14 特权 20% 折扣 + 首次钻石折扣（池 2 扣 80、discount_num=1、响应倍率 1）；T15 池 1 扣 300×0.8=240、抽中 1030001 建英雄行、全部 take=2；T16 空池招募 1600002、放弃刷新池 0 成功触发 stage 4→5 阶段跃迁（结果 1001/1002/1004、权重 1e8/1e8/80）；T17 新池 #6 金币/#7 钻石 80/#8 池 1 钻石 240 抽空；T18 空池招募 1600002、刷新券/广告池 0 → 1600012；T19 抽完刷新（COMPLETED）池 0 成功、hand_refresh 不变、不写刷新日志、不触发阶段分支；T20 #9 金币后池 2 校验 1600003/1600012；T21 #10 钻石 80；T22 #11 请求倍率 2（已抽 10 次解锁）池 1 钻石 240、rec.Multiple 保持 1、奖励/积分日志按 1 倍、抽奖日志 multiple=2；T23 空池后 COMPLETED 刷新，#12 请求倍率 2 池 3 金币 200、rec.Multiple=2、碎片/积分按 2 倍（积分日志 delta 10/40、碎片 delta 82..96 偶数）、未抽倍率 3、响应倍率 2；T24 最终 info 与汇总（积分日志 12 条 sum delta=max curr=points、owner_name=nick、thing/cause 唯一；抽奖日志 12 条 multiple 1×10+2×2=14、date_str 与 time 非空；刷新日志 8 条 3,2,1,4,4,4,1,1；最终槽位倍率/抽取状态）；T25 服务端日志无 panic/ERROR；清理后孤儿 0）；27 个 e2e 套件全量回归通过
- 未迁：`RecruitType`/GM 命令（`RecruitGmHandler`）；`activateFlag` 在 Java 中无置位逻辑（忠实恒 false）；`today_recruit` 仅每日重置清零、Java 无累加调用（忠实不累加）；商店 10001 招募积分消耗已可用（`ThingCostCause` 传递 `GameCauseExchangeProduct`，积分日志 cause 记兑换商店）

#### M4-K 珍宝阁模块（TreasureHouse） ✅
- 设计表：新增 `TreasureHouse`（`Z珍宝阁_TreasureHouse.csv`：id/type/period/rechargeId/rewardId/condition `keyv[]`/limitType/limitNum/reward `reward[]`；索引 `GetInTypePeriodRechargeIdIndex`/`FindInTypePeriodRechargeIdIndex`/`GetInTypePeriodRewardIdIndex`/`FindInTypePeriodRewardIdIndex`/`GetInTypePeriodCollector`/`FindInTypePeriodCollector`/`All`，重复键后者覆盖，collector 保持文件顺序；rewardId=0 也建索引）；`design.Tables` 加载 `TreasureHouse`
- `internal/store/treasure.go`：`treasure` 表（pid/shop_id 唯一键，period/product_detail/limit_product_detail/next_reset_time）`TreasureRepo`（GetByKeys/Insert/Update）
- `internal/game/treasure.go`：
  - 常量：商店 `ShopZbgDiamond=10005`/`ShopZbgTehui=10007`/`ShopZbgDaily=10008`/`ShopZbgWeekly=10009`；`treasureData` 对齐 `TreasureHouseData{shopId,chooseReward}`（空/`null` 返回默认，非法 JSON → `REQUEST_FAILED`）；`parse/encodeTreasureDetail` 为 Gson `Map<Integer,Integer>`，键按数值升序输出（Java HashMap 迭代序不同，读入兼容）
  - `getTreasureEntity` 对齐 `TreasureHouseService.getEntity`：缺行懒建 `{product_detail:"{}",limit_product_detail:"{}",period:1,next_reset_time:now}` 并插入（重复键回读）；`next_reset_time < now` 时期数 `period+1`，若 `FindInTypePeriodCollector(shopId, period)==nil` 则回到 1，`calculateShopResetTime` 计算下次重置时间（复用 `ShopSystemService` 的 resetType 0/1/2 语义：1 = `tomorrowOTime` 次日 00:00+5h，2 = `nextWeekMondayOTime` Java 8 Calendar 跨年 quirk），`product_detail` 清空为 `{}`（`limit_product_detail` 保留），落库；新建行因此立即推进一次
  - `PushTreasureHouse`（DETAIL order 180）：`TreasureInfoResponse(3000001)`，依次 10005/10007/10008/10009 调 `getTreasureEntity`，`product` = `product_detail` 升序键值 + `limit_product_detail` 升序键值；`serverOpenDay` = `openedDay(mainServerInfo, now)`
  - `TreasureTakeReward(3000003)`：`GetInTypePeriodRewardIdIndex(shopId, period, rewardId)` 缺失 → `DESIGN_NOT_FOUND(10001)`；`takeNum`：`limitType==1` 取 `product_detail[rewardId]`，`limitType==2` 取 `limit_product_detail[rewardId]`（忠实 Java 判断 `limitNum==2` 的 quirk，非 2 时取 limit_detail）；`takeNum >= limitNum` → `TREASURE_BUY_LIMIT(3000002)`；写回 `product_detail[rewardId]=takeNum+1`（始终写 product_detail，忠实 Java）落库；`ThingAddCause(cfg.Reward, NORMAL, TREASURE_FREE_REWARD)`；响应 `{shopId, product:{rewardId, takeNum+1}}`；`condition` 未校验（忠实 Java）
  - `treasureConditionSatisfy` 对齐 `TreasureHouseService.conditionSatisfy`：复用 `shopLimitCondition`，key 5/6 直接 return（忠实 Java），其余命中 false 即 break；空条件返回 false
  - `rechargeTreasureOrdering`（商品类型 `RECHARGE_TREASURE=5`）：`checkOrdering` 解析 `productData` → `getTreasureEntity` → `GetInTypePeriodRechargeIdIndex(td.ShopID, period, cfg.ID)` 缺失 `DESIGN_NOT_FOUND` → 条件不满足 `TREASURE_BUY_CONDITION_SATISFY(3000001)` → 限购校验忠实 Java 用 `thCfg.ID` 作键（与 `buySuccess` 按 `recharge.ProductID` 写入不一致，实际限购不拦截）；10005 无额外校验；`buySuccess`：`limitType==1` 累加 `product_detail[productId]`/`buyNum`，`limitType==2` 累加 `limit_product_detail[productId]`，`limitType==0` 无分支（详情不变、`buyNum` 恒 0，忠实 Java），落库；`shopId==10005` 且在 `recordRecharge` 之前 `buy_products` 已含该商品（即第 2 次起）时追加 `thCfg.Reward` 为额外奖励；推 `TreasureBuyMessage(3000002)`；`RechargeProduct.Get` 缺失 `DESIGN_NOT_FOUND`，`productParam` 非空时解析特权 id（非整数 `REQUEST_FAILED`）并写入 `privilege_boost.privilege_list`（已有则跳过）；`afterAnyBuySuccess` 为空
  - `treasure.go` 注册到 `RechargeProductTypeTreasure`；`service.go` 接入 `treasures *store.TreasureRepo`；`bizerr` 新增 `TREASURE_BUY_CONDITION_SATISFY(3000001)`/`TREASURE_BUY_LIMIT(3000002)`/`TREASURE_CHOOSE_WRONG(3000003)`；`GameCause` 新增 `TREASURE_FREE_REWARD(3000001)`；`push.go` 注册 `PushTreasureHouse`（DETAIL priority order 180）
- Handler：`TreasureTakeRewardRequest(3000003)`；`testclient` 新增 3000001/3000002/3000003 打印与 `treasuretake:<shopId>:<rewardId>`/`torder:<productId>:<shopId>:<chooseReward>`/`torderraw:<productId>:<raw>`/`tvorder:<productId>:<shopId>:<chooseReward>`；`internal/game/treasure_test.go` 单测（productData 解析、detail JSON 排序、PbRechargeShop 构造）
- 测试脚本：所有 e2e 清理表全集与 `cleanup_logs.sh` 加入 `treasure`，`e2e_m2.sh` 删除链加入 `treasure`，`cleanup_logs.sh` 增加孤儿统计；`e2e_treasure.sh` 加入 `run_regress2.sh`
- 验收：e2e_treasure.sh 104 项通过（临时 CSV：TreasureHouse 10005/10007/10008/10009 覆盖免费奖励、限购类型 1/2、自选/多条件、期数 2 与回卷；RechargeProduct 5501/5502/5601/5602/5603/15001/15002/16001 类型 5；T0 创号无 treasure 行、充值/特权默认值；T1 首次 moreinfo DETAIL 懒建 4 行、10005 resetType0 月底+400 周、10007/10008 resetType1 次日 05:00、10009 period2 与 DB 一致并稳定 `next_reset_time`；T2 未知 reward/shop → 10001；T3 免费奖励 10007:1 领取、重复 3000002；T4 10009 period2 奖励 2、跨期重置 2→无 period3→1 清空 product_detail 保留 limit_product_detail；T5 条件不满足 3000001/配置缺失 10001/非法 productData JSON 10002/shopId 0 10001 且不建单不扣款；T6 代金券订单 5501 10005 首购与复购（LimitType0 buyNum 0）、5601 10007 超限 3 次、5602 LimitType2 累加 limit_product_detail + productParam 10002 写 privilege_list；T7 多条件 5603 下单 + 15001 10008 下单回调发货/发奖/落库；T8 最终 DETAIL product 列表与 resetTime；T9 日志无 ERROR/panic、清理孤儿 0）
- 未迁：`TreasureChooseWrong(3000003)` 在 Java 无调用点（自选商品逻辑未触发，保留错误码）；其余充值商品类型订购服务与商店/活动后续模块；GM 命令未迁

### M4 玩法模块逐个迁移
按客户端功能面板逐模块移植（achievement/arena/chat/dailyWeekly/dayRecharge/dungeon/evil/firstRecharge/friend/goldenpig/handbook/home/loginsign/mail/mainline/openFunction/privilege/promotion/purgatory/rank/recharge/recruit/shop/task/tower/trainingCamp/treasure/village/vip 等）。
- 每迁一个模块：handler + service + model + 事件监听 + 定时任务 + 测试。
- 事件总线：`internal/eventbus` 已实现泛型同步总线（`Subscribe[T]`/`Post[T]`，对齐 `@Subscribe` 语义），后续模块继续接入订阅者。
- 定时任务：复用已有 `internal/schedule`（cron/每日 5 点重置、每周重置等，对齐 `ScheduleManager` 与 `TimeSetting`）。

#### M4-A 邮件模块 ✅
- 设计表：新增 `Mail`（`Y邮件表_Mail`：id/comment/`ExpirDay`/`serverTitleFormat`/`serverContentFormat`（`string[]`，Go `Row.Strs` 按 `#` 拆分）/title/content）；`design.Tables` 加载 `Mail`
- `internal/store/mail.go`：`mail`（`MailRepo`：ListByReceiver/Get/Insert（回填自增 id 与 insert_time）/Update（read/receive/game_cause）/Delete）、`mail_player`（`MailPlayerRepo`）、`mail_system`（`MailSystemRepo`）、`mail_system_result`（`MailSystemResultRepo`）、`x1_4_log.mail_log_YYYYMM`（`MailLogRepo`，表不存在自动建表）
- `internal/game/mail.go`：
  - 常量：`MailBelong`（EVERYONE/SOMEONE）、`MailTemplate` 全量枚举（1/999/200001/1200001/1800001/2600001/2700001/2100101/2100201/3200001/3200002/2100801..2101001/3800001/3800002）、`mailArgs`/`mailArgsOf`
  - `newMail`/`createMailPoolSystem` 对齐 `MailAbstractService.newMail`/`MailPoolAbstractService.createMail`：模板缺失 → `DESIGN_NOT_FOUND`；`convertMailArgs` 对齐 `MailService.changerArgs`（仅 `PLAYER` 规则查玩家昵称，其余规则原样；`title/content args == nil` 保持 `[]`）；附件 Gson 格式 `[{"item":..,"num":..}]`（nil → `""`，空列表 → `[]`）；过期时间 `now + ExpirDay` 天；池邮件 `post_time=now`
  - `mail_player`：`createMailPlayerRow` 创号建行（`read_time=now`、`last_read_time=0`）；`getMailPlayerEntity` 对齐 `onGet`：`last_read_time==0` 时回填 `epoch(read_time)` 并 UPDATE；缺行懒建
  - 系统邮件池拉取：`checkUnreadMails` 对齐 `MailPoolAbstractService.checkUnreadMails`（`expire_time > now`、`post_time > last_read_time`、归属 EVERYONE / SOMEONE 且 receivers 含自己、`player.level >= level`、模板缺失 `DESIGN_NOT_FOUND`；`toMail` 复制 title/content/attachment/from_pool_id，过期时间按模板重算；水位取 `max(post_time)`）；`pullMailFromSystem` 回写 `last_read_time` 与 `read_time=ofEpochSecond`；`mails()` 插入拉取到的邮件后按 id 列出；`FixMailSystemPostTime` 对齐 `MailSystemService.start()`（`post_time==0` 的池行回填 `epoch(insert_time)`，`cmd/gameserver` 启动时调用）
  - `sendMail`/`sendMails`（非 SLIENT 推 `MailPushMessage(600007)`，列表版仅推在线玩家）、`buildMailData`（标题/内容参数、附件 `PbItem`、`send_time=insert_time ms`）、`deleteMails` + `writeMailLogs`（对齐 `MailLogger.logOnDelete`：ori_mail_id/owner_id/owner_name/template/title_args/content_args/attachment/read/receive/expire_time/game_cause/game_cause_text/from_pool_id/time）
  - 系统邮件保存/通知：`saveMailSystem`（EVERYONE 遍历 `SetOnlineLister` 在线玩家、SOMEONE 遍历在线 receivers）→ `checkMail`（拉取新系统邮件并 `sendMails(NORMAL)`）；`deleteMailSystem`；`internal/gateway` 新增 `OnlinePlayerIDs()`，`cmd/gameserver` 注入 `SetOnlineLister`
  - Handler：`PushMail`（DETAIL，order 90，`MailInfoResponse(600001)`）、`MailReceiveOne(600002)`（邮件不存在 600001+id / 无附件 600003 / 已领取 600002 / `ThingTryAdd` 失败 600006；`ThingAddCause(TIPS, MAIL_TAKE_REWARD, remark="<gameCause>:<text>")`；标记已读已领并落库）、`MailReceiveBatch(600003)`（无邮件返回默认实例；逐封 tryAdd，失败置 `has_full` 跳过，成功标记已读已领+记录 id+有奖励时 `ThingAddCause(SLIENT)` 并合并回执 `things`）、`MailRead(600006)`、`MailDeleteOne(600005)`（未读 600005 / 附件未领 600004；邮件不存在 Go 返回 600001 而非 Java NPE）、`MailDeleteBatch(600004)`（删除所有已读且无未领附件邮件，返回 ids）
- `internal/game/thing.go`：新增 `ThingTryAdd` + `thingTryAdder` 可选接口（对齐 `ThingService.tryAdd`/`ThingStorer.tryAdd`：合并、正数校验、按组询问 storer，未重写默认 true）
- `internal/game/equip.go`：`equipStorer.tryAdd`（现有装备数 + 新增数 ≤ `BattleConst.equip_capacity_limit`）；`doAdd` 超过 200 的溢出装备合并后 `newMail(..., MailTemplate.EQUIP_LIMIT, nil, nil, rewards, GameCause.EQUIP_BAG_LIMIT)` + `sendMail(NORMAL)`（完成 M3-C4 遗留 TODO）
- `internal/bizerr`：`MAIL_NOT_EXIST(600001)`/`MAIL_RECEIVES(600002)`/`MAIL_NO_ATTACHMENT(600003)`/`MAIL_NO_RECEIVES(600004)`/`MAIL_UNREAD(600005)`/`MAIL_CAPACITY_LIMIT(600006)`/`MAIL_NO_REWARD(600007)`；`GameCause` 新增 `MAIL_TAKE_REWARD(600001)`/`MAIL_SYS(600002)`
- Handler：`MailReceiveOneRequest(600002)`、`MailReceiveBatchRequest(600003)`、`MailDeleteBatchRequest(600004)`、`MailDeleteOneRequest(600005)`、`MailReadRequest(600006)`；`testclient` 新增 `mailreceive:<id>`/`mailreceivebatch`/`maildelete:<id>`/`maildeletebatch`/`mailread:<id>` 与 600001..600007 打印
- 创号：`createPlayerOneToOneRows` 增加 `mail_player` 行；e2e 清理表全集加入 `mail_player`（`mail` 按 receiver 单独清理；`cleanup_logs.sh` 增加 `mail` 与 `mail_log_`/`equip_log_` 孤儿清理；e2e_m2 清理链同步）
- 验收：e2e_mail.sh 103 项通过（临时 CSV 把 `equip_capacity_limit` 调为 300：启动 `post_time=0` 池回填；创号 `mail_player` 行 `read_time=now`/`last_read_time=0`，首次 moreinfo 后 `last_read_time=epoch(read_time)`；系统邮件池拉取 EVERYONE/SOMEONE/他人/等级不足/过期/旧 post_time 过滤与水位推进、重复 moreinfo 不重复拉取、ExpirDay 过期时间、MailInfoResponse 字段与 sendTime；read/deleteOne 600001/600005/600004/600003 校验与状态落库；receiveOne TIPS 推送、金币到账、重复 600002、mail_log 行字段；receiveBatch 混合领取/无附件跳过/SLIENT 逐封推送/回执合并与空批量；装备附件 tryAdd 1+300>300 拒绝 600006、批量 hasFull 跳过、装备 200 上限溢出 21 件发 `EQUIP_LIMIT` 邮件并推送 MailPushMessage、EQUIP_LIMIT 邮件过期 2 天与字段、200+300 仍拒绝；deleteBatch 仅删已读已领并写 6 条日志共 9 条；剩余邮件列表；日志无 ERROR/panic；清理孤儿 0）
- 未迁：后台 `/mailApi/*` HTTP 接口与 backstage 邮件管理（M5，`mail_system_result` 去重仓库已实现）；系统邮件 `createMailPoolSystem`/`saveMailSystem` 的在线推送与 `PLAYER` 参数转换端到端用例随 M5 接口接入；`MailGmHandler` GM 命令未迁

#### M4-B 日常/周常任务模块 ✅
- 设计表：新增 `DailyWeeklyTask`（`R日常周常任务表_DailyWeeklyTask`：id/type/taskType/taskParams int[]/taskTargetNum/rewardPoints `item#num|..`）与 `DailyWeeklyGiftBox`（`R日常周常活跃宝箱_DailyWeeklyGiftBox`：id/type/rewardNum/points/rewards）；`Collector(typ)` 缺失返回 nil 对齐 Java `getInTypeCollector` 的 `DesignNotFound`；`FindByTypeRewardNum`
- `internal/store/dailyweekly.go`：`daily_task`（`day_points`/`day_point_reward`/`daily_tasks`/`daily_time`）与 `weekly_task`（`week_points`/`week_point_reward`/`weekly_tasks`/`weekly_time`）的 `DailyTaskRepo`/`WeeklyTaskRepo`（Get/Insert/Update）
- `internal/game/task.go`：任务框架泛化为三套系统（`taskSystemMainline=1`/`taskSystemDaily=2`/`taskSystemWeekly=3`）：`taskConfigView` 抽象类型/参数/目标数；`collectTaskChangeMessages` 把同一 `ITaskEvent` 变更依次应用到主线、日常、周常并返回各 `PlayerTaskChangeMessage`（systemType 1/2/3）；`persistTaskChangesMsg`/`emitTaskChanges`/`emitTaskChangesOnPlayer` 对应改造；`applyContainerTaskChanges` 复用主线任务处理器逻辑（`HaveWoodNumProcessor` 等）更新日常/周常任务进度与状态
- `internal/game/dailyweekly.go`：
  - `getDailyTaskEntity`/`getWeeklyTaskEntity` 对齐 `PlayerOneToOneResetableService.getEntity`（缺行建行、重复键回读；`now > *_time` 时积分清零、宝箱清空、按设计表重建任务列表（`newTaskList` 全 0）、时间推进 `nextDayOTime`/`nextWeekMondayOTime`）
  - `nextWeekMondayOTime` 复刻 Java 8 `Calendar`（firstDayOfWeek=Sunday、minimalDaysInFirstWeek=1、跨年周 `YEAR` 不变）导致 2026-12-27..31 返回 2026-01-05 05:00 的边界行为；`theDayOTime`/`sameGameDay` 对齐 5 点切日
  - `Login`/`EasyLogin` 事件语义对齐 Java：创号 `PlayerCreateEvent`（`LOGIN_FIRST_EVERYDAY`+`LOGIN`）；老玩家 `PlayerLoginEvent.of(player, !sameDay)`（`sameDay` 比较上次登录的 5 点日与当前日期，5 点前登录视为非同日）；推送经 `LoginResult.Pushes` 在 `LoginResponse` 之后、BASE 推送之前 `AfterResponse` 发出
  - `dayPointStorer`(kind 11)/`weekPointStorer`(kind 12)：`getCount` 取实体积分，`doAdd` 累加并落库，`doCost` 报不可消耗；`zhanLingExpService.addExp` 与 `day_point_log`/`week_point_log` 未写
  - `DailyWeeklyReward(ctx, pid, typ)`：`typ==1` 日常，否则周常；status=1（可领）任务置 2 并累加 `rewardPoints`、落库、`ThingAddCause(NORMAL, DAILY_WEEKLY_TASK=1400002)`，响应回读最新积分与任务列表
  - `DailyWeeklyBox(ctx, pid, typ)`：遍历 `Collector(typ)`，`points > 当前积分` 停止；已领 `rewardNum` 跳过；追加 `rewards`/`rewardNum`、更新 `*_point_reward` JSON、`ThingAddCause(NORMAL, DAILY_WEEKLY_ACTIVE_BOX_REWARD=1400001)`，响应 `boxNums`
  - `PushDailyWeekly`（DETAIL，order 100）：`DailyWeeklyInfoResponse(1400001)` 含日/周积分、已领宝箱、`dailyResetTime`/`weeklyResetTime`（UnixMilli）、任务列表
- Handler：`DailyWeeklyRewardRequest/Response(1400002)`、`DailyWeeklyBoxRequest/Response(1400003)`；`testclient` 新增 `dwreward:<type>`/`dwbox:<type>` 与 1400001/1400002/1400003 打印
- 创号：`createPlayerOneToOneRows` 增加 `daily_task`/`weekly_task` 行（`getDailyTaskEntity`/`getWeeklyTaskEntity`）；e2e 清理表全集加入 `daily_task`/`weekly_task`（`e2e_create.sh`/`e2e_mail.sh` 的 `TABLES` 与 `e2e_m2.sh` 删除链同步；`cleanup_logs.sh` 已含）；`e2e_dw.sh` 加入 `run_regress2.sh`
- 验收：e2e_dw.sh 85 项通过（创号建两张任务行与登录推送、DETAIL 推送字段/重置时间/任务列表；同日重登无推送；每日重置后 `LOGIN` 重新计入；家园激活/收取触发 `HAVE_WOOD` 使日常 10011 完成 + 周常 20007 进度；`dwreward:1` 领取两任务奖励推送 `[101 x20,1 x50,4 x30]` 与积分/状态落库、重复领取空；`dwbox:1` 宝箱 1 奖励推送与背包落库、积分不足宝箱 2 不领；`dwbox:2` 周常宝箱；跨日首次登录周常 `LOGIN_FIRST_EVERYDAY` 推送；`dwreward:2` 周常 20001 完成领取；`dwbox:2` 第二个宝箱；周常重置（`weekly_time` 过期 → 清零/重建/时间推进且日常不变、周常边界 quirk 单独验证）；`type=3` 按周常处理；删行后懒重建；日志无 panic/ERROR；清理孤儿 0）；e2e_create.sh 42 项通过；19 个 e2e 套件全量回归通过
- 未迁：`zhanLingExpService.addExp`、`day_point_log`/`week_point_log`；`dailyWeekly` 中 `taskProcessor` 专属处理器（如 `KILL_TYPE_MONSTER`/`LOGIN_FIRST_EVERYDAY` 等均已走通用 `taskConfigView` 处理器）；日常/周常任务奖励中的战令经验等扩展奖励随战令模块接入

#### M4-C 成就模块 ✅
- 设计表：新增 `AchievementTask`（`C成就任务表_AchievementTask`：id/preTask/taskType/taskParams/taskTargetNum/rewards；`FindByPreTask` 按 preTask 索引后者覆盖、`Collector(taskType)`、`TaskTypes()` 首次出现顺序）与 `AchievementPoints`（`C成就点数奖励表_AchievementPoints`：id/needPoint/rewards）
- `internal/store/achievement.go`：`achievement` 表（pid/point/task_map/over_tasks/point_reward_id）`AchievementRepo` Get/Insert/Update
- `internal/game/achievement.go`：
  - `getAchievementEntity` 对齐 `AchievementService.getEntity`（createWhenNull 为全部配置建 0 进度任务并插入；onGet checkTask 补齐新配置缺的任务并落库；已领 `over_tasks` 不再补）
  - `applyAchievementTaskChanges` 对齐 `AchievementTaskSystem`（TaskSystem=7）：所有未完成/未领取任务并行匹配事件类型并走通用 `taskProcessorHandle`（同一事件可推进多个同类型任务），有变更仅落库不推送；接入 `collectTaskChangeMessages`/`emitTaskChangesOnPlayer`
  - `achievementPointStorer`(kind 13)：`getCount`=`achievement.point`，`doAdd` 累加并落库（`achievement_point_log` 审计日志未写）
  - `AchievementTaskReward(3700002)`：已领/不存在 3700001、未达成 3700002，置 EMPTY/移出 task_map/追加 over_tasks/落库，`next_task` 取 `FindByPreTask(taskId)` 且在 task_map 中的任务，奖励 `ThingAddCause(NORMAL, 3700001)`
  - `AchievementPointReward(3700003)`：`AchievementPoints.Get(point_reward_id+1)` 缺失 3700003、点数不足 3700004，`point_reward_id++` 后 `ThingAddCause(NORMAL, 3700002)`
  - `PushAchievement`（DETAIL order 110）`AchievementInfoResponse(3700001)`：point/point_reward_id/over_tasks + 每个 taskType 第一个仍在 task_map 中的任务
- Handler：`AchievementTaskRewardRequest/Response(3700002)`、`AchievementPointRewardRequest/Response(3700003)`；`testclient` 新增 `achtask:<id>`/`achpoint` 与 3700001/3700002/3700003 打印
- 创号：`createPlayerOneToOneRows` 增加 `achievement` 行；e2e 清理表全集加入 `achievement`（所有 e2e 脚本、`cleanup_logs.sh`、`e2e_m2.sh` 删除链同步）；`e2e_ach.sh` 加入 `run_regress2.sh`
- 验收：e2e_ach.sh 76 项通过（临时 CSV 补 Item 103 kind 13 与确定性 AchievementTask/AchievementPoints：创号建 achievement 行 + 登录事件推进 LOGIN/LOGIN_FIRST_EVERYDAY 任务、无 systemType=7 推送；DETAIL 每类型首个任务；同日重登推进未完成任务；achtask 领取 1001 金币+木材+nextTask、重复 3700001；领取 1002 得成就点数 60；未达成 3700002、未知任务 3700001；家园收取推进 HOME_COLLECTION_NUM 成就 1201 并领取得成就点数 50；跨日首登仅 LOGIN_FIRST_EVERYDAY 推进 1101/1102、1003 不变；achtask 1101；achpoint 领取点奖励 1/不足 3700004/点奖励 2、3/用尽 3700003；领取后 DETAIL；删行懒重建并受同日登录 LOGIN 事件推进；日志无 panic/ERROR；孤儿 0）；e2e_create.sh 45 项通过；20 个 e2e 套件全量回归通过
- 未迁：`x1_4_log.achievement_point_log_YYYYMM` 日志；原版 `1道具表_Item.csv` 缺道具 103（与 Java 一致，发放 103 在缺配置时 `DesignNotFound`）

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
