package middlewares

import (
	"gw-currency-wallet/internal/services/authorization"
	utils_internal "gw-currency-wallet/internal/utils"
	"gw-currency-wallet/pkg/logger"
	"gw-currency-wallet/pkg/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/rs/xid"
)

const (
	reqIdKey = "X-Request-ID"
)

func LogContextMiddleware(log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := xid.New().String()
		reqLog := log.With().Str(reqIdKey, reqID).Logger()
		ctx := logger.ContextWithLogger(c.Request.Context(), reqLog)
		ctx = utils.ContextWithRequestID(ctx, reqID)
		c.Request = c.Request.WithContext(ctx)
		c.Writer.Header().Set(reqIdKey, reqID)
		c.Next()
	}
}

func BearerAuthMiddleware(authService authorization.AuthService, log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		headerValue := c.Request.Header.Get("Authorization")
		if !strings.HasPrefix(headerValue, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			return
		}
		parts := strings.Split(headerValue, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			return
		}
		token := parts[1]
		user, err := authService.ValidateBearerToken(c.Request.Context(), token)
		log.Err(err).Msg("Token validation error")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		ctx := utils_internal.ContextWithUser(c.Request.Context(), user)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
