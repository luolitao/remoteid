# Remote ID 协议说明

三种协议均使用相同的 IEEE 802.11 **Vendor Specific IE**（Element ID `0xDD`），通过 **OUI** `FA:0:BC` + **OUI_Type** `0x0D` 承载 Remote ID 数据。解析器自动区分协议：

| 协议 | 识别方式 | 消息格式 |
|------|---------|---------|
| **ASTM F3411-22a / ASD-STAN prEN 4709-002** | Header 低 4 位 = `0x2` | 25 字节固定消息 |
| **GB 42590-2023** | Header 低 4 位 = `0x1` | 25 字节固定消息（方向 12 位编码） |
| **GB 46750**（国标变长格式） | `data[0] == 0xFF` | 变长自定义格式（数据标识位表） |

## ASTM F3411-22a / ASD-STAN prEN 4709-002

- 协议版本：`2`（Header 字节低 4 位）
- 消息类型：Basic ID(0) / Location(1) / Authentication(2) / Self ID(3) / System(4) / Operator ID(5)
- 经纬度：4 字节 int32 小端 × 1e-7
- Location 消息字段：Status(4bit) + Direction(1B, 0-180° + EW 标志) + SpeedH(1B) + SpeedV(1B) + Lat(4B LE) + Lon(4B LE) + AltBaro(2B LE) + AltGeo(2B LE) + Height(2B LE) + Accuracy(3B) + Timestamp(2B LE)
- 参考实现：`backend/internal/drone/astm.go`

## GB 42590-2023

- 协议版本：`1`（Header 字节低 4 位），与 ASTM 共用 OUI
- 方向编码：12 位（高 4 位在 flags 低 4 位 + 低 8 位单独字节）× 360/65535
- 无效值定义：`0xFFFF` = 无效方向，`0x7FFFFFFF` = 无效坐标，`0xFFFF` = 无效高度
- 支持 Packed 格式（消息类型 `0xF`），一包携带多条消息
- 参考实现：`backend/internal/drone/gb42590.go`

## GB 46750（国标变长格式）

- 识别魔数：payload 首字节 `0xFF`
- Wire 格式：`[DataType:1B=0xFF] [Version:1B] [Length:1B] [数据标识Flags:1~3B] [数据内容:变长]`
  - Version 高 3 位为 major、低 5 位为 minor
  - Flags 按 Bit 0 扩展位逐字节判断结束，3 字节 × 7 位 = 21 个数据项（001-021）按需组合
- 编码要点：
  - 坐标：int32 小端，值 × 10^7（`lng|lat` 顺序），`0x7FFFFFFF` 表示无效
  - 高度：`(raw/2.0) - 1000.0`（大地/气压/遥控站高度）或 `(raw/2.0) - 9000.0`（相对高度）
  - 方向：2 字节 uint16 LE × 0.1°
  - 时间戳：6 字节小端 Unix 毫秒
- 字典（机型/状态/坐标系/各类精度枚举）见 `gb46750.go` 中的查表常量
- 参考实现：`backend/internal/drone/gb46750.go`

## NAN Service Discovery

通过 Action Frame（subtype 13）承载，Wi-Fi Alliance OUI `50:6F:9A` 内嵌 Remote ID 数据，与 Beacon 帧走同一套解析入口。

## 抓包要点

- 网卡需处于 monitor 模式（可用 `backend/interface-monitor.sh <iface>` 设置）
- 2.4GHz 场景监听信道由配置 `network.channel` 指定（如信道 6 / 2437 MHz）
- 调试：开启 `debug: true` 后可通过 `/api/debug/stats`、`/api/debug/packets` 查看逐包过滤、OUI 过滤、解析成败统计与原始 hex
