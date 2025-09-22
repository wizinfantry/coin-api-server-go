package handlers

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/services"
	"coin_api_server_go/v2/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewWalletCheckHandler(c *gin.Context) {
	req := &models.WalletCheckRequest{}
	c.Request.Body, _ = utils.RequestBodyLog(c)

	if err := c.ShouldBindBodyWithJSON(req); err != nil {
		c.JSON(http.StatusOK, utils.ReturnErrorResult(-9999, err.Error()))
		return
	}

	result, err := services.NewWalletCheckService(req)
	if err != nil {
		c.JSON(http.StatusOK, err)
	} else {
		c.JSON(http.StatusOK, result)
	}

}
