package http

import (
	"stugo/internal/repository"
	"stugo/internal/service"
	"stugo/internal/transport/http/handler"
)

func registerRoutes(server *HttpServer) {
	userRepo := repository.NewUserRepo(server.db)
	userService := service.NewUserService(userRepo)

	healthHandler := handler.NewHealthHandler(server.db, server.vk)
	userHandler := handler.NewUserHandler(userService, server.log)

	r := server.router
	v1 := r.Group("/api/v1")

	v1.GET("/healthz", healthHandler.Healthz)
	v1.GET("/health/ping", healthHandler.Ping)

	v1.GET("/users/:id", userHandler.GetUserById)
	v1.POST("/users", userHandler.CreateUser)
}
