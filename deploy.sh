#!/usr/bin/env bash
# 百练英雄 Go 版一键部署脚本（不依赖旧 Java 运行环境）
#
# 用法：
#   bash deploy.sh             # 首次部署/更新并启动（已有数据保留）
#   bash deploy.sh --reset     # 清空并重建全新的 Go 版数据库 + Redis DB2
#   bash deploy.sh --stop      # 停止 Go 版服务
#   bash deploy.sh --restart   # 重新构建并重启（保留数据）
#   bash deploy.sh --status    # 查看进程/端口/数据库状态
#
# 可用环境变量覆盖：
#   BLYX_DEPLOY_DIR   部署目录（默认 /home/yaoqifeng/blyx-go-deploy）
#   BLYX_ASSET_SRC    首次复制静态资源的来源（默认 /home/yaoqifeng/blyx/deploy，仅复制 CSV/地图/web/admin）
#   MYSQL_ROOT_USER   默认 root
#   MYSQL_ROOT_PASS   默认 123456
#   REDIS_PASS        默认 yy2024

set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEPLOY_DIR="${BLYX_DEPLOY_DIR:-/home/yaoqifeng/blyx-go-deploy}"
ASSET_SRC="${BLYX_ASSET_SRC:-/home/yaoqifeng/blyx/deploy}"
MYSQL_USER="${MYSQL_ROOT_USER:-root}"
MYSQL_PASS="${MYSQL_ROOT_PASS:-123456}"
REDIS_PASS="${REDIS_PASS:-yy2024}"

DB_GAME="x1_go_game"
DB_LOG="x1_go_log"
DB_BACKSTAGE="x1_go_backstage"
DB_BACKLOG="x1_go_backlog"
DB_CROSS="x1_go_cross"
REDIS_DB="2"

GAME_PORT=10014
GAME_HTTP_PORT=20014
CROSS_PORT=41001
BACK_PORT=9002

SQL_DIR="$REPO_DIR/deploy/sql"

run_sudo() {
  if [ "$(id -u)" = "0" ]; then
    "$@"
  elif [ -n "${SUDO_PASS:-}" ]; then
    printf '%s\n' "$SUDO_PASS" | sudo -S "$@"
  else
    sudo "$@"
  fi
}

port_up() { ss -ltn 2>/dev/null | grep -q "[:.]$1 "; }

wait_port() {
  local name="$1" port="$2" tries="${3:-60}"
  for _ in $(seq 1 "$tries"); do
    if port_up "$port"; then
      echo "[ok] $name 端口 $port 就绪"
      return 0
    fi
    sleep 1
  done
  echo "[!!] $name 端口 $port 未就绪" >&2
  return 1
}

mysql_exec() {
  MYSQL_PWD="$MYSQL_PASS" mysql -u"$MYSQL_USER" "$@"
}

stop_one() {
  local name="$1"
  local pidfile="$DEPLOY_DIR/run/$name.pid"
  if [ -f "$pidfile" ]; then
    local pid
    pid="$(cat "$pidfile" 2>/dev/null || true)"
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      echo "[..] 停止 $name (pid $pid)"
      kill "$pid" 2>/dev/null || true
      for _ in $(seq 1 20); do
        kill -0 "$pid" 2>/dev/null || break
        sleep 0.5
      done
      kill -9 "$pid" 2>/dev/null || true
    fi
    rm -f "$pidfile"
  fi
  # 兜底清理部署目录下的同名残留进程
  pkill -f "^$DEPLOY_DIR/bin/$name( |$)" 2>/dev/null || true
}

stop_all() {
  stop_one gameserver
  stop_one crossserver
  stop_one backstage
}

status_all() {
  echo "部署目录: $DEPLOY_DIR"
  for p in "$GAME_PORT" "$GAME_HTTP_PORT" "$CROSS_PORT" "$BACK_PORT"; do
    if port_up "$p"; then
      echo "  端口 $p: 监听中"
    else
      echo "  端口 $p: 未监听"
    fi
  done
  pgrep -af "$DEPLOY_DIR/bin/" || echo "  无 Go 进程"
  if command -v mysql >/dev/null 2>&1; then
    mysql_exec -e "SELECT table_schema, COUNT(*) AS tables_cnt FROM information_schema.tables WHERE table_schema IN ('$DB_GAME','$DB_LOG','$DB_BACKSTAGE','$DB_BACKLOG','$DB_CROSS') GROUP BY table_schema;" 2>/dev/null || true
  fi
}

