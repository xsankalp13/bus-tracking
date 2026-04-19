package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"bus-tracker/internal/models"
	"bus-tracker/internal/service"
)

func RegisterRoutes(router *gin.Engine) {

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	router.POST("/api/location/update", func(c *gin.Context) {
		var req models.LocationRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		err := service.UpdateLocation(req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "location stored",
		})
	})

	router.GET("/api/bus/:device_id/location", func(c *gin.Context) {
		deviceID := c.Param("device_id")

		loc, err := service.FetchLocation(deviceID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "location not found",
			})
			return
		}

		c.JSON(http.StatusOK, loc)
	})

	// generate tracking link (temporary API)
	router.GET("/api/track/generate/:device_id", func(c *gin.Context) {
		deviceID := c.Param("device_id")

		token, err := service.GenerateToken(deviceID)
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to generate token"})
			return
		}

		link := "http://localhost:6001/track/" + token

		c.JSON(200, gin.H{
			"tracking_link": link,
		})

	})

	// public tracking endpoint
	router.GET("/track/:token", func(c *gin.Context) {
		token := c.Param("token")

		deviceID, err := service.GetDeviceFromToken(token)
		if err != nil {
			c.JSON(404, gin.H{"error": "invalid token"})
			return
		}

		loc, err := service.FetchLocation(deviceID)
		if err != nil {
			c.JSON(404, gin.H{"error": "location not found"})
			return
		}

		c.JSON(200, gin.H{
			"device_id": deviceID,
			"location":  loc,
		})

	})

}
