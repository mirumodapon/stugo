package http

import (
	"stugo/internal/transport/http/handler"
)

func registerRoutes(server *HttpServer) {
	healthHandler := handler.NewHealthHandler(server.db, server.vk)

	r := server.router
	v1 := r.Group("/api/v1")

	v1.GET("/healthz", healthHandler.Healthz)
	v1.GET("/health/ping", healthHandler.Ping)
}
