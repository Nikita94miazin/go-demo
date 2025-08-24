package handlers

import (
	"github.com/gin-gonic/gin"
)

// HealthCheck godoc
// @Summary      Health check
// @Description  Returns service status
// @Tags         health
// @Produce      json
// @Success      200 {object} map[string]string
// @Router       /health-check [get]
func HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{"status": "healthy"})
}
