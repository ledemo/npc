# NPC — 内网穿透客户端

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

NPC 是一个轻量级的内网穿透**客户端**，运行在内网机器上，主动连接 NPS 服务端并建立隧道，将公网流量转发到内网目标服务。

> 配套服务端：[github.com/ledemo/nps](https://github.com/ledemo/nps)

---

## 功能特性

- 主动连接 NPS 服务端，无需内网机器有公网 IP
- 自动心跳保活，断线自动重连
- 支持转发到同局域网内任意机器的任意端口
- 单文件无依赖，跨平台静态编译
- 支持后台运行，日志写文件

---

## 架构

```
公网用户
   │
   ▼
NPS 服务端（公网服务器）
   │
   ▼  隧道
NPC 客户端（内网机器，本程序）
   │
   ▼
内网目标服务（可以是本机或局域网内其他机器）
```

NPC 部署在内网后，端口映射规则在 [NPS 管理界面](https://github.com/ledemo/nps) 中配置，NPC 本身无需任何配置文件。

---

## 快速开始

### 1. 下载或编译

```bash
git clone https://github.com/ledemo/npc.git
cd npc

# 编译（当前平台）
go build -o npc .

# 交叉编译 Linux arm64（如树莓派）
GOOS=linux GOARCH=arm64 go build -o npc_linux_arm64 .

# 交叉编译 Linux amd64
GOOS=linux GOARCH=amd64 go build -o npc_linux_amd64 .
```

### 2. 启动客户端

```bash
# 使用启动脚本（推荐，先编辑 start.sh 填写服务端地址）
bash start.sh start

# 或直接运行
./npc \
  -id      my-client \
  -server  your-nps-server-ip \
  -control-port 8024 \
  -tunnel-port  8025
```

### 3. 在 NPS 管理界面添加映射规则

登录 NPS 管理界面，添加端口映射规则，`客户端 ID` 填写启动时指定的 `-id` 值。

---

## 启动参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `-id` | — | 客户端唯一标识（必填），对应 NPS 规则中的客户端 ID |
| `-server` | — | NPS 服务端公网 IP 或域名（必填） |
| `-control-port` | `8024` | NPS 控制端口 |
| `-tunnel-port` | `8025` | NPS 隧道数据端口 |
| `-log` | — | 日志文件路径（不填则只输出到终端） |

---

## 使用 start.sh 管理进程

```bash
bash start.sh start    # 后台启动
bash start.sh stop     # 停止
bash start.sh restart  # 重启
bash start.sh status   # 查看状态
```

启动前请编辑 `start.sh`，修改以下两项：

```bash
CLIENT_ID="my-client-1"   # 改为你的客户端 ID
SERVER_ADDR="1.2.3.4"     # 改为 NPS 服务端的公网 IP
```

---

## 内网穿透示意

NPC 安装在**电脑A（内网）**，可以穿透到**同局域网内任意机器**的端口：

```
公网 → NPS:5000 → NPC(电脑A) → 电脑A 的 127.0.0.1:5000  ✅
公网 → NPS:8080 → NPC(电脑A) → 电脑B 的 192.168.1.2:80  ✅
公网 → NPS:3306 → NPC(电脑A) → 电脑C 的 192.168.1.3:3306 ✅
```

电脑B、电脑C 上无需安装任何程序，只要电脑A 能访问到它们即可。

---

## 文档 & 教程

完整部署教程请参考：[https://doc.54beniao.com/kms/3258/3744](https://doc.54beniao.com/kms/3258/3744)

---

## 相关项目

| 项目 | 地址 | 说明 |
|------|------|------|
| NPS 服务端 | [github.com/ledemo/nps](https://github.com/ledemo/nps) | 部署在公网服务器上的服务端 |

---

## License

MIT
