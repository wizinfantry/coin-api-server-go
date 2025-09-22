package handlers

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/services"
	"coin_api_server_go/v2/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewJettonProductSelectHandler(c *gin.Context) {
	req := &models.JettonProductSelectRequest{}
	c.Request.Body, _ = utils.RequestBodyLog(c)

	// if err := c.ShouldBindJSON(req); err != nil {
	// 	if !(err.Error() == "EOF" || err.Error() == "http: request body is empty") {
	// 		c.JSON(http.StatusOK, utils.ReturnErrorResult(-9999, err.Error()))
	// 	}
	// }

	result, err := services.NewJettonProductSelectService(req)
	if err != nil {
		c.JSON(http.StatusOK, err)
	}
	c.JSON(http.StatusOK, result)
}
