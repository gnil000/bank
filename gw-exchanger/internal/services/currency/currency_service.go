package currency

import (
	"context"
	"gw-exchanger/internal/storages/repositories"
)

type CurrencyService interface {
	ExchangeRates(ctx context.Context) (map[string]float32, error)
	ExchangeRateForCurrency(ctx context.Context, from, to string) (float32, error)
}

type currencyService struct {
	currencyRepo repositories.CurrencyRepo
}

func NewCurrencyService(currencyRepo repositories.CurrencyRepo) CurrencyService {
	return &currencyService{currencyRepo: currencyRepo}
}

func (s *currencyService) ExchangeRates(ctx context.Context) (map[string]float32, error) {
	var rates map[string]float32 = make(map[string]float32, 3)
	currency, err := s.currencyRepo.GetRates(ctx)
	if err != nil {
		return nil, err
	}
	rates["USD"] = currency.USD
	rates["RUB"] = currency.RUB
	rates["EUR"] = currency.EUR
	return rates, nil
}

func (s *currencyService) ExchangeRateForCurrency(ctx context.Context, from, to string) (float32, error) {
	rates, err := s.ExchangeRates(ctx)
	if err != nil {
		return 0, err
	}
	// TODO: непонятно что делать если валюта нулю равна
	if rates[from] == 0 {
		return 0, nil
	}
	result := rates[to] / rates[from]
	return result, nil
}
