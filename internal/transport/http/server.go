package http

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"stugo/internal/config"
	"stugo/internal/database"
	"stugo/internal/middleware"
	"stugo/internal/session"
	"stugo/internal/valkey"
	"stugo/pkg/logger"
	"time"
)

type HttpServer struct {
	server  *http.Server
	router  *gin.Engine
	log     *logger.Logger
	db      *database.Database
	vk      *valkey.Valkey
	session *session.Session
	config  *config.Config
}

func NewServer(log *logger.Logger, cfg *config.Config, db *database.Database, vk *valkey.Valkey) (*HttpServer, error) {
	r := gin.New()

	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}

	r.Use(middleware.Recovery(log))
	r.Use(middleware.CORS(cfg.CorsOrigins))
	r.Use(middleware.Logger(log))
	r.Use(middleware.SecurityHeaders())

	httpServer := &HttpServer{
		log:     log,
		router:  r,
		db:      db,
		vk:      vk,
		config:  cfg,
		session: session.NewSession(vk.Client, cfg.Session),
		server: &http.Server{
			Handler: r,
			Addr:    fmt.Sprintf(":%d", cfg.Port),
		},
	}

	registerRoutes(httpServer)

	return httpServer, nil
}

func (s *HttpServer) Run() error {
	s.log.Info("http server listening", zap.String("addr", s.server.Addr))

	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}

func (s *HttpServer) Shutdown(timeout time.Duration) error {
	s.log.Info("http server shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return s.server.Shutdown(ctx)
}
