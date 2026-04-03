#!/bin/bash

# NPC 客户端启动脚本
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$SCRIPT_DIR/npc_darwin_arm64"
LOG="$SCRIPT_DIR/npc.log"
PID_FILE="$SCRIPT_DIR/npc.pid"

# 启动参数（必须修改 CLIENT_ID 和 SERVER_ADDR）
CLIENT_ID="my-client-1"       # 客户端唯一标识，自定义（任意字符串）
SERVER_ADDR="1.2.3.4"         # NPS 服务器公网 IP（必须修改）
CONTROL_PORT="8024"
TUNNEL_PORT="8025"

start() {
    if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        echo "NPC 已在运行 (PID=$(cat "$PID_FILE"))，请勿重复启动"
        exit 1
    fi

    if [ "$SERVER_ADDR" = "1.2.3.4" ]; then
        echo "请先修改脚本中的 SERVER_ADDR 为实际的 NPS 服务器地址"
        exit 1
    fi

    echo "正在启动 NPC..."
    nohup "$BIN" \
        -id           "$CLIENT_ID"    \
        -server       "$SERVER_ADDR"  \
        -control-port "$CONTROL_PORT" \
        -tunnel-port  "$TUNNEL_PORT"  \
        -log "$LOG" \
        > /dev/null 2>&1 &

    echo $! > "$PID_FILE"
    sleep 1

    if kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        echo "NPC 启动成功 (PID=$(cat "$PID_FILE"))"
        echo "连接服务器: $SERVER_ADDR  客户端ID: $CLIENT_ID"
        echo "日志文件: $LOG"
    else
        echo "NPC 启动失败，请检查日志: $LOG"
        rm -f "$PID_FILE"
        exit 1
    fi
}

stop() {
    if [ ! -f "$PID_FILE" ]; then
        echo "NPC 未运行"
        exit 0
    fi
    PID=$(cat "$PID_FILE")
    if kill -0 "$PID" 2>/dev/null; then
        kill "$PID"
        rm -f "$PID_FILE"
        echo "NPC 已停止 (PID=$PID)"
    else
        echo "进程不存在，清理 PID 文件"
        rm -f "$PID_FILE"
    fi
}

status() {
    if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        echo "NPC 运行中 (PID=$(cat "$PID_FILE"))"
    else
        echo "NPC 未运行"
    fi
}

restart() {
    stop
    sleep 1
    start
}

case "$1" in
    start)   start   ;;
    stop)    stop    ;;
    restart) restart ;;
    status)  status  ;;
    *)
        echo "用法: $0 {start|stop|restart|status}"
        echo ""
        echo "  start   — 后台启动 NPC"
        echo "  stop    — 停止 NPC"
        echo "  restart — 重启 NPC"
        echo "  status  — 查看运行状态"
        exit 1
        ;;
esac
