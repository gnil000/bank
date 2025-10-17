package currency

import (
	"context"
	clients "gw-currency-wallet/internal/clients/grpc"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/pkg/logger"
	"net/http"

	"github.com/rs/zerolog"
)

const (
	module = "currency_service"
)

type CurrencyService interface {
	ExchangeRate(ctx context.Context) (models.ExchangeRatesResponse, *models.ErrorResponse)
	ExchangeRateForCurrency(ctx context.Context, from, to string) (float32, *models.ErrorResponse)
}

type currencyService struct {
	exchange clients.ExchangeClient
	log      zerolog.Logger
}

func NewCurrencyService(exchange clients.ExchangeClient) CurrencyService {
	return &currencyService{exchange: exchange, log: logger.WithModule(logger.GetLogger(), module)}
}

func (s *currencyService) ExchangeRate(ctx context.Context) (models.ExchangeRatesResponse, *models.ErrorResponse) {
	var rates models.ExchangeRatesResponse
	currency, err := s.exchange.GetExchangeRates(ctx)
	if err != nil {
		s.log.Error().Err(err).Msg("get exchange rate error")
		return models.ExchangeRatesResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	rates.Rates.USD = currency["USD"]
	rates.Rates.RUB = currency["RUB"]
	rates.Rates.EUR = currency["EUR"]
	s.log.Info().Msg("success processed get exchange rate")
	return rates, nil
}

func (s *currencyService) ExchangeRateForCurrency(ctx context.Context, from, to string) (float32, *models.ErrorResponse) {
	rate, err := s.exchange.GetExchangeRateForCurrency(ctx, from, to)
	if err != nil {
		s.log.Error().Err(err).Msg("get exchange rate for currency error")
		return 0, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	s.log.Info().Msg("success processed get exchange rate for currency")
	return rate, nil
}
