package handler

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"stugo/internal/database"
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

	if err := h.db.Ping(); err != nil {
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
