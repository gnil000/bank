package authorization

import (
	"context"
	"errors"
	"gw-currency-wallet/internal/jwt"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/user"
	"gw-currency-wallet/pkg/logger"
	"gw-currency-wallet/pkg/utils"
	"net/http"

	"github.com/rs/zerolog"
)

const (
	module = "auth_service"
)

type AuthService interface {
	ValidateBearerToken(ctx context.Context, token string) (models.User, error)
	LoginByBearerToken(ctx context.Context, user models.User) (string, *models.ErrorResponse)
	Registration(ctx context.Context, user models.RegistrationUserRequest) *models.ErrorResponse
}

type authService struct {
	jwtHelper   *jwt.JWTHelper
	userService user.UserService
	log         zerolog.Logger
}

func NewAuthService(jwtHelper *jwt.JWTHelper, userService user.UserService) AuthService {
	return &authService{jwtHelper: jwtHelper, userService: userService, log: logger.WithModule(logger.GetLogger(), module)}
}

func (s *authService) ValidateBearerToken(ctx context.Context, token string) (models.User, error) {
	var err error
	claims, err := s.jwtHelper.ValidateJWT(token)
	if err != nil {
		s.log.Error().Err(err).Msg("unable validate jwt")
		return models.User{}, err
	}
	if err != nil {
		s.log.Error().Err(err).Msg("unable parse uuid")
		return models.User{}, err
	}
	return models.User{ID: claims.UserID, Username: claims.Username, Email: claims.Email}, nil
}

func (s *authService) LoginByBearerToken(ctx context.Context, user models.User) (string, *models.ErrorResponse) {
	var err error
	userFromStorage, inError := s.userService.FindByUsername(ctx, user.Username)
	if inError != nil {
		s.log.Error().Err(errors.New(inError.Message)).Msg("not found by username")
		return "", inError
	}
	userFromStorage.Username = user.Username
	if err = utils.VerifyPassword(userFromStorage.HashedPassword, user.Password); err != nil {
		s.log.Error().Err(err).Msg("verify password error")
		return "", &models.ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "invalid password",
		}
	}
	token, err := s.jwtHelper.GenerateJWT(userFromStorage)
	if err != nil {
		s.log.Error().Err(err).Msg("failed generate jwt token")
		return "", &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	return token, nil
}

func (s *authService) Registration(ctx context.Context, userData models.RegistrationUserRequest) *models.ErrorResponse {
	user := models.User{
		Username: userData.Username,
		Email:    userData.Email,
		Password: userData.Password,
	}
	return s.userService.Create(ctx, user)
}
