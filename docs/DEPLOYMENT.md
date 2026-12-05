# 部署指南

## 环境要求

| 组件 | 要求 |
|------|------|
| 后端 | Go 1.25+、libpcap（抓包依赖） |
| 前端 | Node.js 18+（生产构建 Node 20 推荐） |
| 硬件 | 支持监控模式（monitor mode）的 2.4GHz WiFi 网卡 |
| 权限 | 抓包需 root 或 `CAP_NET_RAW` + `CAP_NET_ADMIN` |

## 一、网卡监控模式（每次启动抓包前）

```bash
sudo backend/interface-monitor.sh wlan2   # 参数为监控网卡名
```

脚本执行：`ip link set <iface> down` → `iwconfig <iface> mode monitor` → `up`。

## 二、配置

```bash
cd backend
cp config.yaml.example config.yaml   # 按环境修改数据库路径、网卡、信道、端口
```

支持环境变量覆盖（优先级高于配置文件）：

| 环境变量 | 说明 |
|---------|------|
| `REMOTEID_MONITOR_DB_PATH` | SQLite 数据库路径 |
| `REMOTEID_MONITOR_IFACE` | 监控网卡 |
| `REMOTEID_MONITOR_PORT` | API 端口 |
| `REMOTEID_MONITOR_DEBUG` | 调试模式 |

配置文件支持热重载（fsnotify 监听，修改后自动生效，无需重启）。

## 三、树莓派部署（主力方案）

目标机：`rpi3.lan` / `rpi5.lan`，采用 **rsync 源码 + 现场编译**：

```bash
cd backend
./deploy.sh rpi5.lan        # 用法: ./deploy.sh [target_host] [user]，默认 rpi5.lan / pi
```

脚本自动完成：rsync 源码（排除 db/log/二进制）→ 远程 `go build` → 停服 → 部署到 `/opt/remoteid-monitor/` → 首次运行自动创建 systemd 服务 → 启服。

**前置条件**：目标树莓派需安装 `golang` 和 `libpcap-dev`。

### 本地构建脚本 `build.sh`

`build.sh` 面向**在树莓派本机直接构建安装**的场景：设置 `GOOS=linux GOARCH=arm64` 构建、可选 upx 压缩、安装到 `/opt/remoteid-monitor/` 并生成 systemd 服务（含 `CAP_NET_RAW`/`CAP_NET_ADMIN` 能力，无需 root 运行）。

### 常用运维命令

```bash
systemctl status remoteid-monitor
journalctl -u remoteid-monitor -f      # 查看日志（JSON 格式输出到 stdout）
curl http://rpi5.lan:8000/health       # 健康检查，关注 sniffer.stale
```

## 四、Docker 部署

```bash
cd deploy
docker-compose up -d
```

- `backend`：host 网络模式（访问无线网卡必需），数据卷 `remoteid-monitor-data` 挂载 `/tmp`
- `frontend`：Nginx 服务 80 端口，反代 `/api` 与 `/ws` 到 backend:8000，静态资源缓存 30 天
- 若不需要抓包仅跑 API：注释 `network_mode: host`，改用端口映射并追加 `cap_add: [NET_ADMIN, NET_RAW]`

## 五、前端

```bash
cd frontend
npm install
npm run dev        # 开发环境，:8080，/api、/ws、高德瓦片均由 Vite proxy 转发
npm run build      # 生产构建输出 dist/（terser 压缩、vendor 分包、移除 console.log）
```

- 开发代理目标默认 `rpi5.lan:8000`，在 `vite.config.js` 的 `server.proxy` 中修改。
- 生产环境前后端同源部署（Nginx），无需额外配置 API 地址。

## 六、TUI 命令行工具

```bash
cd backend && go build -o ridparse ./cmd/ridparse/

./ridparse -iface wlan1                      # 本机实时抓包（终端卡片式展示）
./ridparse -file capture.pcap                # pcap/pcapng 离线解析
./ridparse -tui                              # TUI 模式，连接本地后端
./ridparse -tui -url http://rpi5.lan:8000    # 远程连接树莓派后端
```

TUI 模式走 WebSocket 实时推送（毫秒级），HTTP 5 秒全量拉取兜底，断线自动重连。

## 七、测试信号源

`tools/spoofer/spoofer.py` 为 RID 信号模拟器的串口控制端（Flask Web 界面）：

```bash
pip install flask pyserial
python3 tools/spoofer/spoofer.py
```

- 网页选择 USB 串口（默认 `/dev/ttyUSB0`，115200 波特率），编辑 Basic ID / 高度 / 航线任务路径并下发，任务路径自动记录到 `paths.csv`
- 配合 ESP32 RID 模拟器硬件发射 Remote ID 信号，用于无真实无人机时的功能验证
