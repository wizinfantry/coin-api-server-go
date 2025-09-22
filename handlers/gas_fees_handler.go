package handlers

import (
	"coin_api_server_go/v2/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewGasFeesHandler(c *gin.Context) {
	result, err := services.NewGasFeesService()
	if err != nil {
		c.JSON(http.StatusOK, err)
	} else {
		c.JSON(http.StatusOK, result)
	}
}