copy_assets() {
  mkdir -p "$DEPLOY_DIR/data" "$DEPLOY_DIR/web" "$DEPLOY_DIR/admin"
  if [ ! -d "$DEPLOY_DIR/data/server-csv" ]; then
    if [ -d "$ASSET_SRC/config/server-csv" ]; then
      echo "[..] 复制 CSV 配置表"
      cp -a "$ASSET_SRC/config/server-csv" "$DEPLOY_DIR/data/server-csv"
    else
      echo "[!!] 找不到 CSV 目录: $ASSET_SRC/config/server-csv" >&2
      exit 1
    fi
  fi
  if [ ! -d "$DEPLOY_DIR/data/map-server" ] && [ -d "$ASSET_SRC/config/map-server" ]; then
    cp -a "$ASSET_SRC/config/map-server" "$DEPLOY_DIR/data/map-server"
  fi
  if [ ! -f "$DEPLOY_DIR/web/index.html" ]; then
    if [ -d "$ASSET_SRC/web" ]; then
      echo "[..] 复制 Web 客户端静态资源"
      cp -a "$ASSET_SRC/web/." "$DEPLOY_DIR/web/"
    else
      echo "[!!] 找不到 Web 静态资源: $ASSET_SRC/web" >&2
      exit 1
    fi
  fi
  if [ ! -f "$DEPLOY_DIR/admin/index.html" ] && [ -d "$ASSET_SRC/admin" ]; then
    echo "[..] 复制管理后台静态资源"
    cp -a "$ASSET_SRC/admin/." "$DEPLOY_DIR/admin/"
  fi
  if [ -f "$REPO_DIR/deploy/web/index.html" ]; then
    cp "$REPO_DIR/deploy/web/index.html" "$DEPLOY_DIR/web/index.html"
  fi
}

write_configs() {
  mkdir -p "$DEPLOY_DIR/configs"
  cp "$REPO_DIR/configs/gameserver.properties" "$DEPLOY_DIR/configs/gameserver.properties"
  cp "$REPO_DIR/configs/crossserver.properties" "$DEPLOY_DIR/configs/crossserver.properties"
  cp "$REPO_DIR/configs/backstage.properties" "$DEPLOY_DIR/configs/backstage.properties"
  cp "$REPO_DIR/configs/database.db" "$DEPLOY_DIR/configs/database.db"
  cp "$REPO_DIR/configs/crossserver.db" "$DEPLOY_DIR/configs/crossserver.db"
  cp "$REPO_DIR/configs/backstage.db" "$DEPLOY_DIR/configs/backstage.db"

  sed -i \
    -e "s|^csv.file.path=.*|csv.file.path=$DEPLOY_DIR/data/server-csv/|" \
    -e "s|^map.file.path=.*|map.file.path=$DEPLOY_DIR/data/map-server/|" \
    -e "s|^cross.server.ip=.*|cross.server.ip=127.0.0.1|" \
    -e "s|^cross.server.port=.*|cross.server.port=$CROSS_PORT|" \
    -e "s|^backstage.url=.*|backstage.url=http://127.0.0.1:$BACK_PORT|" \
    -e "s|^spring.redis.database=.*|spring.redis.database=$REDIS_DB|" \
    "$DEPLOY_DIR/configs/gameserver.properties"

  sed -i \
    -e "s|^csv.file.path=.*|csv.file.path=$DEPLOY_DIR/data/server-csv/|" \
    -e "s|^corss.server.port=.*|corss.server.port=$CROSS_PORT|" \
    -e "s|^backstage.url=.*|backstage.url=http://127.0.0.1:$BACK_PORT|" \
    -e "s|^database.config.file=.*|database.config.file=file:./crossserver.db|" \
    -e "s|^spring.redis.database=.*|spring.redis.database=$REDIS_DB|" \
    "$DEPLOY_DIR/configs/crossserver.properties"

  sed -i \
    -e "s|^server.port=.*|server.port=$BACK_PORT|" \
    "$DEPLOY_DIR/configs/backstage.properties"

  sed -i \
    -e "s/x1_4_game/$DB_GAME/g" \
    -e "s/x1_4_log/$DB_LOG/g" \
    "$DEPLOY_DIR/configs/database.db"
  sed -i -e "s/x1_cross_data/$DB_CROSS/g" "$DEPLOY_DIR/configs/crossserver.db"
  sed -i \
    -e "s/x1_backstage/$DB_BACKSTAGE/g" \
    -e "s/x1_backlog/$DB_BACKLOG/g" \
    -e "s/x1_4_game/$DB_GAME/g" \
    -e "s/x1_4_log/$DB_LOG/g" \
    "$DEPLOY_DIR/configs/backstage.db"
}

