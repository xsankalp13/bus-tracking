package api

import (
	"bus-tracker/internal/models"
	"bus-tracker/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(router *gin.Engine) {
	authGroup := router.Group("/api/auth")
	{
		authGroup.POST("/login", func(c *gin.Context) {
			var req models.LoginRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
				return
			}

			token, user, err := service.AuthenticateUser(req)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				return
			}

			c.JSON(http.StatusOK, models.LoginResponse{
				Token: token,
				User:  *user,
			})
		})

		// Protected route to get current user info
		protected := authGroup.Group("/")
		protected.Use(AuthMiddleware())
		{
			protected.GET("/me", func(c *gin.Context) {
				userID, _ := c.Get("user_id")
				username, _ := c.Get("username")
				role, _ := c.Get("role")

				c.JSON(http.StatusOK, gin.H{
					"id":       userID,
					"username": username,
					"role":     role,
				})
			})
		}
	}
}
