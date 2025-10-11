package postgresql

import (
	"context"
	"errors"
	"fmt"
	"gw-currency-wallet/pkg/utils"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

var (
	healthTimeout = 10 * time.Second
)

type ConnectionPool interface {
	GetConnection(ctx context.Context) (Connection, error)
	Close()
}

type Connection interface {
	Query(context.Context, string, ...interface{}) (pgx.Rows, error)
	QueryRow(context.Context, string, ...interface{}) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
	Release()
}

type pool struct {
	*pgxpool.Pool
}

func NewConnectionPool(ctx context.Context, c ConnectionConfig) ConnectionPool {
	cfg, err := pgxpool.ParseConfig(c.ConnectionString)
	if err != nil {
		log.Fatal("Failed to parse connection string", err)
	}
	cfg.ConnConfig.ConnectTimeout = c.ConnectionTimeout
	if app, ok := utils.ContextApp(ctx); ok {
		cfg.ConnConfig.RuntimeParams["application_name"] = app
	}
	if c.UsePGBouncer {
		cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}
	if c.PoolMinConns > 0 {
		cfg.MinConns = c.PoolMinConns
	}
	if c.PoolMaxConns > 0 && c.PoolMaxConns > c.PoolMinConns {
		cfg.MaxConns = c.PoolMaxConns
	}

	// TODO: убрать коменты
	//db, host := cfg.ConnConfig.Database, cfg.ConnConfig.Host
	//logger.Info("Creating connection pool", "db", db, "host", host)

	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal("Failed to create connection pool", err)
	}
	pool := &pool{p}

	if c.Warmup {
		// проверка что можно создать соединения
		warmUp(ctx, pool)
	}

	return pool
}

func (p *pool) GetConnection(ctx context.Context) (Connection, error) {
	conn, err := p.Pool.Acquire(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		// db, host := p.Config().ConnConfig.Database, p.Config().ConnConfig.Host
		// errorsCounter.WithLabelValues(db, host, err.Error()).Inc()
		// err = fmt.Errorf("failed to acquire connection to %s on %s: %w", db, host, err)
	}
	return conn, err
}

func (p *pool) Close() {
	//db, host := p.Config().ConnConfig.Database, p.Config().ConnConfig.Host
	//log.Info("Closing connection pool", "db", db, "host", host)
	p.Pool.Close()
}

func warmUp(ctx context.Context, p *pool) {
	ctxWup, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()

	db, host := p.Config().ConnConfig.Database, p.Config().ConnConfig.Host
	need := int(p.Config().MaxConns - p.Stat().AcquiredConns())

	errGrp, ctxGrp := errgroup.WithContext(ctxWup)
	for i := 0; i < need && ctxGrp.Err() == nil; i++ {
		errGrp.Go(func() error {
			conn, err := p.Acquire(ctxGrp)
			if err != nil {
				return fmt.Errorf("failed to acquire connection to %s on %s: %w", db, host, err)
			}
			defer conn.Release()
			if err = conn.Ping(ctxGrp); err != nil {
				return fmt.Errorf("failed to execute ping to %s on %s: %w", db, host, err)
			}
			return nil
		})
	}

	if err := errGrp.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		// errorsCounter.WithLabelValues(db, host, err.Error()).Inc()
		// logger.Error("Failed to warm up", err)
	}
}
