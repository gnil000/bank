package main

import (
	"context"
	"gw-notification/internal/config"
	"gw-notification/internal/services"
	"gw-notification/internal/storages"
	"gw-notification/pkg/clients/kafka"
	"gw-notification/pkg/clients/mongo"
	"gw-notification/pkg/logger"
	"gw-notification/pkg/utils"
)

var (
	cfg config.Config
)

func init() {
	cfg = config.GetConfig()
	logger.SetupLogger(cfg.Logging)
}

func main() {
	ctx, cancel := context.WithCancel(utils.ContextWithApp(context.Background(), cfg.App))

	connection := mongo.NewConnection(ctx, cfg.WalletDB)
	repo := storages.NewExchangeRepository(connection.GetCollection(ctx, cfg.WalletDB.DBName, cfg.WalletDB.Collection), cfg.WalletDB)

	consumer := kafka.NewConsumer(cfg.Consumer)
	notificator := services.NewExchangeNotificator(consumer.GetChanel(), repo)

	// SR: тут с запуском сделала некрасиво, потому что сначал в горутине запускаю экзекутора
	// а потом в app консьюмера, вообще по идее надо обоих запускать через app
	// но тогда один из них всё равно стал бы горутиной, или написать свой стартер но пока так
	go notificator.Execute(ctx)
	utils.Run(ctx, consumer)
	cancel()
}