build_binaries() {
  export PATH="$PATH:/usr/local/go/bin:/home/yaoqifeng/go/bin"
  command -v go >/dev/null 2>&1 || { echo "[!!] 未找到 go 工具链" >&2; exit 1; }
  mkdir -p "$DEPLOY_DIR/bin"
  echo "[..] 构建 Go 二进制"
  (cd "$REPO_DIR" && go build -o "$DEPLOY_DIR/bin/gameserver" ./cmd/gameserver)
  (cd "$REPO_DIR" && go build -o "$DEPLOY_DIR/bin/crossserver" ./cmd/crossserver)
  (cd "$REPO_DIR" && go build -o "$DEPLOY_DIR/bin/backstage" ./cmd/backstage)
  (cd "$REPO_DIR" && go build -o "$DEPLOY_DIR/bin/testclient" ./cmd/testclient)
}

init_databases() {
  local reset="$1"
  if [ ! -d "$SQL_DIR" ]; then
    echo "[!!] 缺少 SQL 初始化目录: $SQL_DIR" >&2
    exit 1
  fi
  echo "[..] 初始化 MySQL 数据库"
  if [ "$reset" = "1" ]; then
    for db in "$DB_GAME" "$DB_LOG" "$DB_BACKSTAGE" "$DB_BACKLOG" "$DB_CROSS"; do
      mysql_exec -e "DROP DATABASE IF EXISTS \`$db\`;"
    done
  fi
  local pair src dst seed
  for pair in "$DB_GAME:$DB_GAME" "$DB_LOG:$DB_LOG" "$DB_BACKSTAGE:$DB_BACKSTAGE" "$DB_BACKLOG:$DB_BACKLOG" "$DB_CROSS:$DB_CROSS"; do
    src="${pair%%:*}"; dst="${pair##*:}"
    if [ "$reset" = "1" ] || ! mysql_exec -N -e "SHOW DATABASES LIKE '$dst';" 2>/dev/null | grep -q "^$dst$"; then
      mysql_exec -e "CREATE DATABASE \`$dst\` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"
      mysql_exec "$dst" < "$SQL_DIR/$src.sql"
      if [ "$dst" = "$DB_BACKSTAGE" ] && [ -f "$SQL_DIR/${dst}_seed.sql" ]; then
        mysql_exec "$dst" < "$SQL_DIR/${dst}_seed.sql"
      fi
      echo "[ok] 已创建干净数据库 $dst"
    fi
  done
}

start_services() {
  if ! pgrep -x mysqld >/dev/null; then
    echo "[..] 启动 MySQL"
    run_sudo service mysql start
  fi
  if ! pgrep -x redis-server >/dev/null; then
    echo "[..] 启动 Redis"
    run_sudo service redis-server start
  fi
  for _ in $(seq 1 30); do
    if port_up 3306 && port_up 6379; then break; fi
    sleep 1
  done
  port_up 3306 || { echo "[!!] MySQL 3306 未就绪" >&2; exit 1; }
  port_up 6379 || { echo "[!!] Redis 6379 未就绪" >&2; exit 1; }

  mkdir -p "$DEPLOY_DIR/logs" "$DEPLOY_DIR/run"
  stop_all

  start_one() {
    local name="$1" cfg="$2"
    echo "[..] 启动 $name"
    : > "$DEPLOY_DIR/logs/$name.log"
    (
      cd "$DEPLOY_DIR"
      setsid nohup "$DEPLOY_DIR/bin/$name" -c "$DEPLOY_DIR/configs/$cfg" >> "$DEPLOY_DIR/logs/$name.log" 2>&1 < /dev/null &
      echo $! > "$DEPLOY_DIR/run/$name.pid"
    )
  }

  start_one backstage backstage.properties
  wait_port backstage "$BACK_PORT"
  start_one crossserver crossserver.properties
  wait_port crossserver "$CROSS_PORT"
  start_one gameserver gameserver.properties
  wait_port gameserver "$GAME_PORT"
  wait_port "gameserver-http" "$GAME_HTTP_PORT"
}

