package currency

import (
	"context"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/storages/repositories"
	"net/http"

	"github.com/jinzhu/copier"
	"github.com/pkg/errors"
)

type CurrencyService interface {
	ExchangeRate(ctx context.Context) (models.ExchangeRatesResponse, *models.ErrorResponse)
}

type currencyService struct {
	currencyRepo repositories.CurrencyRepo
}

func NewCurrencyService(currencyRepo repositories.CurrencyRepo) CurrencyService {
	return &currencyService{currencyRepo: currencyRepo}
}

func (s *currencyService) ExchangeRate(ctx context.Context) (models.ExchangeRatesResponse, *models.ErrorResponse) {
	var rates models.ExchangeRatesResponse
	currency, err := s.currencyRepo.GetCurrency(ctx)
	if err != nil {
		if errors.Is(err, repositories.ErrCurrenciesNotFound) {
			return models.ExchangeRatesResponse{}, &models.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "currency not found",
			}
		}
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
