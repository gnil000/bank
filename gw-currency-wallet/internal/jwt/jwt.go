package jwt

import (
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/pkg/logger"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

// SR: не понимаю куда лучше класть jwt в pkg или internal
// потому что код создания jwt как будто общий, отличается только принимаемой структурой и опциями
// но я в таком случае не знаю как дать кастомную структуру в код генерации jwt, чтобы он заполнял и использовал нужные поля, Subject например

const (
	module = "jwt_helper"
)

var (
	ErrUnexpectedSigningMethod = errors.New("unexpected signing method")
	ErrTokenExpired            = errors.New("token expired")
	ErrInvalidToken            = errors.New("invalid token")
)

type JWTHelper struct {
	jwtSecret []byte
	ttl       time.Duration
	log       zerolog.Logger
}

type Claims struct {
	ID       uuid.UUID
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

func NewJWTHelper(cfg JwtConfig) *JWTHelper {
	log := logger.WithModule(logger.GetLogger(), module)
	return &JWTHelper{jwtSecret: []byte(cfg.SecretKey), ttl: cfg.TTL, log: log}
}

func (helper *JWTHelper) ValidateJWT(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			helper.log.Error().Msg("unexpected signing method")
			return nil, ErrUnexpectedSigningMethod
		}
		return helper.jwtSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}
	claims, ok := token.Claims.(*Claims)
	if ok && token.Valid {
		return claims, nil
	}
	return nil, ErrInvalidToken
}

func (helper *JWTHelper) GenerateJWT(user models.User) (string, error) {
	claims := Claims{
		ID:       user.ID,
		Email:    user.Email,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.Username,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(helper.ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(helper.jwtSecret)
}