write_nginx() {
  if ! command -v nginx >/dev/null 2>&1; then
    echo "[!] 未安装 nginx，跳过 Web/后台反向代理配置"
    return 0
  fi
  echo "[..] 配置 Nginx 反向代理"
  local conf
  conf=$(cat <<EOF
server {
    listen 80 default_server;
    listen [::]:80 default_server;
    server_name _;

    root $DEPLOY_DIR/web;
    index index.html;

    access_log /var/log/nginx/blyx_go_access.log;
    error_log /var/log/nginx/blyx_go_error.log;

    location = / {
        add_header Cache-Control "no-store" always;
        try_files /index.html =404;
    }

    location = /index.html {
        add_header Cache-Control "no-store" always;
    }

    location / {
        try_files \$uri \$uri/ =404;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:$BACK_PORT;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
    }

    location /admin/ {
        alias $DEPLOY_DIR/admin/;
        try_files \$uri \$uri/ /admin/index.html;
    }

    location /gm/ {
        add_header Cache-Control "no-store" always;
        proxy_pass http://127.0.0.1:$BACK_PORT;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
    }

    location /account/ {
        add_header Cache-Control "no-store" always;
        proxy_pass http://127.0.0.1:$BACK_PORT;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
    }

    gzip on;
    gzip_types application/javascript text/css application/json;
    gzip_min_length 1024;

    location /prod-api/ {
        proxy_pass http://127.0.0.1:$BACK_PORT/;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
    }
}
EOF
)
  mkdir -p "$DEPLOY_DIR/run"
  printf '%s\n' "$conf" > "$DEPLOY_DIR/run/nginx-site.conf"
  run_sudo install -m 644 "$DEPLOY_DIR/run/nginx-site.conf" /etc/nginx/sites-available/blyx-go
  run_sudo rm -f "$DEPLOY_DIR/run/nginx-site.conf"
  if [ -L /etc/nginx/sites-enabled/game ] || [ -f /etc/nginx/sites-enabled/game ]; then
    run_sudo rm -f /etc/nginx/sites-enabled/game
  fi
  run_sudo ln -sf /etc/nginx/sites-available/blyx-go /etc/nginx/sites-enabled/blyx-go
  run_sudo nginx -t >/dev/null
  if ! pgrep -x nginx >/dev/null; then
    run_sudo service nginx start
  else
    run_sudo nginx -s reload
  fi
}

MODE="${1:-deploy}"
case "$MODE" in
  --stop|stop)
    stop_all
    echo "[ok] 已停止 Go 版服务"
    exit 0
    ;;
  --status|status)
    status_all
    exit 0
    ;;
esac

RESET=0
SKIP_BUILD=0
for arg in "$@"; do
  case "$arg" in
    --reset) RESET=1 ;;
    --no-build) SKIP_BUILD=1 ;;
  esac
done

echo "=== 百练英雄 Go 版一键部署 ==="
echo "仓库: $REPO_DIR"
echo "部署: $DEPLOY_DIR"

mkdir -p "$DEPLOY_DIR"
if [ "$SKIP_BUILD" = "0" ]; then
  build_binaries
else
  echo "[..] 跳过构建，使用现有二进制"
fi
copy_assets
write_configs
init_databases "$RESET"

if [ "$RESET" = "1" ]; then
  echo "[..] 清空 Redis DB$REDIS_DB"
  redis-cli -a "$REDIS_PASS" -n "$REDIS_DB" FLUSHDB >/dev/null 2>&1 || true
fi

write_nginx
start_services

echo
echo "[ok] 部署完成"
echo "  游戏地址: http://localhost/  (未登录账号会自动跳转 /account/ 注册/登录)"
echo "  账号页面: http://localhost/account/"
echo "  管理后台: http://localhost/admin/  (默认账号 admin / 123456)"
echo "  GM后台:   http://localhost/gm/     (默认账号 admin / 123456)"
echo "  日志目录: $DEPLOY_DIR/logs"
echo "  数据库:   $DB_GAME / $DB_LOG / $DB_BACKSTAGE / $DB_BACKLOG / $DB_CROSS (MySQL)"
echo "  Redis:    DB$REDIS_DB"
echo "  停止命令: bash $0 --stop"
