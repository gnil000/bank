package repositories

import (
	"context"
	"gw-currency-wallet/internal/storages/entities"
	"gw-currency-wallet/internal/storages/queries"
	"gw-currency-wallet/pkg/client/postgresql"

	"github.com/pkg/errors"

	"github.com/jackc/pgx/v5"
)

var (
	ErrCurrenciesNotFound = errors.New("currencies not found")
)

type CurrencyRepo interface {
	GetCurrency(ctx context.Context) (entities.Currency, error)
}

type currencyRepo struct {
	pool postgresql.ConnectionPool
}

func NewCurrencyRepo(pool postgresql.ConnectionPool) CurrencyRepo {
	return &currencyRepo{pool: pool}
}

func (r *currencyRepo) GetCurrency(ctx context.Context) (entities.Currency, error) {
	connection, err := r.pool.GetConnection(ctx)
	if err != nil {
		return entities.Currency{}, err
	}
	defer connection.Release()
	var currency entities.Currency
	err = connection.QueryRow(ctx, queries.GetCurrency).Scan(
		&currency.USD,
		&currency.RUB,
		&currency.EUR,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// SR: тут возможно вообще паника нужна, если в банке нет данных о валютах
			return entities.Currency{}, ErrCurrenciesNotFound
		}
		return entities.Currency{}, err
	}
	return currency, nil
}
