package controllers

import (
	"momentum-backend/initializers"
	"momentum-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context) {
	var categories []models.Category

	if err := initializers.DB.Find(&categories).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Internal Server Error",
			"reason": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, categories)
}


func CreateCategories(c *gin.Context) {
	var body models.CategoryReq

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Malformed Request",
			"reason": err.Error(),
		})
		return
	}

	category := models.Category{
		Name: body.Name,
	}

	if err := initializers.DB.Create(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "A server error occured",
			"reason": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, category)
}