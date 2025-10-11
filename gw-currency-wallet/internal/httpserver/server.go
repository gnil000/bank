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
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "gw-currency-wallet/docs"
)

type Server interface {
	Serve(ctx context.Context)
	AddSwagger()
	AddMiddleware(middleware gin.HandlerFunc)
}

type server struct {
	//logger zerolog.Logger
	router *gin.Engine
	config *ServerConfig
}

func NewServer(engine *gin.Engine, config *ServerConfig) Server {
	//log = logger.WithModule(log, "server")
	return &server{router: engine, config: config}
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
			//s.logger.Fatal().Err(err).Msg("listen")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) //INF: запихивает ожидаемые перечисленные сигналы в канал quit
	<-quit
	//s.logger.Info().Msg("Shutting down server...")

	localCtx, cancel := context.WithTimeout(ctx, s.config.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(localCtx); err != nil {
		//s.logger.Fatal().Err(err).Msg("Server shutdown")
	}

	<-localCtx.Done()
	//s.logger.Info().Msg("Server shutdown timeout of 5 seconds")
	//s.logger.Info().Msg("Server exiting")
}

func (s *server) AddMiddleware(middleware gin.HandlerFunc) {
	s.router.Use(middleware)
}

func (s *server) AddSwagger() {
	s.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
