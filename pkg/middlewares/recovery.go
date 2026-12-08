package middlewares

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {

	return func(c *gin.Context) {

		defer func() {

			if rec := recover(); rec != nil {
				slog.Error("panic recovered",
					"panic", rec,
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
				)
				c.JSON(500, gin.H{"error": "invalid server error"})
			}

		}()

		c.Next()

	}

}
