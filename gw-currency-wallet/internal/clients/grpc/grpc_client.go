package clients

import (
	"fmt"

	"gw-currency-wallet/pkg/logger"
	exchange "gw-currency-wallet/pkg/proto"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GrpcClient interface {
	GetExchangeClient() ExchangeClient
	Close() error
}

type grpcClient struct {
	conn   *grpc.ClientConn
	client exchange.ExchangeServiceClient
	log    zerolog.Logger
}

func NewGrpcClient(cfg GrpcClientConfig) GrpcClient {
	log := logger.GetLogger()
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.FatalWithStack(log, err, "failed to connect to gRPC server")
	}
	client := exchange.NewExchangeServiceClient(conn)
	log.Debug().Msg("gRPC client started")
	return &grpcClient{
		conn:   conn,
		client: client,
		log:    log,
	}
}

func (c *grpcClient) Close() error {
	c.log.Debug().Msg("gRPC client closed")
	return c.conn.Close()
}

func (c *grpcClient) GetExchangeClient() ExchangeClient {
	return c
}
