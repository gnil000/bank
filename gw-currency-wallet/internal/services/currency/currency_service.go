package currency

import (
	"context"
	clients "gw-currency-wallet/internal/clients/grpc"
	"gw-currency-wallet/internal/models"
	"net/http"

	"github.com/jinzhu/copier"
)

type CurrencyService interface {
	ExchangeRate(ctx context.Context) (models.ExchangeRatesResponse, *models.ErrorResponse)
	ExchangeRateForCurrency(ctx context.Context, from, to string) (float32, *models.ErrorResponse)
}

type currencyService struct {
	exchange clients.ExchangeClient
}

func NewCurrencyService(exchange clients.ExchangeClient) CurrencyService {
	return &currencyService{exchange: exchange}
}

func (s *currencyService) ExchangeRate(ctx context.Context) (models.ExchangeRatesResponse, *models.ErrorResponse) {
	var rates models.ExchangeRatesResponse
	currency, err := s.exchange.GetExchangeRates(ctx)
	if err != nil {
		return models.ExchangeRatesResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if err = copier.Copy(&rates, &currency); err != nil {
		return models.ExchangeRatesResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	return rates, nil
}

func (s *currencyService) ExchangeRateForCurrency(ctx context.Context, from, to string) (float32, *models.ErrorResponse) {
	rate, err := s.exchange.GetExchangeRateForCurrency(ctx, from, to)
	if err != nil {
		return 0, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	return rate, nil
}
