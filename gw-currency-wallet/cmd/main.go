package main

import (
	"context"
	clients "gw-currency-wallet/internal/clients/grpc"
	"gw-currency-wallet/internal/config"
	"gw-currency-wallet/internal/handlers"
	"gw-currency-wallet/internal/httpserver"
	"gw-currency-wallet/internal/httpserver/middlewares"
	"gw-currency-wallet/internal/httpserver/router"
	"gw-currency-wallet/internal/jwt"
	"gw-currency-wallet/internal/services/authorization"
	"gw-currency-wallet/internal/services/currency"
	"gw-currency-wallet/internal/services/notification"
	"gw-currency-wallet/internal/services/user"
	"gw-currency-wallet/internal/services/wallet"
	"gw-currency-wallet/internal/storages/migrations"
	"gw-currency-wallet/internal/storages/repositories"
	"gw-currency-wallet/pkg/client/kafka"
	"gw-currency-wallet/pkg/client/postgresql"
	"gw-currency-wallet/pkg/logger"
	"gw-currency-wallet/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

var (
	mainLogger zerolog.Logger
	cfg        config.Config
)

func init() {
	cfg = config.GetConfig()
	logger.SetupLogger(cfg.Logging)
	mainLogger = logger.GetLogger()
	migrations.Migrate(&cfg.WalletDB, logger.GetLogger())
}

// @title           Wallet API
// @version         1.0
// @description     API для управления кошельком пользователя и обменом валют

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey JWT
// @in header
// @name Authorization
func main() {
	// SR: с контекстами намудрила
	// должен быть корневой контекст который закрывается от звонка ОС и закрывает пул соединений postgresql
	// но в итоге контекст закрывающийся от звонка ОС лежит в utils.Run
	// а здесь контекст который я закрываю вручную после закрытия сервера и приложения, после чего закрываю пул соединений postgres
	ctx, cancel := context.WithCancel(utils.ContextWithApp(context.Background(), cfg.App))
	engine := gin.Default()

	server := httpserver.NewServer(engine, &cfg.Server)

	notifyService := notification.NewNotificator(cfg.Notificator)
	producer := kafka.NewProducer(cfg.KafkaProducer, notifyService.GetChanel())

	pool := postgresql.NewConnectionPool(ctx, cfg.WalletDB)
	userRepo := repositories.NewUserRepo(pool)
	walletRepo := repositories.NewWalletRepo(pool, mainLogger)

	jwtHelper := jwt.NewJWTHelper(cfg.Security)

	currencyClient := clients.NewGrpcClient(cfg.GrpcClient)

	currencyService := currency.NewCurrencyService(currencyClient.GetExchangeClient())
	userService := user.NewUserService(userRepo)
	authService := authorization.NewAuthService(jwtHelper, userService, mainLogger)
	walletService := wallet.NewWalletService(walletRepo, currencyService, notifyService)

	authHandler := handlers.NewAuthHandler(authService)
	currencyHandler := handlers.NewCurrencyHandler(currencyService)
	walletHandler := handlers.NewWalletHandler(walletService)

	server.AddMiddleware(middlewares.LogContextMiddleware(mainLogger))
	server.AddMiddleware(middlewares.BearerAuthMiddleware(authService, mainLogger))

	router.RegisterPublicEndpoints(engine, cfg.Version, authHandler)
	router.RegisterProtectedEndpoints(engine, cfg.Version, authService, mainLogger, currencyHandler, walletHandler)

	server.AddSwagger()

	go producer.Producing(ctx)
	// SR: уродство, о чём и говорю в начале
	utils.Run(ctx, server)
	cancel()
	pool.Close()
	currencyClient.Close()
}
