package main

import (
	"fmt"

	"github.com/KD4-80165/url-shortener/config"
	"github.com/KD4-80165/url-shortener/internal/handler"
	"github.com/KD4-80165/url-shortener/internal/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	config.Load()
	config.ConnectDB()
	config.ConnectRedis()

	r := gin.Default()

	r.POST("/api/register", handler.Register)
	r.POST("/api/login", handler.Login)
	r.GET("/:code", handler.Redirect)

	r.POST("/api/shorten",
		middleware.RateLimit(10, 3600),
		middleware.OptionalAuth(),
		handler.ShortenURL,
	)

	auth := r.Group("/api")
	auth.Use(middleware.AuthRequired())
	{
		auth.GET("/urls", handler.GetMyURLs)
		auth.DELETE("/urls/:code", handler.DeleteURL)
		auth.GET("/urls/:code/stats", handler.GetStats)
	}

	fmt.Println("Server running on port", config.App.AppPort)
	r.Run(":" + config.App.AppPort)
}
