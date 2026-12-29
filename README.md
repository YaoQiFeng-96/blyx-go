# 百练英雄 (x1) 服务端 Go 重写版

《百练英雄 / 几何王国踏入仙途》(x1) Java 服务端的 Go 重写工程。

- 原 Java 源码：`/home/yaoqifeng/blyx-clean`（`server/x1-project`、`server/gaming`）
- 兼容目标：
  - **客户端协议不变**：同一套 `.proto`、同一套 `MessageWrapper` 二进制帧、同一套 `proto_id`
  - **MySQL 表结构不变**：沿用 `x1_4_game` 等现有库，可与原 Java 服共用、灰度切换
  - **管理后台前端不变**：Vue 后台后续由 Go 版 backstage 提供相同 REST 接口

详细计划见 [ROADMAP.md](ROADMAP.md)，架构说明见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)。

## 当前进度

| 里程碑 | 内容 | 状态 |
|---|---|---|
| M0 | 工程骨架、protobuf 生成（55 个 .proto）、配置/日志、MySQL 访问层 | ✅ 已完成 |
| M1 | 登录链路：WebSocket 网关、`MessageWrapper` 编解码、`proto_id` 自动映射、会话邮箱(actor)模型、login/easyLogin/heartbeat/logout/changeName、`LogoutMessage` 推送、异地登录踢人、player/server_info/forbid_list 表、NameRandom CSV 昵称 | ✅ 已完成 |
| M2 | 后台 HTTP 兼容层（服务器列表/公告/版本检查/登录打点/玩家上报）+ Go 版 `cmd/backstage`，不启 Java backstage 即可走到登录界面 | ✅ 已完成 |
| M3 | 设计表框架 + 登录/创号 + 英雄/背包/装备/训练营/图鉴/妖录/主线战斗/任务/事件总线等基础系统 | ✅ 已完成 |
| M4 | 邮件、日常周常、成就、聊天、兑换商店、普通特权、黄金猪、充值、首充、招募、珍宝阁、排行榜、仙界守卫、炼狱轮回、通天塔、秘境、活动框架/战令/七日目标/冲榜 | ✅ 已完成 |
| M5 | 管理后台 Go 版（`cmd/backstage`）及游戏服 HTTP API（玩家/服务器/邮件/统计/配置/充值/日志/热更/渠道回调/接口文档同步） | ✅ 已完成 |
| M6 | 独立跨服进程 `crossserver` + 竞技场/跨服聊天/好友 stub | ✅ 已完成 |

## 目录结构

```
blyx-go/
├── cmd/
│   ├── gameserver/        # 游戏服入口（对应 Java X1GameServer）
│   ├── crossserver/       # 跨服进程入口（对应 Java x1-cross-server）
│   ├── backstage/         # 后台 HTTP 兼容层入口（对应 Java x1-backstage 的客户端接口）
│   └── testclient/        # 协议冒烟测试客户端
├── configs/               # 本地开发配置（gameserver/crossserver/backstage）
├── gen/pb/                # protoc-gen-go 生成代码（单一 package pb）
├── scripts/gen-proto.sh   # 生成脚本
├── proto/src/             # 从原仓库复制的 .proto（55 个，不修改）
├── internal/
│   ├── backstage/         # 后台接口 + 玩家上报客户端
│   ├── bizerr/            # 业务错误 + TipsCode（对应 Java BusinessException/TipsHelper）
│   ├── config/            # properties + database.db 解析（对应 ApplicationSettings）
│   ├── crossclient/       # 游戏服连接跨服进程的客户端（重连/握手/异步 RPC）
│   ├── crossserver/       # 跨服进程业务逻辑
│   ├── design/            # CSV 设计表加载（对应 x1-design *Cache）
│   ├── eventbus/          # 进程内同步事件总线
│   ├── game/              # 游戏业务服务（登录/战斗/背包/装备/玩法模块等）
│   ├── gameapi/           # 游戏服内嵌 HTTP API（充值/邮件/热更/渠道等）
│   ├── gateway/           # WebSocket 网关 + 会话邮箱（对应 NettyHandler + PlayerActor）
│   ├── handler/           # 协议 handler 注册表（对应 @PlayerCmd + PlayerCmdRegister）
│   ├── logx/              # slog 初始化
│   ├── pbmap/             # 从 protobuf descriptor 解析 Proto.ID（协议号）
│   ├── protocol/          # MessageWrapper 编解码
│   ├── redisx/            # Redis RESP 客户端
│   ├── schedule/          # 定时器（主线重置等）
│   ├── session/           # 单连接会话（对应 PlayerContext）
│   ├── store/             # MySQL 访问层（对应 gaming-db DAO）
│   └── xjson/             # 兼容 Java Gson 字段顺序的 JSON 工具
├── docs/ARCHITECTURE.md   # 架构与协议说明
├── Makefile
└── go.mod
```

