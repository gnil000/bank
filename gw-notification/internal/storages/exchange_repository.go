package storages

import (
	"context"

	mongo_pkg "gw-notification/pkg/clients/mongo"

	"go.mongodb.org/mongo-driver/mongo"
)

type ExchangeRepository interface {
	AddExchangeRecord(ctx context.Context, data any) error
}

type exchangeRepo struct {
	collection *mongo.Collection
	cfg        mongo_pkg.MongoConfig
}

func NewExchangeRepository(collection *mongo.Collection, cfg mongo_pkg.MongoConfig) ExchangeRepository {
	return &exchangeRepo{collection: collection, cfg: cfg}
}

func (r *exchangeRepo) AddExchangeRecord(ctx context.Context, data any) error {
	_, err := r.collection.InsertOne(ctx, data)
	return err
}
