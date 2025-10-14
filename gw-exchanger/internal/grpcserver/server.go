package grpcserver

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"gw-exchanger/internal/services/currency"
	"gw-exchanger/pkg/logger"
	exchange "gw-exchanger/pkg/proto"

	"google.golang.org/grpc"

	"github.com/rs/zerolog"
)

const (
	module = "grpc_server"
)

type GrpcServer interface {
	Start(ctx context.Context)
	Stop(ctx context.Context)
	GetShutdownTimeout() time.Duration
}

type ExchangeServer struct {
	service  currency.CurrencyService
	cfg      GrpcServerConfig
	log      zerolog.Logger
	grpc     *grpc.Server
	listener net.Listener
	exchange.UnimplementedExchangeServiceServer
}

func NewGrpcServer(service currency.CurrencyService, cfg GrpcServerConfig) GrpcServer {
	log := logger.WithModule(logger.GetLogger(), module)
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		logger.FatalWithStack(log, err, "failed to open port")
	}
	grpcServer := grpc.NewServer()
	exchangeServer := &ExchangeServer{service: service, cfg: cfg, log: log, grpc: grpcServer, listener: lis}
	exchange.RegisterExchangeServiceServer(grpcServer, exchangeServer)
	log.Info().Msgf("gRPC server will start at port %d", cfg.Port)
	return exchangeServer
}

func (s *ExchangeServer) Start(ctx context.Context) {
	go func() {
		if err := s.grpc.Serve(s.listener); err != nil {
			log.Fatalf("failed start gRPC server: %v", err)
		}
	}()
}

func (s *ExchangeServer) Stop(ctx context.Context) {
	s.log.Info().Msgf("Shutting down server in timeout %d...", s.cfg.ShutdownTimeout)
	localCtx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
	defer cancel()
	go s.grpc.GracefulStop()
	<-localCtx.Done()
	s.log.Info().Msgf("Server shutdown timeout of %d seconds", s.cfg.ShutdownTimeout)
	s.grpc.Stop()
	s.log.Info().Msg("Server closed")
}

func (s *ExchangeServer) GetShutdownTimeout() time.Duration {
	return s.cfg.ShutdownTimeout
}
