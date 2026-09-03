package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(
		func(c *gin.Context, recovered any) {
			requestID := GetRequestID(c)

			logger.Error(
				"panic recovered",
				slog.Any("error", recovered),
				slog.String("request_id", requestID),
			)

			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				gin.H{
					"error": gin.H{
						"code":    "internal_error",
						"message": "internal server error",
					},
					"request_id": requestID,
				},
			)
		},
	)
}
