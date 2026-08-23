package http

import (
	"stugo/internal/repository"
	"stugo/internal/service"
	"stugo/internal/transport/http/handler"
)

func registerRoutes(server *HttpServer) {
	userRepo := repository.NewUserRepo(server.db)

	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo, server.vk, &server.config.GoogleOauth)

	healthHandler := handler.NewHealthHandler(server.db, server.vk)
	authHandler := handler.NewAuthHandler(authService, server.session, server.log, server.config)
	userHandler := handler.NewUserHandler(userService, server.log)

	r := server.router
	v1 := r.Group("/api/v1")

	v1.GET("/healthz", healthHandler.Healthz)
	v1.GET("/health/ping", healthHandler.Ping)

	auth := v1.Group("/auth")
	{
		auth.GET("/google", authHandler.GoogleLogin)
		auth.GET("/google/cb", authHandler.GoogleCallback)
	}

	user := v1.Group("/users")
	{
		user.GET("/:id", userHandler.GetUserById)
		user.POST("", userHandler.CreateUser)
	}
}
