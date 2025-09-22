package handlers

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/services"
	"coin_api_server_go/v2/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewUsersSyncHandler(c *gin.Context) {
	req := &models.UsersSyncRequest{}
	c.Request.Body, _ = utils.RequestBodyLog(c)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, &models.ErrorResult{
			Result: -9999,
			Data:   err.Error(),
		})
		return
	}

	result, err := services.NewUsersSyncService(req)
	if err != nil {
		c.JSON(http.StatusOK, err)
	} else {
		c.JSON(http.StatusOK, result)
	}
}
