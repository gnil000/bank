package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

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
	Serve(ctx context.Context)
	AddSwagger()
	AddMiddleware(middleware gin.HandlerFunc)
}

type server struct {
	logger zerolog.Logger
	router *gin.Engine
	config *ServerConfig
}

func NewServer(engine *gin.Engine, config *ServerConfig) Server {
	log := logger.WithModule(logger.GetLogger(), module)
	return &server{router: engine, config: config, logger: log}
}

func (s *server) Serve(ctx context.Context) {
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", s.config.Port),
		Handler:           s.router.Handler(),
		ReadTimeout:       s.config.ReadTimeout,
		WriteTimeout:      s.config.WriteTimeout,
		ReadHeaderTimeout: s.config.ReadHeaderTimeout,
		IdleTimeout:       s.config.IdleTimeout,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.FatalWithStack(s.logger, err, "listen error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	s.logger.Info().Msgf("Shutting down server in timeout %d...", s.config.ShutdownTimeout)

	localCtx, cancel := context.WithTimeout(ctx, s.config.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(localCtx); err != nil {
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
