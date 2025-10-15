package wallet

import (
	"context"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/currency"
	"gw-currency-wallet/internal/services/notification"
	"gw-currency-wallet/internal/storages/repositories"
	"gw-currency-wallet/pkg/utils"
	"net/http"

	"github.com/pkg/errors"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type WalletService interface {
	GetWalletByUser(ctx context.Context, user_id uuid.UUID) (models.GetBalanceResponse, *models.ErrorResponse)
	DepositBalance(ctx context.Context, user_id uuid.UUID, changeBalanceReq models.DepositBalanceRequest) (models.DepositBalanceResponse, *models.ErrorResponse)
	WithdrawBalance(ctx context.Context, user_id uuid.UUID, withdrawReq models.WithdrawBalanceRequest) (models.WithdrawBalanceResponse, *models.ErrorResponse)
	Exchange(ctx context.Context, user_id uuid.UUID, exchangeReq models.CurrencyExchangeRequest) (models.CurrencyExchangeResponse, *models.ErrorResponse)
}

const (
	threshold float32 = 30000
)

type walletService struct {
	notificatorService notification.Notificator
	currencyService    currency.CurrencyService
	walletRepo         repositories.WalletRepo
}

func NewWalletService(walletRepo repositories.WalletRepo, currencyService currency.CurrencyService, notificatorService notification.Notificator) WalletService {
	return &walletService{walletRepo: walletRepo, currencyService: currencyService, notificatorService: notificatorService}
}

func (s *walletService) GetWalletByUser(ctx context.Context, user_id uuid.UUID) (models.GetBalanceResponse, *models.ErrorResponse) {
	var wallet models.GetBalanceResponse
	walletEntity, err := s.walletRepo.FindByUserID(ctx, user_id)
	if err != nil {
		if errors.Is(err, repositories.ErrWalletNotFound) {
			return models.GetBalanceResponse{}, &models.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "wallet not found",
			}
		}
		return models.GetBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if err = copier.Copy(&wallet, &walletEntity); err != nil {
		return models.GetBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	return wallet, nil
}

func (s *walletService) DepositBalance(ctx context.Context, user_id uuid.UUID, depositReq models.DepositBalanceRequest) (models.DepositBalanceResponse, *models.ErrorResponse) {
	var wallet models.DepositBalanceResponse
	walletEntity, err := s.walletRepo.DepositUpdate(ctx, user_id, depositReq.Amount, depositReq.Currency)
	if err != nil {
		if errors.Is(err, repositories.ErrNoRowsForUpdate) {
			return models.DepositBalanceResponse{}, &models.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "wallet not found",
			}
		}
		return models.DepositBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if err = copier.Copy(&wallet, &walletEntity); err != nil {
		return models.DepositBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if depositReq.Amount >= threshold {
		reqId, _ := utils.ContextRequestID(ctx)
		s.notificatorService.Notificate(ctx, models.DepositResult(reqId, user_id, depositReq, wallet))
	}
	return wallet, nil
}

func (s *walletService) WithdrawBalance(ctx context.Context, user_id uuid.UUID, withdrawReq models.WithdrawBalanceRequest) (models.WithdrawBalanceResponse, *models.ErrorResponse) {
	var wallet models.WithdrawBalanceResponse
	walletEntity, err := s.walletRepo.WithdrawUpdate(ctx, user_id, withdrawReq.Amount, withdrawReq.Currency)
	if err != nil {
		if errors.Is(err, repositories.ErrWalletNotEnoughBalance) {
			return models.WithdrawBalanceResponse{}, &models.ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "not enough balance",
			}
		}
		if errors.Is(err, repositories.ErrNoRowsForUpdate) {
			return models.WithdrawBalanceResponse{}, &models.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "wallet not found",
			}
		}
		return models.WithdrawBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if err = copier.Copy(&wallet, &walletEntity); err != nil {
		return models.WithdrawBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if withdrawReq.Amount >= threshold {
		reqId, _ := utils.ContextRequestID(ctx)
		s.notificatorService.Notificate(ctx, models.WithdrawResult(reqId, user_id, withdrawReq, wallet))
	}
	return wallet, nil
}

func (s *walletService) Exchange(ctx context.Context, user_id uuid.UUID, exchangeReq models.CurrencyExchangeRequest) (models.CurrencyExchangeResponse, *models.ErrorResponse) {
	var wallet models.CurrencyExchangeResponse
	rate, inErr := s.currencyService.ExchangeRateForCurrency(ctx, exchangeReq.From, exchangeReq.To)
	if inErr != nil {
		return models.CurrencyExchangeResponse{}, inErr
	}
	walletEntity, err := s.walletRepo.ExchangeUpdate(ctx, user_id, exchangeReq.Amount, rate, exchangeReq.From, exchangeReq.To)
	if err != nil {
		if errors.Is(err, repositories.ErrWalletNotEnoughBalance) {
			return models.CurrencyExchangeResponse{}, &models.ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "not enough balance",
			}
		}
		if errors.Is(err, repositories.ErrNoRowsForUpdate) {
			return models.CurrencyExchangeResponse{}, &models.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "wallet not found",
			}
		}
		return models.CurrencyExchangeResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if err = copier.Copy(&wallet, &walletEntity); err != nil {
		return models.CurrencyExchangeResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	wallet.Amount = rate * exchangeReq.Amount
	if exchangeReq.Amount >= threshold {
		reqId, _ := utils.ContextRequestID(ctx)
		s.notificatorService.Notificate(ctx, models.ExchangeResult(reqId, user_id, exchangeReq, wallet))
	}
	return wallet, nil
}

// func (s *walletService) GetWallets(ctx context.Context) ([]models.GetWalletsResponse, *models.ErrorResponse) {
// 	var wallets []models.GetWalletsResponse
// 	walletEntities, err := s.walletRepo.GetWallets(ctx)
// 	if err != nil {
// 		return nil, &models.ErrorResponse{
// 			Code:    http.StatusInternalServerError,
// 			Message: "internal server error",
// 		}
// 	}
// 	if err = copier.Copy(&wallets, &walletEntities); err != nil {
// 		return nil, &models.ErrorResponse{
// 			Code:    http.StatusInternalServerError,
// 			Message: "internal server error",
// 		}
// 	}
// 	return wallets, nil
// }
