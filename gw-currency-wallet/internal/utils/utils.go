package utils

import (
	"context"
	"gw-currency-wallet/internal/models"

	"github.com/pkg/errors"
)

type key = str
type str struct {
	val string
}

const (
	userKey = "X-Request-ID"
)

var (
	ErrInvalidUserTypeInContext = errors.New("invalid user type in context")
)

func ContextWithUser(ctx context.Context, user models.User) context.Context {
	return context.WithValue(ctx, key{userKey}, user)
}

func ContextUser(ctx context.Context) (models.User, bool) {
	val, ok := ctx.Value(key{userKey}).(models.User)
	if ok {
		return val, ok
	}
	return models.User{}, ok
}
