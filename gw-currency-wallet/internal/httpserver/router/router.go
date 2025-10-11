package router

import (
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

// func RegisterProtectedEndpoints(router *gin.Engine, authService services.AuthServiceInterface, log zerolog.Logger, handlers ...HandlerInterface) {
// 	protected := router.Group("/")
// 	protected.Use(middlewares.BearerAuthMiddleware(authService, log))
// 	for _, handler := range handlers {
// 		handler.RegisterRoutes(protected)
// 	}
// }
