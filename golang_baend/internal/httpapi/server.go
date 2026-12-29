package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"

	mqttclient "esp32mq-backend/internal/mqtt"
	"esp32mq-backend/internal/store"
	"esp32mq-backend/internal/ws"
)

type Server struct {
	store     *store.Store
	mqtt      *mqttclient.Client
	hub       *ws.Hub
	jwtSecret string
	jwtTTL    time.Duration
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(_ *http.Request) bool { return true },
}

func NewRouter(st *store.Store, mc *mqttclient.Client, hub *ws.Hub, jwtSecret string, jwtTTL time.Duration) *gin.Engine {
	s := &Server{
		store:     st,
		mqtt:      mc,
		hub:       hub,
		jwtSecret: jwtSecret,
		jwtTTL:    jwtTTL,
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Authorization"},
		MaxAge:          12 * time.Hour,
	}))

	api := r.Group("/api/v1")
	{
		// 公开接口
		api.GET("/health", s.handleHealth)
		api.POST("/auth/login", s.handleLogin)

		// 需要 JWT 登录态的接口
		authed := api.Group("")
		authed.Use(s.authMiddleware())
		{
			authed.GET("/auth/me", s.handleMe)
			authed.GET("/permissions", s.handleListPermissions)
			authed.GET("/ws", s.handleWS)

			// 设备与遥测（含多设备绑定与数据隔离）
			authed.GET("/devices", s.requirePerm("device:read"), s.handleListDevices)
			authed.POST("/devices/bind-ticket", s.requirePerm("device:read"), s.handleCreateBindTicket)
			authed.POST("/devices/bind", s.requirePerm("device:read"), s.handleBindDevice)
			authed.GET("/devices/:id", s.requirePerm("device:read"), s.handleGetDevice)
			authed.PUT("/devices/:id/alias", s.requirePerm("device:read"), s.handleUpdateDeviceAlias)
			authed.DELETE("/devices/:id/bind", s.requirePerm("device:read"), s.handleUnbindDevice)
			authed.GET("/devices/:id/telemetry", s.requirePerm("device:read"), s.handleQueryTelemetry)
			authed.GET("/devices/:id/commands", s.requirePerm("device:read"), s.handleListCommands)
			authed.POST("/devices/:id/commands", s.requirePerm("device:control"), s.handleSendCommand)

			// 账号管理
			authed.GET("/users", s.requirePerm("system:user"), s.handleListUsers)
			authed.POST("/users", s.requirePerm("system:user"), s.handleCreateUser)
			authed.PUT("/users/:id", s.requirePerm("system:user"), s.handleUpdateUser)
			authed.DELETE("/users/:id", s.requirePerm("system:user"), s.handleDeleteUser)

			// 角色与权限管理
			authed.GET("/roles", s.requirePerm("system:role"), s.handleListRoles)
			authed.POST("/roles", s.requirePerm("system:role"), s.handleCreateRole)
			authed.PUT("/roles/:id", s.requirePerm("system:role"), s.handleUpdateRole)
			authed.PUT("/roles/:id/grants", s.requirePerm("system:role"), s.handleUpdateRoleGrants)
			authed.DELETE("/roles/:id", s.requirePerm("system:role"), s.handleDeleteRole)

			// 动态菜单管理
			authed.GET("/menus", s.requirePerm("system:menu"), s.handleListMenus)
			authed.POST("/menus", s.requirePerm("system:menu"), s.handleCreateMenu)
			authed.PUT("/menus/:id", s.requirePerm("system:menu"), s.handleUpdateMenu)
			authed.DELETE("/menus/:id", s.requirePerm("system:menu"), s.handleDeleteMenu)
		}
	}

	return r
}

func (s *Server) handleHealth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	dbOK := s.store.Ping(ctx) == nil
	mqttOK := s.mqtt.IsConnected()
	status := http.StatusOK
	if !dbOK {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"ok":         dbOK && mqttOK,
		"db":         dbOK,
		"mqtt":       mqttOK,
		"ws_clients": s.hub.ClientCount(),
		"time":       time.Now().UTC(),
	})
}

func (s *Server) handleListDevices(c *gin.Context) {
	access, isAdmin := getCurrentAccess(c)
	devices, err := s.store.ListDevicesForUser(c.Request.Context(), access.User.ID, isAdmin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": devices})
}

func (s *Server) ensureDeviceAccess(c *gin.Context, deviceID string) bool {
	access, isAdmin := getCurrentAccess(c)
	allowed, err := s.store.CanUserAccessDevice(c.Request.Context(), access.User.ID, isAdmin, deviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return false
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": store.ErrDeviceAccessDenied.Error()})
		return false
	}
	return true
}

func (s *Server) handleGetDevice(c *gin.Context) {
	deviceID := c.Param("id")
	if !s.ensureDeviceAccess(c, deviceID) {
		return
	}
	d, err := s.store.GetDevice(c.Request.Context(), deviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, d)
}

func (s *Server) handleQueryTelemetry(c *gin.Context) {
	deviceID := c.Param("id")
	if !s.ensureDeviceAccess(c, deviceID) {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "120"))

	var fromPtr, toPtr *time.Time
	if v := c.Query("from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			fromPtr = &t
		}
	}
	if v := c.Query("to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			toPtr = &t
		}
	}

	points, err := s.store.QueryTelemetry(c.Request.Context(), deviceID, limit, fromPtr, toPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": points})
}

type sendCommandRequest struct {
	Payload json.RawMessage `json:"payload" binding:"required"`
}

func (s *Server) handleSendCommand(c *gin.Context) {
	deviceID := c.Param("id")
	if !s.ensureDeviceAccess(c, deviceID) {
		return
	}
	var req sendCommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}
	if !json.Valid(req.Payload) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload must be valid JSON"})
		return
	}

	ctx := c.Request.Context()
	if err := s.store.EnsureDevice(ctx, deviceID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	topic := s.mqtt.CommandTopic(deviceID)
	rec, err := s.store.CreateCommand(ctx, deviceID, topic, req.Payload, "queued", "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 自动注入 cmd_id 供设备 ACK 回执关联
	outbound := req.Payload
	var obj map[string]interface{}
	if err := json.Unmarshal(req.Payload, &obj); err == nil && obj != nil {
		obj["cmd_id"] = rec.ID
		if enriched, mErr := json.Marshal(obj); mErr == nil {
			outbound = enriched
		}
	}

	_, pubErr := s.mqtt.PublishCommand(deviceID, outbound)
	status := "sent"
	errMsg := ""
	if pubErr != nil {
		status = "failed"
		errMsg = pubErr.Error()
	}

	updated, err := s.store.UpdateCommandStatus(ctx, rec.ID, status, errMsg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	s.hub.Broadcast("command", updated)

	if pubErr != nil {
		c.JSON(http.StatusBadGateway, updated)
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (s *Server) handleListCommands(c *gin.Context) {
	deviceID := c.Param("id")
	if !s.ensureDeviceAccess(c, deviceID) {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	items, err := s.store.ListCommands(c.Request.Context(), deviceID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	s.hub.Add(conn)
	defer s.hub.Remove(conn)

	// 保持连接读取，用于感知客户端断开
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}
