package repositories

import (
	"context"
	"gw-currency-wallet/internal/storages/entities"
	"gw-currency-wallet/internal/storages/queries"
	"gw-currency-wallet/pkg/client/postgresql"

	"github.com/pkg/errors"

	"github.com/jackc/pgx/v5"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type UserRepo interface {
	Find(ctx context.Context, username string) (entities.User, error)
	Save(ctx context.Context, user entities.User) error
}

type userRepo struct {
	pool postgresql.ConnectionPool
}

func NewUserRepo(pool postgresql.ConnectionPool) UserRepo {
	return &userRepo{pool: pool}
}

func (r *userRepo) Find(ctx context.Context, username string) (entities.User, error) {
	connection, err := r.pool.GetConnection(ctx)
	if err != nil {
		return entities.User{}, err
	}
	defer connection.Release()
	var user entities.User
	err = connection.QueryRow(ctx, queries.GetUser, username).Scan(
		&user.ID,
		&user.Email,
		&user.HashedPassword,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entities.User{}, ErrUserNotFound
		}
		return entities.User{}, err
	}
	return user, nil
}

func (r *userRepo) Save(ctx context.Context, user entities.User) error {
	connection, err := r.pool.GetConnection(ctx)
	if err != nil {
		return err
	}
	defer connection.Release()
	_, err = connection.Exec(ctx, queries.SaveUser, user.Username, user.Email, user.HashedPassword)
	return err
}
