package middlewares

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {

	return func(c *gin.Context) {

		start := time.Now()

		c.Next()

		slog.Info("http",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Request.Response.StatusCode,
			"duration", time.Since(start).Seconds(),
			"request_id", RequestIDFromContext(c),
		)

	}

}
