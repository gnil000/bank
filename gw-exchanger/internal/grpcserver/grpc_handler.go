package grpcserver

import (
	"context"
	"fmt"
	"gw-exchanger/internal/services/currency"
	exchange "gw-exchanger/pkg/proto"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ExchangeHandler interface {
	exchange.ExchangeServiceServer
}

type exchangeService struct {
	service currency.CurrencyService
	log     zerolog.Logger
	exchange.UnimplementedExchangeServiceServer
}

func NewExchangeHandler(service currency.CurrencyService, log zerolog.Logger) ExchangeHandler {
	return &exchangeService{service: service, log: log}
}

func (s *exchangeService) GetExchangeRates(ctx context.Context, _ *exchange.Empty) (*exchange.ExchangeRatesResponse, error) {
	start := time.Now()
	var corrId string
	if v := ctx.Value(reqIdKey); v != nil {
		corrId = v.(string)
	}
	defer func() {
		s.log.Debug().
			Str(reqIdKey, corrId).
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

func (s *exchangeService) GetExchangeRateForCurrency(ctx context.Context, req *exchange.CurrencyRequest) (*exchange.ExchangeRateResponse, error) {
	start := time.Now()
	var corrId string
	if v := ctx.Value(reqIdKey); v != nil {
		corrId = v.(string)
	}
	defer func() {
		s.log.Debug().
			Str(reqIdKey, corrId).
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
