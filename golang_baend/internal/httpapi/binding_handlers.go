package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"esp32mq-backend/internal/store"
)

func getCurrentAccess(c *gin.Context) (*store.UserAccess, bool) {
	access := c.MustGet(ctxAccessKey).(*store.UserAccess)
	isAdmin := false
	for _, rc := range access.User.RoleCodes {
		if rc == "admin" {
			isAdmin = true
			break
		}
	}
	return access, isAdmin
}

func (s *Server) handleCreateBindTicket(c *gin.Context) {
	access, _ := getCurrentAccess(c)
	ticket, err := s.store.CreateBindTicket(c.Request.Context(), access.User.ID, 5*time.Minute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ticket)
}

type bindDeviceRequest struct {
	DeviceID string `json:"device_id" binding:"required"`
	Alias    string `json:"alias"`
}

func (s *Server) handleBindDevice(c *gin.Context) {
	access, _ := getCurrentAccess(c)
	var req bindDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "device_id 不能为空"})
		return
	}
	if err := s.store.BindDeviceManual(c.Request.Context(), access.User.ID, req.DeviceID, req.Alias); err != nil {
		if errors.Is(err, store.ErrDeviceAlreadyBound) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.hub.Broadcast("device_bound", map[string]interface{}{
		"device_id": req.DeviceID,
		"user_id":   access.User.ID,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true, "device_id": req.DeviceID})
}

type updateAliasRequest struct {
	Alias string `json:"alias" binding:"required"`
}

func (s *Server) handleUpdateDeviceAlias(c *gin.Context) {
	access, isAdmin := getCurrentAccess(c)
	deviceID := c.Param("id")
	var req updateAliasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "alias 不能为空"})
		return
	}
	if err := s.store.UpdateDeviceAlias(c.Request.Context(), access.User.ID, isAdmin, deviceID, req.Alias); err != nil {
		if errors.Is(err, store.ErrDeviceAccessDenied) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleUnbindDevice(c *gin.Context) {
	access, isAdmin := getCurrentAccess(c)
	deviceID := c.Param("id")
	if err := s.store.UnbindDevice(c.Request.Context(), access.User.ID, isAdmin, deviceID); err != nil {
		if errors.Is(err, store.ErrDeviceAccessDenied) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
