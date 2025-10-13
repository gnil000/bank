package middlewares

import (
	"gw-currency-wallet/internal/services/authorization"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/rs/xid"
)

func LogContextMiddleware(log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := xid.New().String()
		log = log.With().Str("X-Request-ID", reqID).Logger()
		c.Set("logger", log)
		c.Writer.Header().Set("X-Request-ID", reqID)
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
		c.Set("user", user)
		c.Next()
	}
}
