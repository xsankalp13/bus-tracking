package main

import (
	"fmt"

	"bus-tracker/internal/api"
	"bus-tracker/internal/config"
	"bus-tracker/internal/db"

	"bus-tracker/internal/cache"

	"strings"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg := config.LoadConfig()

	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db.InitDB(connStr)
	cache.InitRedis(cfg.RedisAddr)

	router := gin.Default()

	router.LoadHTMLGlob("templates/*")
	router.Static("/assets", "./assets")

	// Admin frontend static files
	router.Static("/admin/assets", "./frontend-admin/dist/assets")
	router.GET("/admin", func(c *gin.Context) {
		c.File("./frontend-admin/dist/index.html")
	})

	api.RegisterRoutes(router)
	api.RegisterAuthRoutes(router)
	api.RegisterAdminRoutes(router)

	// Fallback for SPA routing
	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/admin") {
			c.File("./frontend-admin/dist/index.html")
			return
		}
		c.JSON(404, gin.H{"error": "not found"})
	})

	router.Run(":" + cfg.Port)

}