## 环境要求

- Go 1.23+
- 运行依赖：MySQL（现有 `x1_4_game` 等库）、Redis（跨服玩家快照/跨服聊天）
- 仅在修改 proto 后重新生成时需要：`protoc` 25.x、`protoc-gen-go` 1.36.x
  - 生成脚本默认读 `/home/yaoqifeng/tools/protoc/bin/protoc`、`/home/yaoqifeng/go/bin/protoc-gen-go`，可用环境变量 `PROTOC` / `PROTOC_GEN_GO` 覆盖

## 构建与运行

```bash
make proto      # 可选：从 proto/src 重新生成 gen/pb/*.pb.go
make build      # 产出 bin/gameserver、bin/crossserver、bin/backstage、bin/testclient
make test       # 单元测试

# 先启动跨服进程（默认监听 0.0.0.0:41001）
./bin/crossserver -c configs/crossserver.properties
# 启动游戏服（默认监听 0.0.0.0:10014，避免与 Java 服 10004 冲突）
./bin/gameserver -c configs/gameserver.properties
# 启动后台兼容层（默认 9002）
./bin/backstage -c configs/backstage.properties

# 另开终端跑协议冒烟：已有玩家登录（读取全部 BASE 推送直到 PlayerPushEndMessage）
./bin/testclient -url ws://127.0.0.1:10014/ -server 4 -open xg011798385426563
# 新账号（自动创号）、保存阵容、完成引导、请求更多数据、改名、登出
./bin/testclient -open go_test_001 -saveformation "1:1020001:1020001@1" -guide 1:1 -moreinfo -rename 测试昵称
```

## 一键部署（干净 Go 环境）

使用仓库根目录的 `deploy.sh` 一键部署到独立目录 `/home/yaoqifeng/blyx-go-deploy`，不依赖旧 Java 服务/目录（仅首次从旧部署复制 CSV/地图/静态页面等资源，之后完全独立）：

```bash
bash deploy.sh            # 构建并启动（保留已有 Go 数据库）
bash deploy.sh --reset    # 清空并重建全新的 Go 数据库 + Redis DB2（干净环境）
bash deploy.sh --restart  # 重新构建并重启（保留数据）
bash deploy.sh --stop     # 停止 Go 服务
bash deploy.sh --status   # 查看进程/端口/数据库状态
```

部署使用独立的 MySQL 库：`x1_go_game`、`x1_go_log`、`x1_go_backstage`、`x1_go_backlog`、`x1_go_cross`，Redis 使用 DB2；不会读写原 Java 的 `x1_4_game` 等库。默认地址：游戏 `http://localhost/`（未登录会自动跳转账号页 `http://localhost/account/` 注册/登录，账号保存在 `x1_go_backstage.account`），后台 `http://localhost/admin/`，GM 管理后台 `http://localhost/gm/`（默认 admin / 123456）。

配置说明（`configs/gameserver.properties`，字段名与 Java `application.properties` 一致）：
`game.server.id`、`game.server.platformid`、`game.server.port`、`game.debug.mode`、`game.netty.idle`、`csv.file.path`、`database.config.file`。
测试时可用环境变量 `BLYX_DSN` 覆盖数据库连接串。

## 与 Java 版的对应关系（节选）

| Java | Go |
|---|---|
| `X1GameServer` + `NettyLifecycle` | `cmd/gameserver` + `internal/gateway` |
| `WebSocketChannelInitializer` / `BinaryFrameDecoder` | `gorilla/websocket` 二进制帧 |
| `NettyHandler` + `PlayerActor`（Akka） | `gateway.Server` 读循环 + 每会话 `worker` 串行邮箱 |
| `PlayerContext` | `internal/session.Session` |
| `MessageWrapper` / `proto_id` | `internal/protocol` + `internal/pbmap`（从 descriptor 读 `Proto.ID`） |
| `@PlayerCmd` + `PlayerCmdRegister` | `handler.Registry.Register` |
| `PlayerHandler.login/logout/heartBeat/changeName` | `internal/handler/player.go` + `internal/game/service.go` |
| `TipsHelper` / `BusinessException` / `TipsCode` | `internal/bizerr` + 网关 `TipsMessage` 推送 |
| `gaming-db` DAO（自动 DDL/缓存） | `internal/store`（显式 SQL，沿用现有表） |
| `x1-design` NameRandomCache | `internal/design.NameRandom`（读 `M名字随机_NameRandom.csv`） |
| `gaming-agent` 字节码增强 | 不复刻，相关能力（GM/热更）后续另行设计 |

## 许可

内部项目，未声明开源许可。
