package wallet

import (
	"context"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/currency"
	"gw-currency-wallet/internal/services/notification"
	"gw-currency-wallet/internal/storages/repositories"
	local_utils "gw-currency-wallet/internal/utils"
	"gw-currency-wallet/pkg/logger"
	"gw-currency-wallet/pkg/utils"
	"net/http"

	"github.com/pkg/errors"

	"github.com/rs/zerolog"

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
	module            = "wallet_service"
)

type walletService struct {
	notificatorService notification.Notificator
	currencyService    currency.CurrencyService
	walletRepo         repositories.WalletRepo
	log                zerolog.Logger
}

func NewWalletService(walletRepo repositories.WalletRepo, currencyService currency.CurrencyService, notificatorService notification.Notificator) WalletService {
	return &walletService{walletRepo: walletRepo, currencyService: currencyService, notificatorService: notificatorService, log: logger.WithModule(logger.GetLogger(), module)}
}

func (s *walletService) GetWalletByUser(ctx context.Context, user_id uuid.UUID) (models.GetBalanceResponse, *models.ErrorResponse) {
	var wallet models.GetBalanceResponse
	walletEntity, err := s.walletRepo.FindByUserID(ctx, user_id)
	if err != nil {
		s.log.Error().Err(err).Msg("get balance got error")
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
	if err = copier.Copy(&wallet.Balance, &walletEntity); err != nil {
		s.log.Error().Err(err).Msg("get balance got error")
		return models.GetBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	s.log.Info().Msg("the get balance has been processed")
	return wallet, nil
}

func (s *walletService) DepositBalance(ctx context.Context, user_id uuid.UUID, depositReq models.DepositBalanceRequest) (models.DepositBalanceResponse, *models.ErrorResponse) {
	var wallet models.DepositBalanceResponse
	if !local_utils.ValidateCurrency(depositReq.Currency) {
		s.log.Error().Msgf("not supported currency %s", depositReq.Currency)
		return models.DepositBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusUnprocessableEntity,
			Message: "not supported currency",
		}
	}
	walletEntity, err := s.walletRepo.DepositUpdate(ctx, user_id, depositReq.Amount, depositReq.Currency)
	if err != nil {
		s.log.Error().Err(err).Msg("deposit balance got error")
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
	if err = copier.Copy(&wallet.Balance, &walletEntity); err != nil {
		s.log.Error().Err(err).Msg("deposit balance got error")
		return models.DepositBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if depositReq.Amount >= threshold {
		reqId, _ := utils.ContextRequestID(ctx)
		s.notificatorService.Notificate(ctx, models.DepositResult(reqId, user_id, depositReq, wallet))
		s.log.Info().Msg("the payment transaction result has been sent to the notification service")
	}
	s.log.Info().Msg("the deposit payment transaction has been processed")
	return wallet, nil
}

func (s *walletService) WithdrawBalance(ctx context.Context, user_id uuid.UUID, withdrawReq models.WithdrawBalanceRequest) (models.WithdrawBalanceResponse, *models.ErrorResponse) {
	var wallet models.WithdrawBalanceResponse
	if !local_utils.ValidateCurrency(withdrawReq.Currency) {
		s.log.Error().Msgf("not supported currency %s", withdrawReq.Currency)
		return models.WithdrawBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusUnprocessableEntity,
			Message: "not supported currency",
		}
	}
	walletEntity, err := s.walletRepo.WithdrawUpdate(ctx, user_id, withdrawReq.Amount, withdrawReq.Currency)
	if err != nil {
		s.log.Error().Err(err).Msg("withdraw balance got error")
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
	if err = copier.Copy(&wallet.Balance, &walletEntity); err != nil {
		s.log.Error().Err(err).Msg("withdraw balance got error")
		return models.WithdrawBalanceResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if withdrawReq.Amount >= threshold {
		reqId, _ := utils.ContextRequestID(ctx)
		s.notificatorService.Notificate(ctx, models.WithdrawResult(reqId, user_id, withdrawReq, wallet))
		s.log.Info().Msg("the payment transaction result has been sent to the notification service")
	}
	s.log.Info().Msg("the withdraw payment transaction has been processed")
	return wallet, nil
}

func (s *walletService) Exchange(ctx context.Context, user_id uuid.UUID, exchangeReq models.CurrencyExchangeRequest) (models.CurrencyExchangeResponse, *models.ErrorResponse) {
	var wallet models.CurrencyExchangeResponse
	if !local_utils.ValidateCurrency(exchangeReq.From) || !local_utils.ValidateCurrency(exchangeReq.To) {
		s.log.Error().Msgf("not supported currency %s and/or %s", exchangeReq.From, exchangeReq.To)
		return models.CurrencyExchangeResponse{}, &models.ErrorResponse{
			Code:    http.StatusUnprocessableEntity,
			Message: "not supported currency",
		}
	}
	rate, inErr := s.currencyService.ExchangeRateForCurrency(ctx, exchangeReq.From, exchangeReq.To)
	if inErr != nil {
		s.log.Error().Msgf("exchange balance got error %s", inErr.Message)
		return models.CurrencyExchangeResponse{}, inErr
	}
	walletEntity, err := s.walletRepo.ExchangeUpdate(ctx, user_id, exchangeReq.Amount, rate, exchangeReq.From, exchangeReq.To)
	if err != nil {
		s.log.Error().Err(err).Msg("exchange balance got error")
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
	if err = copier.Copy(&wallet.Balance, &walletEntity); err != nil {
		s.log.Error().Err(err).Msg("exchange balance got error")
		return models.CurrencyExchangeResponse{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	wallet.Amount = rate * exchangeReq.Amount
	if exchangeReq.Amount >= threshold {
		reqId, _ := utils.ContextRequestID(ctx)
		s.notificatorService.Notificate(ctx, models.ExchangeResult(reqId, user_id, exchangeReq, wallet))
		s.log.Info().Msg("the payment transaction result has been sent to the notification service")
	}
	s.log.Info().Msg("the exchange payment transaction has been processed")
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
