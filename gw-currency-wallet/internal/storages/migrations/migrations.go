package migrations

import (
	"embed"
	"gw-currency-wallet/pkg/client/postgresql"
	"gw-currency-wallet/pkg/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	glog "go.finelli.dev/gooseloggers/zerolog"
)

const (
	module               = "database_migrator"
	migration_table_name = "gw_currency_wallet_migration"
)

//go:embed *.sql
var embedMigrations embed.FS

func Migrate(cfg *postgresql.ConnectionConfig) {
	migrate(cfg, logger.WithModule(logger.GetLogger(), module))
}

func migrate(cfg *postgresql.ConnectionConfig, log zerolog.Logger) {
	db, err := goose.OpenDBWithDriver("pgx", cfg.ConnectionString)
	if err != nil {
		logger.FatalWithStack(log, err, "failed connect to db")
	}

	goose.SetTableName(migration_table_name)
	goose.SetBaseFS(embedMigrations)
	goose.SetLogger(glog.GooseZerologLogger(&log))

	err = goose.Up(db, ".")
	if err != nil {
		logger.FatalWithStack(log, err, "failed to migrate")
	}
}
