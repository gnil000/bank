package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "gw-currency-wallet/docs"
	"gw-currency-wallet/pkg/logger"
)

const (
	module = "http_server"
)

type Server interface {
	Start(ctx context.Context)
	Stop(ctx context.Context)
	AddSwagger()
	AddMiddleware(middleware gin.HandlerFunc)
	GetShutdownTimeout() time.Duration
}

type server struct {
	srv    *http.Server
	logger zerolog.Logger
	router *gin.Engine
	config *ServerConfig
}

func NewServer(engine *gin.Engine, config *ServerConfig) Server {
	log := logger.WithModule(logger.GetLogger(), module)
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", config.Port),
		Handler:           engine.Handler(),
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		IdleTimeout:       config.IdleTimeout,
	}
	return &server{router: engine, config: config, logger: log, srv: srv}
}

func (s *server) Start(ctx context.Context) {
	go func() {
		if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.FatalWithStack(s.logger, err, "listen error")
		}
	}()
}

func (s *server) Stop(ctx context.Context) {
	s.logger.Info().Msgf("Shutting down server in timeout %d...", s.config.ShutdownTimeout)
	localCtx, cancel := context.WithTimeout(ctx, s.config.ShutdownTimeout)
	defer cancel()
	if err := s.srv.Shutdown(localCtx); err != nil {
		logger.FatalWithStack(s.logger, err, "Server shutdown")
	}
	<-localCtx.Done()
	s.logger.Info().Msgf("Server shutdown timeout of %d seconds", s.config.ShutdownTimeout)
	s.logger.Info().Msg("Server closed")
}

func (s *server) AddMiddleware(middleware gin.HandlerFunc) {
	s.router.Use(middleware)
}

func (s *server) AddSwagger() {
	s.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

func (s *server) GetShutdownTimeout() time.Duration {
	return s.config.ShutdownTimeout
}
