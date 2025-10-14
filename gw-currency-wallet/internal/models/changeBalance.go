package models

import "github.com/google/uuid"

const (
	Operation_type_deposit  = "DEPOSIT"
	Operation_type_withdraw = "WITHDRAW"
	Operation_type_exchange = "EXCHANGE"
)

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

func DepositResult(reqId string, userID uuid.UUID, req DepositBalanceRequest, resp DepositBalanceResponse) ChangeBalance {
	return ChangeBalance{
		RequestID:     reqId,
		UserID:        userID,
		OperationType: Operation_type_deposit,
		Amount:        req.Amount,
		ChangeRequest: ChangeBalanceRequest{
			Currency: req.Currency,
		},
		ChangeResponse: ChangeBalanceResponse{
			Message: resp.Message,
			Balance: resp.Balance,
		},
	}
}

func WithdrawResult(reqId string, userID uuid.UUID, req WithdrawBalanceRequest, resp WithdrawBalanceResponse) ChangeBalance {
	return ChangeBalance{
		RequestID:     reqId,
		UserID:        userID,
		OperationType: Operation_type_withdraw,
		Amount:        req.Amount,
		ChangeRequest: ChangeBalanceRequest{
			Currency: req.Currency,
		},
		ChangeResponse: ChangeBalanceResponse{
			Message: resp.Message,
			Balance: resp.Balance,
		},
	}
}

func ExchangeResult(reqId string, userID uuid.UUID, req CurrencyExchangeRequest, resp CurrencyExchangeResponse) ChangeBalance {
	return ChangeBalance{
		RequestID:     reqId,
		UserID:        userID,
		OperationType: Operation_type_deposit,
		Amount:        req.Amount,
		ChangeRequest: ChangeBalanceRequest{
			From: req.From,
			To:   req.To,
		},
		ChangeResponse: ChangeBalanceResponse{
			Message: resp.Message,
			Balance: resp.Balance,
		},
	}
}
