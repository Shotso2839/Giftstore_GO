package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"go_giftstore2/models"
)

func GetGift(c *gin.Context) {
	id := c.Param("id")
	gift := models.Gift{
		GiftID: id,
		Name:   "Test Gift",
		Model:  "Basic Model",
	}
	c.JSON(http.StatusOK, gift)
}
