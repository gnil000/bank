package handlers

import (
	"gw-currency-wallet/internal/httpserver/router"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/authorization"
	"gw-currency-wallet/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const (
	auth_module = "auth_handler"
)

type AuthHandler interface {
	router.HandlerInterface
	Registration(g *gin.Context)
	Login(g *gin.Context)
}

type authHandler struct {
	authService authorization.AuthService
	log         zerolog.Logger
}

func NewAuthHandler(authService authorization.AuthService) AuthHandler {
	return &authHandler{authService: authService, log: logger.WithModule(logger.GetLogger(), auth_module)}
}

func (h *authHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/register", h.Registration).
		POST("/login", h.Login)
}

// @Summary      Регистрация пользователя
// @Description  Регистрирует пользователя в системе
// @Tags         authentication
// @Accept       json
// @Produce      json
// @Param        user  body      models.RegistrationUserRequest  true  "Данные для регистрации пользователя"
// @Success      200
// @Failure      400     {object}  models.ErrorResponse
// @Failure      500     {object}  models.ErrorResponse
// @Router       /register [post]
func (h *authHandler) Registration(g *gin.Context) {
	var user models.RegistrationUserRequest
	if err := g.ShouldBindJSON(&user); err != nil {
		h.log.Error().Err(err).Msg("failed registration")
		g.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if inError := h.authService.Registration(g.Request.Context(), user); inError != nil {
		h.log.Error().Err(errors.New(inError.Message)).Msg("failed registration")
		g.AbortWithStatusJSON(inError.Code, inError)
		return
	}
	g.JSON(http.StatusOK, gin.H{"message": "User registered successfully"})
}

// @Summary      Вход в систему
// @Description  Вход пользователя в систему по логину и паролю. Возвращает jwt токен
// @Tags         authentication
// @Accept       json
// @Produce      json
// @Param        user  body      models.AutorizationUserRequest  true  "Данные для входа пользователя"
// @Success      200 {string} string "JWT токен"
// @Failure      400     {object}  models.ErrorResponse
// @Failure      500     {object}  models.ErrorResponse
// @Router       /login [post]
func (h *authHandler) Login(g *gin.Context) {
	var user models.User
	if err := g.ShouldBindJSON(&user); err != nil {
		h.log.Error().Err(err).Msg("failed login")
		g.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, inError := h.authService.LoginByBearerToken(g.Request.Context(), user)
	if inError != nil {
		h.log.Error().Err(errors.New(inError.Message)).Msg("failed login")
		g.AbortWithStatusJSON(inError.Code, inError)
		return
	}
	g.JSON(http.StatusOK, gin.H{"token": token})
}
