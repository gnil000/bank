package models

import "github.com/google/uuid"

const (
	Operation_type_deposit  = "DEPOSIT"
	Operation_type_withdraw = "WITHDRAW"
	Operation_type_exchange = "EXCHANGE"
)

type Balance struct {
	USD float32 `json:"USD"`
	RUB float32 `json:"RUB"`
	EUR float32 `json:"EUR"`
}

type ChangeBalance struct {
	RequestID      string                `json:"request_id"`
	UserID         uuid.UUID             `json:"user_id"`
	OperationType  string                `json:"operation"`
	Amount         float32               `json:"amount"`
	ChangeRequest  ChangeBalanceRequest  `json:"request"`
	ChangeResponse ChangeBalanceResponse `json:"response"`
}

type ChangeBalanceRequest struct {
	Currency string `json:"currency"`
	From     string `json:"from_currency"`
	To       string `json:"to_currency"`
}

type ChangeBalanceResponse struct {
	Message string  `json:"message"`
	Amount  float32 `json:"exchanged_amount"`
	Balance Balance `json:"new_balance"`
}
