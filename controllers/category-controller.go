package controllers

import (
	"momentum-backend/initializers"
	"momentum-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CategoryWithCount struct {
	models.Category
	TodoCount int `json:"todo_count"`
}

func GetCategories(c *gin.Context) {
	var categories []CategoryWithCount


	query := `
		categories.*,
		(SELECT COUNT(*) FROM todos WHERE todos.category_id = categories.id AND todos.deleted_at IS NULL) AS todo_count
	`


	if err := initializers.DB.Model(&models.Category{}).Select(query).Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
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


func DeleteCategory(c *gin.Context) {
	id := c.Param("id")

	var category  models.Category

	if err := initializers.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Category with ID not Found",
			"reason": err.Error(),
		})
		return
	}

	if err := initializers.DB.Delete(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "A Server error occured",
			"reason": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Category Successfully Deleted",
	})
}