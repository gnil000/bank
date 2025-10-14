package clients

import (
	"context"
	exchange "gw-currency-wallet/pkg/proto"
	"gw-currency-wallet/pkg/utils"

	"google.golang.org/grpc/metadata"
)

type ExchangeClient interface {
	GetExchangeRates(ctx context.Context) (map[string]float32, error)
	GetExchangeRateForCurrency(ctx context.Context, from, to string) (float32, error)
}

const (
	reqIdKey = "X-Request-ID"
)

func (c *grpcClient) GetExchangeRates(ctx context.Context) (map[string]float32, error) {
	reqId, _ := utils.ContextRequestID(ctx)
	md := metadata.New(map[string]string{
		reqIdKey: reqId,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)
	resp, err := c.client.GetExchangeRates(ctx, &exchange.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.Rates, nil
}

func (c *grpcClient) GetExchangeRateForCurrency(ctx context.Context, from, to string) (float32, error) {
	reqId, _ := utils.ContextRequestID(ctx)
	md := metadata.New(map[string]string{
		reqIdKey: reqId,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)
	req := &exchange.CurrencyRequest{
		FromCurrency: from,
		ToCurrency:   to,
	}
	resp, err := c.client.GetExchangeRateForCurrency(ctx, req)
	if err != nil {
		return 0, err
	}
	return resp.Rate, nil
}
