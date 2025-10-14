package grpcserver

import (
	"context"
	"fmt"
	exchange "gw-exchanger/pkg/proto"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GrpcHandler interface {
	GetExchangeRates(ctx context.Context, _ *exchange.Empty) (*exchange.ExchangeRatesResponse, error)
	GetExchangeRateForCurrency(ctx context.Context, req *exchange.CurrencyRequest) (*exchange.ExchangeRateResponse, error)
}

type grpcHandler struct {
	exchange.UnimplementedExchangeServiceServer
}

func (s *ExchangeServer) GetExchangeRates(ctx context.Context, _ *exchange.Empty) (*exchange.ExchangeRatesResponse, error) {
	start := time.Now()
	defer func() {
		s.log.Debug().
			Str("method", "GetExchangeRates").
			Dur("elapsed_ms", time.Since(start)).
			Msg("success retrieving the exchange rate")
	}()
	rates, err := s.service.ExchangeRates(ctx)
	if err != nil {
		s.log.Warn().Err(err).Msg("an error occurred while retrieving the exchange rate")
		return nil, status.Errorf(codes.Internal, "internal error")
	}
	return &exchange.ExchangeRatesResponse{Rates: rates}, nil
}

func (s *ExchangeServer) GetExchangeRateForCurrency(ctx context.Context, req *exchange.CurrencyRequest) (*exchange.ExchangeRateResponse, error) {
	start := time.Now()
	defer func() {
		s.log.Debug().
			Str("method", "GetExchangeRateForCurrency").
			Str("requested_rate", fmt.Sprintf("from %s -> to %s", req.FromCurrency, req.ToCurrency)).
			Dur("elapsed_ms", time.Since(start)).
			Msg("success retrieving the exchange rate for currency")
	}()
	rate, err := s.service.ExchangeRateForCurrency(ctx, req.FromCurrency, req.ToCurrency)
	if err != nil {
		s.log.Warn().Err(err).Msg("an error occurred while retrieving the exchange rate")
		return nil, status.Errorf(codes.Internal, "internal error")
	}
	return &exchange.ExchangeRateResponse{
		FromCurrency: req.FromCurrency,
		ToCurrency:   req.ToCurrency,
		Rate:         rate,
	}, nil
}
