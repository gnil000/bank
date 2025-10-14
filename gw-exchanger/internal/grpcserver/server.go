package grpcserver

import (
	"context"
	"fmt"
	"net"
	"time"

	"gw-exchanger/internal/services/currency"
	"gw-exchanger/pkg/logger"
	exchange "gw-exchanger/pkg/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/rs/zerolog"
)

const (
	reqIdKey = "X-Request-ID"
	module   = "grpc_server"
)

type GrpcServer interface {
	Start(ctx context.Context)
	Stop(ctx context.Context)
	GetShutdownTimeout() time.Duration
	AddHandler(handler ExchangeHandler)
}

type grpcServer struct {
	service  ExchangeHandler
	grpc     *grpc.Server
	listener net.Listener
	log      zerolog.Logger
	cfg      GrpcServerConfig
}

func NewGrpcServer(service currency.CurrencyService, cfg GrpcServerConfig) GrpcServer {
	log := logger.WithModule(logger.GetLogger(), module)
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		logger.FatalWithStack(log, err, "failed to open port")
	}
	grpcServiceRegistrar := grpc.NewServer(grpc.UnaryInterceptor(CorrelationIDInterceptor()))
	log.Info().Msgf("gRPC server will start at port %d", cfg.Port)
	return &grpcServer{grpc: grpcServiceRegistrar, listener: lis, log: log, cfg: cfg}
}

func (s *grpcServer) Start(ctx context.Context) {
	go func() {
		if err := s.grpc.Serve(s.listener); err != nil {
			logger.FatalWithStack(s.log, err, "failed start gRPC server")
		}
	}()
}

func (s *grpcServer) Stop(ctx context.Context) {
	s.log.Info().Msgf("Shutting down server in timeout %d...", s.cfg.ShutdownTimeout)
	localCtx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		s.grpc.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		s.log.Info().Msg("Server stopped gracefully")
	case <-localCtx.Done():
		s.log.Warn().Msg("Graceful stop timed out, forcing stop")
		s.grpc.Stop()
	}
	s.log.Info().Msg("Server closed")
}

func (s *grpcServer) GetShutdownTimeout() time.Duration {
	return s.cfg.ShutdownTimeout
}

func (s *grpcServer) AddHandler(handler ExchangeHandler) {
	exchange.RegisterExchangeServiceServer(s.grpc, handler)
	s.service = handler
}

type key = str
type str struct {
	val string
}

func CorrelationIDInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if ok {
			if corrIDs := md.Get(reqIdKey); len(corrIDs) > 0 {
				ctx = context.WithValue(ctx, key{reqIdKey}, str{val: corrIDs[0]})
			}
		}
		return handler(ctx, req)
	}
}
