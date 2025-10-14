package models

const (
	Currency_USD = "USD"
	Currency_RUB = "RUB"
	Currency_EUR = "EUR"
)

type Currency struct {
	USD float32 `json:"USD"`
	RUB float32 `json:"RUB"`
	EUR float32 `json:"EUR"`
}

type ExchangeRatesResponse struct {
	Rates Currency `json:"rates"`
}
