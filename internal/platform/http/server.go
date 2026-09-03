package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kzankpe/sturdy-octo-train/internal/platform/config"
)

type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

func NewServer(
	cfg config.AppConfig,
	logger *slog.Logger,
	router *gin.Engine,
) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr: fmt.Sprintf(
				":%d",
				cfg.Port,
			),
			Handler: router,

			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,

			ReadHeaderTimeout: 5 * time.Second,
		},

		logger: logger,
	}
}

func (s *Server) Start() error {
	s.logger.Info(
		"HTTP server starting",
		slog.String(
			"address",
			s.httpServer.Addr,
		),
	)

	err := s.httpServer.ListenAndServe()

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *Server) Shutdown(
	ctx context.Context,
) error {
	s.logger.Info("HTTP server shutting down")

	return s.httpServer.Shutdown(ctx)
}
