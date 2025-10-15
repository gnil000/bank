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
	defer cancel()

	connection := mongo.NewConnection(ctx, cfg.WalletDB)
	repo := storages.NewExchangeRepository(connection.GetCollection(ctx, cfg.WalletDB.DBName, cfg.WalletDB.Collection), cfg.WalletDB)

	consumer := kafka.NewConsumer(cfg.Consumer, 100)
	services.NewExchangeNotificator(consumer.GetChanel(), repo)

	utils.Run(ctx, consumer)
}
