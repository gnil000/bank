package repositories

import (
	"context"
	"gw-exchanger/internal/storages/entities"
)

type Repository interface {
	GetRates(ctx context.Context) (entities.Currency, error)
}
