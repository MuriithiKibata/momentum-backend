package controllers

import (
	"momentum-backend/models"
	"net/http"
    "momentum-backend/initializers"
	"github.com/gin-gonic/gin"
)



func GetTodos(c *gin.Context) {

    var todos []models.Todo

    if err := initializers.DB.Where("completed = ?", false).Find(&todos).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Todos not found",
            "reason": err.Error(),
        })
        return
    }
    c.JSON(http.StatusOK, todos)
}



func CreateTodos(c *gin.Context) {
    var body models.Todos

   if err :=  c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Request body malformed",
            "reason": err.Error(),
        },)
        return
    }

    newTodo := models.Todos{
        Name: body.Name,
        DateDue: body.DateDue,
        Completed: body.Completed,
        Description: body.Description,
        Priority: body.Priority,
        CategoryID: body.CategoryID,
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
    todo.Description = body.Description
    todo.Priority = body.Priority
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



func CompleteTodos(c *gin.Context) {

        type CompleteRequest struct {
    ID uint `json:"todo_id"`
}


  var body CompleteRequest
    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
        return
    }

    var todo models.Todo

    if err := initializers.DB.First(&todo, body.ID).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
        return
    }

    newStatus := !todo.Completed

    if err := initializers.DB.Model(&todo).Select("Completed").Updates(models.Todo{Completed: newStatus}).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "A server error occured",
            "reason": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Todo Completed",
    
    })

}