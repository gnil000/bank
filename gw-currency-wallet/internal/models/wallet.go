package models

type Balance struct {
	USD float32 `json:"USD"`
	RUB float32 `json:"RUB"`
	EUR float32 `json:"EUR"`
}

type GetBalanceResponse struct {
	Balance Balance `json:"balance"`
}

type RefillAccountRequest struct {
	Amount   float32 `json:"amount"`
	Currency string  `json:"currency"`
}

type RefillAccountResponse struct {
	Message string  `json:"message"`
	Balance Balance `json:"new_balance"`
}

type WithdrawalFundsRequest struct {
	Amount   float32 `json:"amount"`
	Currency string  `json:"currency"`
}

type WithdrawalFundsResponse struct {
	Message string  `json:"message"`
	Balance Balance `json:"new_balance"`
}

type CurrencyExchangeRequest struct {
	From   string  `json:"from_currency"`
	To     string  `json:"to_currency"`
	Amount float32 `json:"amount"`
}

type CurrencyExchangeResponse struct {
	Message string  `json:"message"`
	Amount  float32 `json:"exchanged_amount"`
	Balance Balance `json:"new_balance"`
}
