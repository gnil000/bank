package mongo

import (
	"context"
	"gw-notification/pkg/logger"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Connection interface {
	GetCollection(ctx context.Context, dbName, collection string) *mongo.Collection
}

type connection struct {
	*mongo.Client
}

// SR: монга клиент получился странный, не решила как сделать интерфейс лучше
func NewConnection(ctx context.Context, cfg MongoConfig) Connection {
	clientOptions := options.Client().ApplyURI(cfg.Url)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		logger.FatalWithStack(logger.GetLogger(), err, "unable connect to mongoDB")
	}
	if err = client.Ping(ctx, nil); err != nil {
		logger.FatalWithStack(logger.GetLogger(), err, "unable connect to mongoDB")
	}
	return &connection{client}
}

// SR: тоже трешанина
func (c *connection) GetCollection(ctx context.Context, dbName, collection string) *mongo.Collection {
	return c.Database(dbName).Collection(collection)
}
