package repositories

import (
	"context"
	"gw-currency-wallet/internal/storages/entities"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type WalletRepoMock struct {
	mock.Mock
	ReturnedResult entities.Wallet
}

// DepositUpdate implements WalletRepo.
func (w *WalletRepoMock) DepositUpdate(ctx context.Context, user_id uuid.UUID, amount float32, currency string) (entities.Wallet, error) {
	args := w.Called(ctx, user_id, amount, currency)
	return w.ReturnedResult, args.Error(0)
}

// ExchangeUpdate implements WalletRepo.
func (w *WalletRepoMock) ExchangeUpdate(ctx context.Context, user_id uuid.UUID, amount float32, rate float32, from string, to string) (entities.Wallet, error) {
	args := w.Called(ctx, user_id, amount, rate, from, to)
	return w.ReturnedResult, args.Error(0)
}

// FindByUserID implements WalletRepo.
func (w *WalletRepoMock) FindByUserID(ctx context.Context, user_id uuid.UUID) (entities.Wallet, error) {
	args := w.Called(ctx, user_id)
	return w.ReturnedResult, args.Error(0)
}

// WithdrawUpdate implements WalletRepo.
func (w *WalletRepoMock) WithdrawUpdate(ctx context.Context, user_id uuid.UUID, amount float32, currency string) (entities.Wallet, error) {
	args := w.Called(ctx, user_id, amount, currency)
	return w.ReturnedResult, args.Error(0)
}

func NewWalletRepoMock() *WalletRepoMock {
	return &WalletRepoMock{}
}
