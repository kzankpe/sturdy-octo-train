package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"log/slog"

	"github.com/kzankpe/sturdy-octo-train/internal/platform/postgres"
	"github.com/kzankpe/sturdy-octo-train/internal/platform/redis"

	httpmiddleware "github.com/kzankpe/sturdy-octo-train/internal/platform/http/middleware"
)

func NewRouter(
	logger *slog.Logger,
	db *postgres.DB,
	redisClient *redis.Client,
) *gin.Engine {
	router := gin.New()

	router.Use(
		httpmiddleware.RequestID(),
		httpmiddleware.Recovery(logger),
		httpmiddleware.Logging(logger),
	)

	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.GET("/health/ready", func(c *gin.Context) {
		if err := db.HealthCheck(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "not_ready",
				"reason": "database_unavailable",
			})
			return
		}

		if err := redisClient.HealthCheck(
			c.Request.Context(),
		); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "not_ready",
				"reason": "redis_unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	return router
}
