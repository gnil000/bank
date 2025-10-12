package migrations

import (
	"embed"
	"gw-currency-wallet/internal/config"
	"gw-currency-wallet/pkg/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	glog "go.finelli.dev/gooseloggers/zerolog"
)

const (
	module               = "database_migrator"
	migration_table_name = "gw-currency-wallet-migration"
)

//go:embed *.sql
var embedMigrations embed.FS

type Migrator struct {
	logger zerolog.Logger
	cfg    config.DB
}

func NewMigrator(cfg config.DB) *Migrator {
	log := logger.WithModule(logger.GetLogger(), module)
	return &Migrator{cfg: cfg, logger: log}
}

func (m *Migrator) Migrate() {
	m.migrate()
}

func (m *Migrator) migrate() {
	db, err := goose.OpenDBWithDriver("pgx", m.cfg.WalletDB.ConnectionString)
	if err != nil {
		logger.FatalWithStack(m.logger, err, "failed to migrate")
	}

	goose.SetTableName(migration_table_name)
	goose.SetBaseFS(embedMigrations)
	goose.SetLogger(glog.GooseZerologLogger(&m.logger))

	err = goose.Up(db, ".")
	if err != nil {
		logger.FatalWithStack(m.logger, err, "failed to migrate")
	}
}
