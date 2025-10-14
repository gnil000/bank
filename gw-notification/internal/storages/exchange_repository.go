package storages

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
)

type ExchangeRepository interface {
	AddExchangeRecord(ctx context.Context, data any) error
}

type exchangeRepo struct {
	collection *mongo.Collection
	cfg        ExchangeRepoConfig
}

func NewExchangeRepository(collection *mongo.Collection, cfg ExchangeRepoConfig) ExchangeRepository {
	return &exchangeRepo{collection: collection, cfg: cfg}
}

func (r *exchangeRepo) AddExchangeRecord(ctx context.Context, data any) error {
	_, err := r.collection.InsertOne(ctx, data)
	return err
}
