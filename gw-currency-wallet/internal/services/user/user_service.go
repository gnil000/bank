package user

import (
	"context"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/storages/entities"
	"gw-currency-wallet/internal/storages/repositories"
	"gw-currency-wallet/pkg/utils"
	"net/http"
	"strings"

	"github.com/jinzhu/copier"
)

type UserService interface {
	Create(ctx context.Context, user models.User) *models.ErrorResponse
	FindByUsername(ctx context.Context, username string) (models.User, *models.ErrorResponse)
}

type userService struct {
	userRepo repositories.UserRepo
}

func NewUserService(userRepo repositories.UserRepo) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) Create(ctx context.Context, user models.User) *models.ErrorResponse {
	var userEntity entities.User
	var err error
	if err = copier.Copy(&userEntity, &user); err != nil {
		return &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	userEntity.HashedPassword, err = utils.HashPassword(user.Password)
	if err != nil {
		return &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if err = s.userRepo.Save(ctx, userEntity); err != nil {
		return &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	return nil
}

func (s *userService) FindByUsername(ctx context.Context, username string) (models.User, *models.ErrorResponse) {
	var userModel models.User
	userEntity, err := s.userRepo.Find(ctx, username)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return models.User{}, &models.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "user not found",
			}
		}
		return models.User{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	if err = copier.Copy(&userModel, &userEntity); err != nil {
		return models.User{}, &models.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		}
	}
	return userModel, nil
}
