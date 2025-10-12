package authorization

import "gw-currency-wallet/internal/models"

type AuthServiceInterface interface {
	ValidateBearerToken(token string) (models.User, error)
	LoginByBearerToken(user models.User) (string, *models.ErrorResponse)
	Registration(user models.RegistrationUserRequest) *models.ErrorResponse
}
