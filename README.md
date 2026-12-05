# Remote ID Monitor — 无人机远程识别监控系统

基于 WiFi 抓包的无人机 Remote ID 监控系统，支持 **ASTM F3411-22a / ASD-STAN**（国际标准）、**GB 42590-2023**（中国国标）和 **GB 46750-2025**（中国国标变长格式）三种协议。部署于树莓派，通过 2.4GHz WiFi 监控模式实时捕获无人机 Beacon 帧和 NAN Service Discovery Frame 中 Vendor Specific IE 的身份和位置信息，并在 Leaflet 地图上实时展示。

## 功能特性

- **多协议支持**：ASTM F3411-22a / ASD-STAN prEN 4709-002 + GB 42590-2023 + GB 46750-2025
- **实时监控**：WebSocket 推送无人机位置、身份、高度、速度等数据（毫秒级更新）
- **地图可视化**：Leaflet 地图实时展示无人机位置和飞行轨迹（高德矢量/影像瓦片）
- **轨迹回放**：支持历史轨迹查询与回放
- **TUI 命令行工具**：终端内卡片式展示无人机实时状态，支持本地开发机远程连接树莓派
- **离线分析**：支持 pcap/pcapng 文件离线解析
- **告警管理**：自定义告警规则，支持创建/解决/统计
- **数据导出**：支持 JSON / CSV 格式导出
- **抓包调试**：内置逐包统计与原始 hex 调试接口（`/api/debug/*`）

## 项目结构

```
remoteid-monitor/
├── backend/                # Go 后端
│   ├── cmd/
│   │   ├── remoteid/       # 后端服务入口（API + 抓包引擎）
│   │   └── ridparse/       # TUI / 离线分析命令行工具
│   ├── internal/
│   │   ├── api/            # Gin HTTP 路由与处理器（drones/alerts/system/debug/ws）
│   │   ├── config/         # 配置加载、环境变量覆盖、热重载、校验
│   │   ├── db/             # SQLite 持久层（schema / drone_repo / alert_repo / export）
│   │   ├── drone/          # 核心引擎：Sniffer → Parser → Processor（astm/gb42590/gb46750）
│   │   └── debug/          # 抓包调试计数器与报文环形缓冲
│   ├── pkg/
│   │   ├── types/          # 跨包共享数据模型
│   │   └── ws/             # 通用 WebSocket 组件（Manager/Client/广播/压缩/弹性）
│   ├── build.sh            # 树莓派本机构建 + systemd 安装脚本
│   ├── deploy.sh           # 一键部署脚本（rsync + 远程编译，默认 rpi5.lan）
│   ├── interface-monitor.sh# 网卡监控模式设置脚本
│   ├── config.yaml         # 运行配置（含环境特定参数）
│   └── config.yaml.example # 配置样例
├── frontend/               # Vue 3 前端（Leaflet 地图 / Pinia / Vite）
├── tools/spoofer/          # RID 信号模拟器串口控制端（Flask Web）
├── deploy/                 # Docker 部署（docker-compose + 前后端 Dockerfile + nginx.conf）
├── docs/                   # 详细文档
│   ├── ARCHITECTURE.md     # 架构与数据流
│   ├── PROTOCOL.md         # Remote ID 协议详解
│   ├── API.md              # API 接口文档
│   └── DEPLOYMENT.md       # 部署指南
├── legacy/                 # 历史代码归档（Python 后端 + 旧版前端，不再维护）
└── .github/workflows/ci.yml
```

## 技术栈

| 层级 | 技术 |
|------|------|
| **后端** | Go 1.25 + Gin + gopacket/pcap + gorilla/websocket + go-sqlite3 |
| **前端** | Vue 3 + Pinia + Vue Router + Leaflet + Tailwind CSS + Vite |
| **数据库** | SQLite（WAL 模式） |
| **通信** | REST API + WebSocket |
| **部署** | 树莓派 + systemd / Docker |

