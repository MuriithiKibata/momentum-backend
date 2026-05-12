package controllers

import (
	"momentum-backend/models"
	"net/http"
    "momentum-backend/initializers"
	"github.com/gin-gonic/gin"
)
func GetTodos(c *gin.Context) {
    var body models.Todo

    if c.ShouldBindJSON(&body) != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Request body malformed",
        })
        return
    }

    newTodo := models.Todos{
        Name: body.Name,
        DateDue: body.DateDue,
        Completed: body.Completed,
        DependentOn: body.DependentOn,
    }

    if err := initializers.DB.Create(&newTodo).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to create the todo",
            "reason" : err.Error(),
        })
        return
    }
    c.JSON(201, newTodo)

}

func UpdateTodo(c *gin.Context) {

    id := c.Param("id")

    var todo models.Todo

    if err := initializers.DB.First(&todo, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Todo with that ID does not exist",
            "reason": err.Error(),
        })
        return
    }
    var body models.Todos

    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Request is malformed",
            "reason": err.Error(),
        })
        return
    }

    todo.Name = body.Name
    todo.DateDue = body.DateDue
    todo.DependentOn = body.DependentOn
    todo.Completed = body.Completed


    if err := initializers.DB.Save(&todo).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error" : "A server error occured",
            "reason": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, todo)
}

func ShowTodo(c *gin.Context) {
 id := c.Param("id")

 var todo models.Todo

 if err := initializers.DB.First(&todo, id).Error; err != nil {
    c.JSON(http.StatusNotFound, gin.H{
        "error": "Todo  with that ID does not exist",
        "reason": err.Error(),
    })
    return
 }
 c.JSON(http.StatusOK, todo)
}

func DeleteTodo(c *gin.Context) {
    id := c.Param("id")



    if err := initializers.DB.Delete(&models.Todo{}, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Failed to delete. Reason Todo Not Found",
            "reason": err.Error(),
        })
        return
    }

    c.JSON(http.StatusAccepted, gin.H{"message": "Todo successfully removed"})
}