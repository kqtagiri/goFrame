package middlewares

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

type userIDKey string

const user_id userIDKey = "user_id"

func Auth(c *gin.Context) gin.HandlerFunc {

	return func(c *gin.Context) {

		header := c.GetHeader("Authorization")
		if header == "" {
			slog.Warn("Get invalid auth header")
			c.JSON(401, gin.H{"error": "Invalid authorization header"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		if tokenStr == "" || tokenStr == header {
			slog.Warn("Get invalid auth header")
			c.JSON(401, gin.H{"error": "Invalid authorization header"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("invalid singing method:%v", token.Header["alg"])
			}
			return []byte(os.Getenv("ACCESS_SECRET_KEY")), nil
		})

		if err != nil || !token.Valid {
			slog.Error("Invalid token")
			c.JSON(401, gin.H{"error": "Invlaid token"})
			c.Abort()
			return
		}

		claims, _ := token.Claims.(jwt.MapClaims)
		c.Set(user_id, claims["sub"])
		c.Next()

	}

}
