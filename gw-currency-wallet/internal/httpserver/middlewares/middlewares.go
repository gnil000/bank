package middlewares

// "net/http"
// "strings"

// "github.com/gin-gonic/gin"
//"github.com/google/uuid"
//"github.com/rs/zerolog"

// func LogContextMiddleware() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		reqID := uuid.New().String()
// 		log = log.With().Str("request_id", reqID).Logger()
// 		c.Set("logger", log)
// 		c.Writer.Header().Set("X-Request-ID", reqID)
// 		c.Next()
// 	}
// }

// func BearerAuthMiddleware(authService services.AuthServiceInterface) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		log.Info().Msg("начат процесс аутентификации bearer")
// 		headerValue := c.Request.Header.Get("Authorization")
// 		if !strings.HasPrefix(headerValue, "Bearer ") {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
// 			return
// 		}
// 		parts := strings.Split(headerValue, " ")
// 		if len(parts) != 2 || parts[0] != "Bearer" {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
// 			return
// 		}
// 		token := parts[1]
// 		user, err := authService.ValidateBearerToken(token)
// 		log.Err(err).Msg("Ошибка валидации токена")
// 		if err != nil {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
// 			return
// 		}
// 		c.Set("user", user)
// 		c.Next()
// 	}
// }
