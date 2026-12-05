package api

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"remoteid-monitor/internal/debug"
	"remoteid-monitor/internal/drone"
	"remoteid-monitor/pkg/ws"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func (s *Server) registerRoutes() {
	// 1. 健康检查
	s.engine.GET("/health", func(c *gin.Context) {
		health := gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
		}
		if s.statusProv != nil {
			lastPacket := s.statusProv.GetLastPacketTime()
			health["sniffer"] = gin.H{
				"active":        !lastPacket.IsZero(),
				"last_packet":   lastPacket.Format(time.RFC3339),
				"seconds_since": time.Since(lastPacket).Seconds(),
				"stale":         !lastPacket.IsZero() && time.Since(lastPacket) > 60*time.Second,
			}
		}
		c.JSON(http.StatusOK, health)
	})

	// 2. API 路由组
	api := s.engine.Group("/api")
	{
		api.GET("/stats", s.getRealtimeStats)

		drones := api.Group("/drones")
		{
			drones.GET("/", s.listDrones)
			drones.GET("/:mac", s.getDroneDetails)
			drones.GET("/:mac/trajectory", s.getTrajectory)
			drones.GET("/:mac/export", s.exportDroneData)
			drones.GET("/search", s.searchDrones)
			drones.GET("/statistics", s.getDroneStatistics)
		}

		alerts := api.Group("/alerts")
		{
			alerts.GET("/", s.listAlerts)
			alerts.POST("/", s.createAlert)
			alerts.GET("/:id", s.getAlertDetails)
			alerts.POST("/:id/resolve", s.resolveAlert)
			alerts.GET("/statistics", s.getAlertStatistics)
			alerts.DELETE("/clear", s.clearAlerts)
			alerts.GET("/search", s.searchAlerts)
		}

		system := api.Group("/system")
		{
			system.GET("/info", s.getSystemInfo)
			system.GET("/config", s.getConfig)
		}
	}

	// ========== 🆕 调试路由（抓包统计和详细数据） ==========
	debugGroup := s.engine.Group("/api/debug")
	{
		// 统计接口
		debugGroup.GET("/stats", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"total_captured":  debug.TotalCaptured.Load(),
				"beacon_filtered": debug.BeaconFiltered.Load(),
				"oui_filtered":    debug.OUIFiltered.Load(),
				"parse_success":   debug.ParseSuccess.Load(),
				"parse_failed":    debug.ParseFailed.Load(),
			})
		})

		// 抓包记录列表
		debugGroup.GET("/packets", func(c *gin.Context) {
			limit := 50
			if l := c.Query("limit"); l != "" {
				if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 200 {
					limit = n
				}
			}
			records := debug.Debugger.Get(limit)
			result := make([]gin.H, len(records))
			for i, r := range records {
				result[i] = gin.H{
					"time":     r.Time,
					"mac":      r.MAC,
					"rssi":     r.RSSI,
					"hex":      r.Payload,
					"stage":    r.Stage,
					"protocol": r.Protocol,
					"error":    r.Error,
				}
			}
			c.JSON(http.StatusOK, result)
		})

		// 重置统计（可选）
		debugGroup.POST("/reset", func(c *gin.Context) {
			debug.ResetStats()
			debug.Debugger = debug.NewDebugger(200)
			c.JSON(http.StatusOK, gin.H{"status": "reset"})
		})
	}

	// 3. WebSocket
	s.engine.GET("/ws", s.websocketHandler)
	slog.Info("所有 API 路由已注册")
}

// getRealtimeStats 返回实时的抓包与解析统计数据
func (s *Server) getRealtimeStats(c *gin.Context) {
	stats := gin.H{}
	if manager, ok := s.statusProv.(*drone.Manager); ok {
		stats["capture"] = manager.GetCaptureStats()
		stats["processor"] = manager.GetProcessor().GetProcessorStats()
	} else {
		stats["capture"] = gin.H{"status": "unavailable"}
		if s.processor != nil {
			stats["processor"] = s.processor.GetProcessorStats()
		}
	}
	c.JSON(http.StatusOK, stats)
}

// websocketHandler 处理 WebSocket 连接
func (s *Server) websocketHandler(c *gin.Context) {
	conn, err := s.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("WebSocket 升级失败", "error", err)
		return
	}
	client := &ws.Client{
		Conn:    conn,
		Send:    make(chan []byte, 256),
		IP:      c.ClientIP(),
		Created: time.Now(),
	}
	s.wsManager.Register(client)
	defer s.wsManager.Unregister(client)
	go client.WritePump()
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Warn("WebSocket 读取错误", "error", err)
			}
			break
		}
	}
}
