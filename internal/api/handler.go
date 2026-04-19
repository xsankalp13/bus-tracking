package api

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"bus-tracker/internal/models"
	"bus-tracker/internal/service"
	"bus-tracker/internal/whatsapp"
)

func RegisterRoutes(router *gin.Engine) {

	// ---------- HEALTH ----------
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// ---------- GPS UPDATE ----------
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

	// ---------- FETCH LOCATION ----------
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

	// ---------- GENERATE TRACKING LINK ----------
	router.GET("/api/track/generate/:device_id", func(c *gin.Context) {
		deviceID := c.Param("device_id")

		token, err := service.GenerateToken(deviceID)
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to generate token"})
			return
		}

		link := "https://bus.gopainfree.in/track/" + token

		c.JSON(200, gin.H{
			"tracking_link": link,
		})
	})

	// ---------- TRACKING PAGE (HTML) ----------
	router.GET("/track/:token", func(c *gin.Context) {
		token := c.Param("token")

		c.HTML(200, "track.html", gin.H{
			"token": token,
		})
	})

	// ---------- TRACKING DATA API ----------
	router.GET("/api/track/:token", func(c *gin.Context) {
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

	// ---------- WEBHOOK VERIFY ----------
	router.GET("/webhook", func(c *gin.Context) {
		mode := c.Query("hub.mode")
		token := c.Query("hub.verify_token")
		challenge := c.Query("hub.challenge")

		if mode == "subscribe" && token == os.Getenv("VERIFY_TOKEN") {
			c.String(200, challenge)
			return
		}

		c.String(403, "Forbidden")
	})

	// ---------- WEBHOOK RECEIVE ----------
	router.POST("/webhook", func(c *gin.Context) {

		var body map[string]interface{}
		if err := c.BindJSON(&body); err != nil {
			c.Status(400)
			return
		}

		// SAFE parsing (avoid crashes)
		entry, ok := body["entry"].([]interface{})
		if !ok || len(entry) == 0 {
			c.Status(200)
			return
		}

		changes := entry[0].(map[string]interface{})["changes"].([]interface{})
		value := changes[0].(map[string]interface{})["value"].(map[string]interface{})

		messages, exists := value["messages"]
		if !exists {
			c.Status(200)
			return
		}

		msg := messages.([]interface{})[0].(map[string]interface{})

		from := msg["from"].(string)

		textObj, ok := msg["text"].(map[string]interface{})
		if !ok {
			c.Status(200)
			return
		}

		text := textObj["body"].(string)

		println("📩 Message from:", from, "| Text:", text)

		// ---------- TEMP LOGIC ----------
		// Later we will parse "bus 5"
		deviceID := "bus_5_device"

		tokenStr, err := service.GenerateToken(deviceID)
		if err != nil {
			println("Token error:", err.Error())
			c.Status(200)
			return
		}

		link := "https://bus.gopainfree.in/track/" + tokenStr

		err = whatsapp.SendMessage(from, link)
		if err != nil {
			println("WhatsApp send error:", err.Error())
		}

		c.Status(200)
	})

	router.POST("/api/bus", func(c *gin.Context) {
		var req models.CreateBusRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "invalid request"})
			return
		}

		err := service.CreateBus(req)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"status": "bus created"})
	})

	router.GET("/api/buses", func(c *gin.Context) {
		buses, err := service.GetAllBuses()
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to fetch buses"})
			return
		}

		c.JSON(200, buses)
	})

	router.GET("/api/bus/:device_id/link", func(c *gin.Context) {
		deviceID := c.Param("device_id")

		token, err := service.GenerateToken(deviceID)
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to generate link"})
			return
		}

		link := "https://bus.gopainfree.in/track/" + token

		c.JSON(200, gin.H{
			"link": link,
		})
	})

}
