package handlers

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/services"
	"coin_api_server_go/v2/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewWalletInfoHandler(c *gin.Context) {
	req := &models.WalletInfoRequest{}
	c.Request.Body, _ = utils.RequestBodyLog(c)

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.ReturnErrorResult(-9999, err.Error()))
		return
	}

	result1, result2, err := services.NewWalletInfoService(req)

	if result1 != nil {
		c.JSON(http.StatusOK, result1)
	} else if result2 != nil {
		c.JSON(http.StatusOK, result2)
	} else {
		c.JSON(http.StatusOK, err)
	}
}
