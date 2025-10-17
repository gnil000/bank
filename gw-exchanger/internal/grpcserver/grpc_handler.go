package grpcserver

import (
	"context"
	"fmt"
	"gw-exchanger/internal/services/currency"
	"gw-exchanger/pkg/logger"
	exchange "gw-exchanger/pkg/proto"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	handler_module = "exchange_handler"
)

type ExchangeHandler interface {
	exchange.ExchangeServiceServer
}

type exchangeService struct {
	service currency.CurrencyService
	log     zerolog.Logger
	exchange.UnimplementedExchangeServiceServer
}

func NewExchangeHandler(service currency.CurrencyService) ExchangeHandler {
	return &exchangeService{service: service, log: logger.WithModule(logger.GetLogger(), handler_module)}
}

func (s *exchangeService) GetExchangeRates(ctx context.Context, _ *exchange.Empty) (*exchange.ExchangeRatesResponse, error) {
	start := time.Now()
	s.log.Debug().Msg("got request rate")
	var corrId string
	if v := ctx.Value(reqIdKey); v != nil {
		corrId = v.(string)
	}
	s.log.UpdateContext(func(c zerolog.Context) zerolog.Context {
		return c.Str(reqIdKey, corrId).
			Str("method", "GetExchangeRates")
	})
	defer func() {
		s.log.Info().
			Dur("elapsed_ms", time.Since(start)).
			Msg("success retrieving the exchange rate")
	}()
	rates, err := s.service.ExchangeRates(ctx)
	if err != nil {
		s.log.Warn().Err(err).Msg("an error occurred while retrieving the exchange rate")
		return nil, status.Errorf(codes.Internal, "internal error")
	}
	s.log.Debug().Msgf("data got rates: %v", rates)
	return &exchange.ExchangeRatesResponse{Rates: rates}, nil
}

func (s *exchangeService) GetExchangeRateForCurrency(ctx context.Context, req *exchange.CurrencyRequest) (*exchange.ExchangeRateResponse, error) {
	start := time.Now()
	s.log.Debug().Msg("got request rate for currency")
	var corrId string
	if v := ctx.Value(reqIdKey); v != nil {
		corrId = v.(string)
	}
	s.log.UpdateContext(func(c zerolog.Context) zerolog.Context {
		return c.Str(reqIdKey, corrId).
			Str("method", "GetExchangeRateForCurrency").
			Str("requested_rate", fmt.Sprintf("from %s -> to %s", req.FromCurrency, req.ToCurrency))
	})
	defer func() {
		s.log.Info().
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
