package handlers

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/services"
	"coin_api_server_go/v2/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewWalletJettonSendHandler(c *gin.Context) {
	req := &models.WalletJettonSendRequest{}
	c.Request.Body, _ = utils.RequestBodyLog(c)

	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	result, err := services.NewWalletJettonSendService(req)
	if err != nil {
		c.JSON(http.StatusOK, err)
	} else {
		c.JSON(http.StatusOK, result)
	}
}
