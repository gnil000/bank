package clients

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type ExchangeClientMock struct {
	mock.Mock
}

// GetExchangeRateForCurrency implements ExchangeClient.
func (e *ExchangeClientMock) GetExchangeRateForCurrency(ctx context.Context, from string, to string) (float32, error) {
	args := e.Called(ctx, from, to)
	return 100, args.Error(0)
}

// GetExchangeRates implements ExchangeClient.
func (e *ExchangeClientMock) GetExchangeRates(ctx context.Context) (map[string]float32, error) {
	args := e.Called(ctx)
	res := make(map[string]float32)
	res["USD"] = 100
	res["RUB"] = 1
	res["EUR"] = 200
	return res, args.Error(0)
}

func NewExchangeClientMock() *ExchangeClientMock {
	return &ExchangeClientMock{}
}
