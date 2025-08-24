package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthResponse struct {
	Status    string    `json:"status" example:"healthy"`
	Timestamp time.Time `json:"timestamp" example:"2023-01-01T00:00:00Z"`
	Version   string    `json:"version" example:"1.0.0"`
}

// HealthCheck godoc
// @Summary      Health check endpoint
// @Description  Check if the service is running
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Router       /health [get]
func HealthCheck(c *gin.Context) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
	}

	c.JSON(http.StatusOK, response)
}

type PingResponse struct {
	Message string `json:"message" example:"pong"`
}

// Ping godoc
// @Summary      Ping endpoint
// @Description  Simple ping endpoint
// @Tags         ping
// @Accept       json
// @Produce      json
// @Success      200  {object}  PingResponse
// @Router       /ping [get]
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, PingResponse{
		Message: "pong",
	})
}