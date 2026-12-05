# 架构说明

## 总体架构

项目采用前后端分离架构：Go 后端负责 WiFi 抓包、协议解析、数据存储与 API 服务；Vue 3 前端负责地图可视化与交互；二者通过 REST API + WebSocket 通信。

```
                    ┌─────────────────────────────────────────────┐
                    │              树莓派 (rpi3 / rpi5)            │
                    │                                             │
 2.4GHz WiFi ──────▶│  wlanX (monitor mode)                       │
 Beacon / NAN 帧    │      │                                      │
                    │      ▼                                      │
                    │  ┌─────────┐   ┌─────────┐   ┌──────────┐   │
                    │  │ Sniffer │──▶│ Parser  │──▶│Processor │   │
                    │  │ gopacket│   │ ASTM/GB │   │ 聚合+落库 │   │
                    │  └─────────┘   └─────────┘   └────┬─────┘   │
                    │                                   │         │
                    │                          ┌────────┴───────┐ │
                    │                          │ SQLite (WAL)   │ │
                    │                          └────────┬───────┘ │
                    │                                   │         │
                    │                 ┌─────────────────▼───────┐ │
                    │                 │ Gin API Server :8000    │ │
                    │                 │  REST /api/*  +  WS /ws │ │
                    │                 └─────────────────┬───────┘ │
                    └───────────────────────────────────┼─────────┘
                                                        │ HTTP / WebSocket
                                              ┌─────────▼─────────┐
                                              │   Vue 3 前端       │
                                              │ Leaflet + 高德瓦片  │
                                              └───────────────────┘
```

## 后端模块划分

Go module 名为 `remoteid-monitor`（Go 1.25），目录职责如下：

| 路径 | 职责 |
|------|------|
| `cmd/remoteid/` | 后端服务入口：加载配置 → 初始化 SQLite → 启动 Manager（抓包引擎）→ 启动 Gin API |
| `cmd/ridparse/` | TUI / 离线分析命令行工具，支持实时抓包、pcap 文件解析、WebSocket TUI 三种模式 |
| `internal/drone/` | 核心抓包与解析引擎 |
| `internal/api/` | Gin HTTP 服务：路由注册、drones / alerts / system / debug 处理器、WebSocket handler |
| `internal/db/` | SQLite 持久层（WAL 模式）：schema、drone_repo、alert_repo、导出 |
| `internal/config/` | 配置加载 / 环境变量覆盖 / 热重载（fsnotify）/ 校验 |
| `internal/debug/` | 抓包调试：原子计数器 + 最近报文环形缓冲（供 `/api/debug/*` 使用） |
| `pkg/types/` | 跨包共享的数据模型（Drone / DroneMessage 等） |
| `pkg/ws/` | 通用 WebSocket 组件：Manager、Client、广播、压缩、健康检查、重连弹性 |

### internal/drone 内部数据流

```
Sniffer ──RawPacket──▶ chan (buffer 1000) ──▶ RemoteIDParser ──▶ Processor ──▶ ws.Manager 广播
   │                                       (astm.go            (聚合多消息、     + db 落库
   │ gopacket/pcap 抓取                     gb42590.go          无人机状态维护)     (drone_repo)
   │ Beacon + NAN Action Frame              gb46750.go)
```

- **Manager**（`manager.go`）：统一编排 Sniffer / Parser / Processor 生命周期，维护抓包统计（总包数、解析错误、最近丢弃/解析成功的 hex）。
- **Sniffer**（`sniffer.go`）：基于 gopacket/pcap 打开监控接口，过滤 2.4GHz Beacon 帧（IEEE 802.11 Element ID `0xDD`）与 NAN Action Frame（subtype 13），产出 `RawPacket`。
- **Parser**（`parser.go`）：根据 OUI `FA:0:BC` + OUI_Type `0x0D` 提取 payload，按协议头自动分流到 `astm.go` / `gb42590.go` / `gb46750.go`。
- **Processor**（`processor.go`）：将同机的 Basic ID / Location / System 等消息聚合为无人机状态，推送 WebSocket 并写入数据库。

## 前端结构

```
frontend/src/
├── App.vue                  # 根组件（整体布局）
├── main.js                  # 入口：Pinia / Router 装配
├── components/
│   ├── MapArea.vue          # Leaflet 地图主区域（高德矢量/影像瓦片）
│   ├── Sidebar.vue          # 侧边栏（无人机列表 / 详情）
│   ├── Splitter.vue         # 分栏拖拽
│   └── icons/               # 图标组件（Drone / Refresh / Spinner）
├── stores/drones.js         # Pinia 状态：无人机实时数据（WS 推送 + HTTP 兜底）
├── composables/useDataSync.js  # 数据同步组合式函数
└── utils/                   # api.js（axios 封装）/ leaflet-setup.js / helpers.js / logger.js
```

- 地图瓦片：开发环境通过 Vite proxy 将 `/amap-vec`、`/amap-img` 代理到高德服务器；生产环境由 Nginx 做同样的瓦片代理。
- API/WS：开发环境 Vite proxy 转发到后端（默认 `rpi5.lan:8000`，可在 `vite.config.js` 修改）；生产环境前后端同源，由 Nginx 反代 `/api` 与 `/ws`。

## 数据库

SQLite 单文件数据库（WAL 模式），默认路径见 `config.yaml` 的 `database.path`。主要表：

- 无人机表：MAC、Basic ID、最新位置/高度/速度、首末发现时间等
- 轨迹点：按时间序列记录每架无人机的位置
- 告警表：告警规则创建、触发、解决状态

## 部署形态

| 形态 | 说明 |
|------|------|
| 树莓派裸机（主力） | `deploy.sh` rsync 源码 + 远程 `go build` + systemd 服务（`CAP_NET_RAW`/`CAP_NET_ADMIN`） |
| Docker | `deploy/docker-compose.yml`，backend 使用 host 网络访问无线网卡，frontend 由 Nginx 反代 |
| 本地开发 | 后端 `go run ./cmd/remoteid/`（需 root/能力抓包），前端 `npm run dev` |
