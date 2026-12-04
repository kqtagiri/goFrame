package main

import (
	"auth/internal/config"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"pkg/postgres"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	ctx := context.Context(context.Background())

	cfg := config.FillConfig()
	pgPool, err := postgres.NewPostgresPool(ctx, cfg.PostgresConnString)
	if err != nil {
		slog.Error(err.Error())
		return
	}
	defer pgPool.Close()

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"Method":  c.Request.Method,
			"Status":  200,
			"Message": "Hello from gin!",
		})
	})

	server := http.Server{
		Addr:    ":9111",
		Handler: r,
	}

	go func() {

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error(err.Error())
			return
		}

	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	context, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := server.Shutdown(context); err != nil {
		slog.Error(err.Error())
		return
	}

}
