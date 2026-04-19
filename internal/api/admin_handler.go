package api

import (
	"bus-tracker/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterAdminRoutes(router *gin.Engine) {
	adminGroup := router.Group("/api/admin")
	adminGroup.Use(AuthMiddleware()) // Protect all routes under /api/admin
	{
		adminGroup.GET("/stats", func(c *gin.Context) {
			buses, err := service.GetAllBuses()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stats"})
				return
			}

			// For the minimal dashboard MVP
			c.JSON(http.StatusOK, gin.H{
				"total_buses": len(buses),
				"active_buses": len(buses), // Assuming all are active for now
				"total_trips": 0,
			})
		})
	}
}
