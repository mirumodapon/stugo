package handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"net/http"
	"stugo/internal/database"
	"stugo/internal/valkey"
	"time"
)

type HealthHandler struct {
	db *database.Database
	vk *valkey.Valkey
}

func NewHealthHandler(db *database.Database, vk *valkey.Valkey) *HealthHandler {
	return &HealthHandler{
		db: db,
		vk: vk,
	}
}

func (h *HealthHandler) Healthz(c *gin.Context) {
	var (
		dbStatus = "ok"
		vkStatus = "ok"
	)

	dbCtx, dbCancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer dbCancel()

	if err := h.db.Ping(dbCtx); err != nil {
		dbStatus = "error"
	}

	vkCtx, vkCancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer vkCancel()

	if err := h.vk.Ping(vkCtx); err != nil {
		vkStatus = "error"
	}

	c.JSON(http.StatusOK, gin.H{
		"server":   "ok",
		"database": dbStatus,
		"valkey":   vkStatus,
	})
}

func (h *HealthHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, "pong")
}
