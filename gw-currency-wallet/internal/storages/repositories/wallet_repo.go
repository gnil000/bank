package repositories

import (
	"context"
	"gw-currency-wallet/internal/storages/entities"
	"gw-currency-wallet/internal/storages/queries"
	"gw-currency-wallet/pkg/client/postgresql"
	"gw-currency-wallet/pkg/logger"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const (
	maxRetries       = 20
	notEnoughBalance = "not enough balance"
)

var (
	module                    = "repo_wallet"
	ErrNoRowsForUpdate        = errors.New("row not found for affect")
	ErrWalletNotFound         = errors.New("wallet not found")
	ErrWalletNotEnoughBalance = errors.New("not enough balance")
)

type WalletRepo interface {
	FindByUserID(ctx context.Context, user_id uuid.UUID) (entities.Wallet, error)
	WithdrawUpdate(ctx context.Context, user_id uuid.UUID, amount float32, currency string) (entities.Wallet, error)
	DepositUpdate(ctx context.Context, user_id uuid.UUID, amount float32, currency string) (entities.Wallet, error)
	GetWallets(ctx context.Context) ([]entities.Wallet, error)
	ExchangeUpdate(ctx context.Context, user_id uuid.UUID, amount float32, result_balance float32, from, to string) (entities.Wallet, error)
}

type walletRepository struct {
	pool postgresql.ConnectionPool
	log  zerolog.Logger
}

func NewWalletRepo(pool postgresql.ConnectionPool, log zerolog.Logger) WalletRepo {
	return &walletRepository{pool: pool, log: logger.WithModule(log, module)}
}

func (r *walletRepository) FindByUserID(ctx context.Context, user_id uuid.UUID) (entities.Wallet, error) {
	var err error
	connection, err := r.pool.GetConnection(ctx)
	if err != nil {
		return entities.Wallet{}, err
	}
	defer connection.Release()
	var wallet entities.Wallet
	err = connection.QueryRow(ctx, queries.FindWallet, user_id).Scan(
		&wallet.USD,
		&wallet.RUB,
		&wallet.EUR,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entities.Wallet{}, ErrWalletNotFound
		}
		return entities.Wallet{}, err
	}
	return wallet, nil
}

func (r *walletRepository) GetWallets(ctx context.Context) ([]entities.Wallet, error) {
	var err error
	connection, err := r.pool.GetConnection(ctx)
	if err != nil {
		return nil, err
	}
	defer connection.Release()
	var wallets []entities.Wallet
	rows, err := connection.Query(ctx, queries.GetWallets)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var wallet entities.Wallet
		err := rows.Scan(
			&wallet.ID,
		)
		if err != nil {
			continue
		}
		wallets = append(wallets, wallet)
	}
	return wallets, nil
}

func (r *walletRepository) DepositUpdate(ctx context.Context, user_id uuid.UUID, amount float32, currency string) (entities.Wallet, error) {
	return r.doTransactionWithTries(func() (entities.Wallet, error) {
		var err error
		var wallet entities.Wallet
		connection, err := r.pool.GetConnection(ctx)
		if err != nil {
			return entities.Wallet{}, err
		}
		defer connection.Release()
		tx, err := connection.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
		if err != nil {
			return entities.Wallet{}, err
		}
		defer tx.Rollback(ctx)
		row := tx.QueryRow(ctx, queries.UpdateDepositWallet, user_id, amount, currency)
		err = row.Scan(
			&wallet.USD,
			&wallet.RUB,
			&wallet.EUR,
		)
		if err != nil {
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "P0002" {
				return entities.Wallet{}, ErrNoRowsForUpdate
			}
			return entities.Wallet{}, err
		}
		if err = tx.Commit(ctx); err != nil {
			return entities.Wallet{}, err
		}
		return wallet, nil
	})
}

func (r *walletRepository) WithdrawUpdate(ctx context.Context, user_id uuid.UUID, amount float32, currency string) (entities.Wallet, error) {
	return r.doTransactionWithTries(func() (entities.Wallet, error) {
		var err error
		var wallet entities.Wallet
		connection, err := r.pool.GetConnection(ctx)
		if err != nil {
			return entities.Wallet{}, err
		}
		defer connection.Release()
		tx, err := connection.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
		if err != nil {
			return entities.Wallet{}, err
		}
		defer tx.Rollback(ctx)
		row := tx.QueryRow(ctx, queries.UpdateDepositWallet, user_id, amount, currency)
		err = row.Scan(
			&wallet.USD,
			&wallet.RUB,
			&wallet.EUR,
		)
		if err != nil {
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "P0002" {
				return entities.Wallet{}, ErrNoRowsForUpdate
			}
			if strings.Contains(err.Error(), notEnoughBalance) {
				return entities.Wallet{}, ErrWalletNotEnoughBalance
			}
			return entities.Wallet{}, err
		}
		if err = tx.Commit(ctx); err != nil {
			return entities.Wallet{}, err
		}
		return wallet, nil
	})
}

func (r *walletRepository) ExchangeUpdate(ctx context.Context, user_id uuid.UUID, amount float32, result_balance float32, from, to string) (entities.Wallet, error) {
	return r.doTransactionWithTries(func() (entities.Wallet, error) {
		var err error
		var wallet entities.Wallet
		connection, err := r.pool.GetConnection(ctx)
		if err != nil {
			return entities.Wallet{}, err
		}
		defer connection.Release()
		tx, err := connection.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
		if err != nil {
			return entities.Wallet{}, err
		}
		defer tx.Rollback(ctx)
		row := tx.QueryRow(ctx, queries.UpdateExchangeWallet, user_id, amount, result_balance, from, to)
		err = row.Scan(
			&wallet.USD,
			&wallet.RUB,
			&wallet.EUR,
		)
		if err != nil {
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "P0002" {
				return entities.Wallet{}, ErrNoRowsForUpdate
			}
			if strings.Contains(err.Error(), notEnoughBalance) {
				return entities.Wallet{}, ErrWalletNotEnoughBalance
			}
			return entities.Wallet{}, err
		}
		if err = tx.Commit(ctx); err != nil {
			return entities.Wallet{}, err
		}
		return wallet, nil
	})
}

func (r *walletRepository) doTransactionWithTries(fn func() (entities.Wallet, error)) (entities.Wallet, error) {
	var attempts int = 0
	var err error
	for {
		if wallet, err := fn(); err == nil {
			return wallet, nil
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "40001" {
			if attempts < maxRetries {
				time.Sleep(time.Duration(attempts*100) * time.Millisecond)
				attempts++
				continue
			}
		}
		return entities.Wallet{}, err
	}
}
