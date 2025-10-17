package router

import (
	"gw-currency-wallet/internal/httpserver/middlewares"
	"gw-currency-wallet/internal/services/authorization"

	"github.com/gin-gonic/gin"
)

type HandlerInterface interface {
	RegisterRoutes(api *gin.RouterGroup)
}

func RegisterPublicEndpoints(router *gin.Engine, group string, handlers ...HandlerInterface) {
	api := router.Group(group)
	for _, handler := range handlers {
		handler.RegisterRoutes(api)
	}
}

func RegisterProtectedEndpoints(router *gin.Engine, group string, authService authorization.AuthService, handlers ...HandlerInterface) {
	protected := router.Group(group)
	protected.Use(middlewares.BearerAuthMiddleware(authService))
	for _, handler := range handlers {
		handler.RegisterRoutes(protected)
	}
}
