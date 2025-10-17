package main

import (
	"context"
	"gw-exchanger/internal/config"
	"gw-exchanger/internal/grpcserver"
	"gw-exchanger/internal/services/currency"
	"gw-exchanger/internal/storages/repositories"
	"gw-exchanger/pkg/client/postgresql"
	"gw-exchanger/pkg/logger"
	"gw-exchanger/pkg/utils"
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

	pool := postgresql.NewConnectionPool(ctx, cfg.WalletDB)

	currencyRepo := repositories.NewCurrencyRepo(pool)

	currencyService := currency.NewCurrencyService(currencyRepo)

	server := grpcserver.NewGrpcServer(cfg.Server)
	handler := grpcserver.NewExchangeHandler(currencyService)
	server.AddHandler(handler)
	utils.Run(ctx, server)
}
