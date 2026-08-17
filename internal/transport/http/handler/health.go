package handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"net/http"
	"stugo/internal/database"
	"time"
)

type HealthHandler struct {
	db *database.Database
}

func NewHealthHandler(db *database.Database) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

func (h *HealthHandler) Healthz(c *gin.Context) {
	dbStatus := "ok"

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		dbStatus = "error"
	}

	c.JSON(http.StatusOK, gin.H{
		"server":   "ok",
		"database": dbStatus,
	})
}

func (h *HealthHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, "pong")
}