## 快速开始

### 环境要求

- Go 1.25+、Node.js 18+
- libpcap（WiFi 抓包依赖）
- 支持监控模式的 WiFi 网卡

### 后端启动

```bash
cd backend
cp config.yaml.example config.yaml   # 按需修改网卡/信道/端口
sudo ./interface-monitor.sh wlan2    # 网卡设为监控模式
go run ./cmd/remoteid/
```

### 前端启动

```bash
cd frontend
npm install
npm run dev    # http://localhost:8080，/api、/ws、高德瓦片由 Vite proxy 转发
```

### 部署到树莓派

后端部署在 2 台树莓派（`rpi3.lan` / `rpi5.lan`），rsync 源码 + 现场编译：

```bash
cd backend
./deploy.sh rpi3.lan    # 部署到 rpi3
./deploy.sh rpi5.lan    # 部署到 rpi5（默认目标）
```

自动完成：rsync → 远程 `go build` → 停服 → 部署到 `/opt/remoteid-monitor/` → 创建 systemd 服务 → 启服。详见 [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)。

### Docker 部署

```bash
cd deploy && docker-compose up -d
```

### TUI 命令行工具

```bash
cd backend && go build -o ridparse ./cmd/ridparse/
./ridparse -iface wlan1                      # 本机实时抓包
./ridparse -file capture.pcap                # 离线解析 pcap
./ridparse -tui -url http://rpi5.lan:8000    # 远程连接树莓派后端
```

## 配置说明

完整字段见 `backend/config.yaml.example`。核心项：

```yaml
network:
  interface: wlan2     # WiFi 监控接口
  channel: 6           # 监听信道（1-165）
api:
  port: "8000"
```

支持环境变量覆盖：`REMOTEID_MONITOR_DB_PATH` / `REMOTEID_MONITOR_IFACE` / `REMOTEID_MONITOR_PORT` / `REMOTEID_MONITOR_DEBUG`。配置文件修改支持热重载（fsnotify）。

## API 概览

| 端点 | 说明 |
|------|------|
| `GET /health` | 健康检查（含抓包活性 `sniffer.stale`） |
| `GET /api/drones/` | 活跃无人机列表 |
| `GET /api/drones/:mac` | 无人机详情 |
| `GET /api/drones/:mac/trajectory` | 飞行轨迹 |
| `GET /api/drones/:mac/export` | 单机数据导出（JSON/CSV） |
| `GET /api/alerts/` | 告警列表 / `POST` 创建 / `:id/resolve` 解决 |
| `GET /api/stats` | 实时抓包与解析统计 |
| `GET /api/system/info` | 系统信息 |
| `GET /api/debug/*` | 调试统计与逐包 hex（debug 模式） |
| `WS /ws` | WebSocket 实时推送 |

完整接口说明见 [docs/API.md](docs/API.md)。

## 协议说明

三种协议均使用相同的 **Vendor Specific IE**（IEEE 802.11 Element ID `0xDD`），通过 **OUI** `FA:0:BC` + **OUI_Type** `0x0D` 承载 Remote ID 数据，解析器自动区分：

| 协议 | 识别方式 | 消息格式 |
|------|---------|---------|
| **ASTM F3411-22a** | Header 低 4 位 = `0x2` | 25 字节固定消息（6 种类型） |
| **GB 42590-2023** | Header 低 4 位 = `0x1` | 25 字节固定消息（方向 12 位编码，支持 Packed） |
| **GB 46750-2025** | 魔数 `0xFF` | 变长自定义格式（数据标识位表，21 项按需组合） |

NAN Service Discovery 通过 Action Frame（subtype 13）承载，Wi-Fi Alliance OUI `50:6F:9A` 内嵌 Remote ID 数据。

各协议字段编码、无效值定义与抓包要点详见 [docs/PROTOCOL.md](docs/PROTOCOL.md)。

## 许可证

MIT
