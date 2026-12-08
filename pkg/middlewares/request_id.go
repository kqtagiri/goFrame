package middlewares

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ctxKey string

const requestIDKey ctxKey = "request_id"

func RequestID() gin.HandlerFunc {

	return func(c *gin.Context) {

		req_id := c.Request.Header.Get("X-Request-ID")
		if req_id == "" {
			req_id = uuid.NewString()
		}

		c.Request.Header.Set("X-Request-ID", req_id)
		c.Set(requestIDKey, req_id)

		c.Next()

	}

}

func RequestIDFromContext(c *gin.Context) string {

	req_id, exists := c.Get(requestIDKey)
	if exists {
		return req_id.(string)
	}
	return ""

}
