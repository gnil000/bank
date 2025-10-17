package handlers

import (
	"gw-currency-wallet/internal/httpserver/router"
	"gw-currency-wallet/internal/services/currency"
	"gw-currency-wallet/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

const (
	currency_module = "currency_handler"
)

type CurrencyHandler interface {
	router.HandlerInterface
	Exchange(g *gin.Context)
}

type currencyHandler struct {
	currencyService currency.CurrencyService
	log             zerolog.Logger
}

func NewCurrencyHandler(currencyService currency.CurrencyService) CurrencyHandler {
	return &currencyHandler{currencyService: currencyService, log: logger.WithModule(logger.GetLogger(), currency_module)}
}

func (h *currencyHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/exchange/rates", h.Exchange)
}

// @Summary      Получение курса валют
// @Description  Возвращает объект курса валют
// @Tags         currency
// @Produce      json
// @Success      200  {object}  models.ExchangeRatesResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Security     JWT
// @Router       /exchange/rates [get]
func (h *currencyHandler) Exchange(g *gin.Context) {
	exch, err := h.currencyService.ExchangeRate(g.Request.Context())
	if err != nil {
		h.log.Error().Str("error", err.Message).Msg("get exchange rate error")
		g.AbortWithStatusJSON(err.Code, err.Message)
		return
	}
	g.JSON(http.StatusOK, exch)
}
