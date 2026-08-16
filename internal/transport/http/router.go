package http

import (
	"stugo/internal/transport/http/handler"
)

func registerRoutes(server *HttpServer) {
	healthHandler := handler.NewHealthHandler(server.db)

	r := server.router
	v1 := r.Group("/api/v1")

	v1.GET("", healthHandler.Healthz)
	v1.GET("/ping", healthHandler.Ping)
}
