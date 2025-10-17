package handlers

import (
	"gw-currency-wallet/internal/httpserver/router"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/wallet"
	utils_internal "gw-currency-wallet/internal/utils"
	"gw-currency-wallet/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const (
	wallet_module = "wallet_handler"
)

var (
	ErrUserNotFoundInContext    = errors.New("user not found in context")
	ErrInvalidUserTypeInContext = errors.New("invalid user type in context")
)

type WalletHandler interface {
	router.HandlerInterface
	Get(g *gin.Context)
	Deposit(g *gin.Context)
	Withdraw(g *gin.Context)
	Exchange(g *gin.Context)
}

type walletHandler struct {
	walletService wallet.WalletService
	log           zerolog.Logger
}

func NewWalletHandler(walletService wallet.WalletService) WalletHandler {
	return &walletHandler{walletService: walletService, log: logger.WithModule(logger.GetLogger(), wallet_module)}
}

func (h *walletHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/balance", h.Get).
		POST("/wallet/deposit", h.Deposit).
		POST("/wallet/withdraw", h.Withdraw).
		POST("/exchange", h.Exchange)
}

func extractUserFromContext(g *gin.Context) (models.User, error) {
	user, ok := utils_internal.ContextUser(g.Request.Context())
	if !ok {
		g.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found in context"})
		return models.User{}, ErrInvalidUserTypeInContext
	}
	return user, nil
}

// @Summary      Получение баланса пользователя
// @Description  Возвращает сколько денежных средств находится в каждой валюте
// @Tags         wallets
// @Produce      json
// @Success      200  {object}  models.GetBalanceResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Security     JWT
// @Router       /balance [get]
func (h *walletHandler) Get(g *gin.Context) {
	user, err := extractUserFromContext(g)
	if err != nil {
		g.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	balance, inErr := h.walletService.GetWalletByUser(g.Request.Context(), user.ID)
	if inErr != nil {
		g.AbortWithStatusJSON(inErr.Code, inErr.Message)
		return
	}
	g.JSON(http.StatusOK, balance)
}

// @Summary      Пополнение счёта
// @Description  Пополняет баланс в конкретной валюте
// @Tags         wallets
// @Accept       json
// @Produce      json
// @Param        wallet  body      models.DepositBalanceRequest  true  "Данные для пополнения баланса"
// @Success      200     {object}  models.DepositBalanceResponse
// @Failure      400     {object}  models.ErrorResponse
// @Failure      500     {object}  models.ErrorResponse
// @Security     JWT
// @Router       /wallet/deposit [post]
func (h *walletHandler) Deposit(g *gin.Context) {
	user, err := extractUserFromContext(g)
	if err != nil {
		h.log.Error().Err(err).Msg("error extracting user from context")
		g.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	var depositRequest models.DepositBalanceRequest
	if err := g.ShouldBindJSON(&depositRequest); err != nil {
		h.log.Error().Err(err).Msg("error parsing body json")
		g.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	balance, inErr := h.walletService.DepositBalance(g.Request.Context(), user.ID, depositRequest)
	if inErr != nil {
		h.log.Error().Err(err).Msg("deposit error")
		g.AbortWithStatusJSON(inErr.Code, inErr.Message)
		return
	}
	g.JSON(http.StatusOK, balance)
}

// @Summary      Вывод средств
// @Description  Снимает средства с выбранной валюты
// @Tags         wallets
// @Accept       json
// @Produce      json
// @Param        wallet  body      models.WithdrawBalanceRequest  true  "Данные для вывода средств"
// @Success      200     {object}  models.WithdrawBalanceResponse
// @Failure      400     {object}  models.ErrorResponse
// @Failure      500     {object}  models.ErrorResponse
// @Security     JWT
// @Router       /wallet/withdraw [post]
func (h *walletHandler) Withdraw(g *gin.Context) {
	user, err := extractUserFromContext(g)
	if err != nil {
		h.log.Error().Err(err).Msg("error extracting user from context")
		g.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	var withdrawRequest models.WithdrawBalanceRequest
	if err := g.ShouldBindJSON(&withdrawRequest); err != nil {
		h.log.Error().Err(err).Msg("error parsing body json")
		g.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	balance, inErr := h.walletService.WithdrawBalance(g.Request.Context(), user.ID, withdrawRequest)
	if inErr != nil {
		h.log.Error().Err(err).Msg("withdraw error")
		g.AbortWithStatusJSON(inErr.Code, inErr.Message)
		return
	}
	g.JSON(http.StatusOK, balance)
}

// @Summary      Обмен валют
// @Description  Снятие средств с одной валюты пользователя и пополнение другой
// @Tags         wallets
// @Accept       json
// @Produce      json
// @Param        wallet  body      models.CurrencyExchangeRequest  true  "Данные для обмена"
// @Success      200     {object}  models.CurrencyExchangeResponse
// @Failure      400     {object}  models.ErrorResponse
// @Failure      500     {object}  models.ErrorResponse
// @Security     JWT
// @Router       /exchange [post]
func (h *walletHandler) Exchange(g *gin.Context) {
	user, err := extractUserFromContext(g)
	if err != nil {
		h.log.Error().Err(err).Msg("error extracting user from context")
		g.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	var exchangeRequest models.CurrencyExchangeRequest
	if err := g.ShouldBindJSON(&exchangeRequest); err != nil {
		h.log.Error().Err(err).Msg("error parsing body json")
		g.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	balance, inErr := h.walletService.Exchange(g.Request.Context(), user.ID, exchangeRequest)
	if inErr != nil {
		h.log.Error().Err(err).Msg("exchange error")
		g.AbortWithStatusJSON(inErr.Code, inErr.Message)
		return
	}
	g.JSON(http.StatusOK, balance)
}
