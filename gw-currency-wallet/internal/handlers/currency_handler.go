package handlers

import (
	"gw-currency-wallet/internal/httpserver/router"
	"gw-currency-wallet/internal/services/currency"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CurrencyHandler interface {
	router.HandlerInterface
	Exchange(g *gin.Context)
}

type currencyHandler struct {
	currencyService currency.CurrencyService
}

func NewCurrencyHandler(currencyService currency.CurrencyService) CurrencyHandler {
	return &currencyHandler{currencyService: currencyService}
}

func (h *currencyHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/exchange/rates", h.Exchange)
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
		g.AbortWithStatusJSON(err.Code, err.Message)
		return
	}
	g.JSON(http.StatusOK, exch)
}
