package handlers

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/services"
	"coin_api_server_go/v2/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewJettonCoinBalanceHandler(c *gin.Context) {
	req := &models.JettonCoinBalanceRequest{}
	c.Request.Body, _ = utils.RequestBodyLog(c)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, &models.DataResult{
			Result: -9999,
			Data:   err.Error(),
		})
		return
	}

	result, err := services.NewJettonCoinBalanceService(req)
	if err != nil {
		c.JSON(http.StatusOK, err)
	} else {
		c.JSON(http.StatusOK, result)
	}
}
