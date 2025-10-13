package authorization

import (
	"context"
	"gw-currency-wallet/internal/jwt"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/user"
	"gw-currency-wallet/pkg/utils"
	"net/http"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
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

func NewAuthService(jwtHelper *jwt.JWTHelper, userService user.UserService, log zerolog.Logger) AuthService {
	return &authService{jwtHelper: jwtHelper, userService: userService, log: log}
}

func (s *authService) ValidateBearerToken(ctx context.Context, token string) (models.User, error) {
	var err error
	claims, err := s.jwtHelper.ValidateJWT(token)
	s.log.Err(err)
	if err != nil {
		return models.User{}, err
	}
	userId, err := uuid.Parse(claims.Subject)
	s.log.Err(err)
	if err != nil {
		return models.User{}, err
	}
	return models.User{ID: userId, Username: claims.Username, Email: claims.Email}, nil
}

func (s *authService) LoginByBearerToken(ctx context.Context, user models.User) (string, *models.ErrorResponse) {
	var err error
	userFromStorage, inError := s.userService.FindByUsername(ctx, user.Username)
	if inError != nil {
		return "", inError
	}
	if err = utils.VerifyPassword(userFromStorage.HashedPassword, user.Password); err != nil {
		return "", &models.ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "invalid password",
		}
	}
	token, err := s.jwtHelper.GenerateJWT(user)
	if err != nil {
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
