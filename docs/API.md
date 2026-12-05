# API 接口文档

后端默认监听 `:8000`（由 `api.port` 配置）。除 `/health` 外，业务接口均挂载在 `/api` 前缀下。

## 健康检查

### `GET /health`

```json
{
  "status": "healthy",
  "timestamp": "2026-10-29T16:00:00+08:00",
  "version": "1.0.0",
  "sniffer": {
    "active": true,
    "last_packet": "2026-10-29T15:59:58+08:00",
    "seconds_since": 2.1,
    "stale": false
  }
}
```

`sniffer.stale = true` 表示超过 60 秒未收到任何抓包（网卡/信道异常排查入口）。

## 实时统计

### `GET /api/stats`

返回抓包与处理器的实时统计（总包数、过滤数、解析成功/失败、队列状态等）。

## 无人机

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/drones/` | 活跃无人机列表 |
| GET | `/api/drones/:mac` | 单机详情（含最新消息字段） |
| GET | `/api/drones/:mac/trajectory` | 飞行轨迹（时间序列坐标） |
| GET | `/api/drones/:mac/export` | 导出单机数据（JSON / CSV，`?format=`） |
| GET | `/api/drones/search` | 搜索无人机（按 Basic ID / MAC） |
| GET | `/api/drones/statistics` | 无人机统计（数量、协议分布等） |

## 告警

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/alerts/` | 告警列表 |
| POST | `/api/alerts/` | 创建告警规则 |
| GET | `/api/alerts/:id` | 告警详情 |
| POST | `/api/alerts/:id/resolve` | 标记解决 |
| GET | `/api/alerts/statistics` | 告警统计 |
| DELETE | `/api/alerts/clear` | 清空告警 |
| GET | `/api/alerts/search` | 搜索告警 |

## 系统

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/system/info` | 系统信息（主机、运行时长、抓包状态等） |
| GET | `/api/system/config` | 当前生效配置 |

## 调试（`debug.enabled: true` 时使用）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/debug/stats` | 抓包漏斗统计：total_captured / beacon_filtered / oui_filtered / parse_success / parse_failed |
| GET | `/api/debug/packets?limit=50` | 最近解析报文记录（时间、MAC、RSSI、原始 hex、阶段、协议、错误），limit 上限 200 |
| POST | `/api/debug/reset` | 重置调试统计与报文缓冲 |

## WebSocket

### `WS /ws`

连接后服务端实时推送无人机数据（位置、身份、高度、速度、协议类型等消息），毫秒级更新；前端 TUI（`ridparse -tui`）与 Web 前端共用此通道。

- 客户端发送缓冲 256 条，服务端支持广播压缩与慢客户端剔除（见 `pkg/ws/`）
- Nginx 反代需配置 `Upgrade` / `Connection` 头（`deploy/nginx.conf` 已配置）
