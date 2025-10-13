package handlers

import (
	"gw-currency-wallet/internal/httpserver/router"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/authorization"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler interface {
	router.HandlerInterface
	Registration(g *gin.Context)
	Login(g *gin.Context)
}

type authHandler struct {
	authService authorization.AuthService
}

func NewAuthHandler(authService authorization.AuthService) AuthHandler {
	return &authHandler{authService: authService}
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
		g.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if inError := h.authService.Registration(g.Request.Context(), user); inError != nil {
		g.AbortWithStatusJSON(inError.Code, inError)
		return
	}
	g.Status(http.StatusOK)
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
		g.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, inError := h.authService.LoginByBearerToken(g.Request.Context(), user)
	if inError != nil {
		g.AbortWithStatusJSON(inError.Code, inError)
		return
	}
	g.String(http.StatusOK, token)
}
