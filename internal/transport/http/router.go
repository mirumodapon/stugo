package http

import (
	"github.com/gin-gonic/gin"
	"stugo/internal/transport/http/handler"
)

func registerRoutes(r *gin.Engine) {
	healthHandler := handler.NewHealthHandler()

	v1 := r.Group("/api/v1")

	v1.GET("", healthHandler.Healthz)
	v1.GET("/ping", healthHandler.Ping)
}
