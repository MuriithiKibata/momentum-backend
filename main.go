package main

import (
	"database/sql"
	"momentum-backend/controllers"
	"momentum-backend/initializers"
	"momentum-backend/middleware"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// Define a struct that has the data type for the data
type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Freshness int       `json:"freshness"`
	CreatedAt time.Time `json:"created_at"`
}

var db *sql.DB

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
	initializers.SyncDatabase()
}



func main() {
	r := gin.Default()

	r.POST("/signup", controllers.SignUp)
	r.POST("/login", controllers.Login)
	r.GET("/validate", middleware.ValidateToken, controllers.Validate)
	r.GET("/todos", controllers.GetTodos)
	r.POST("/todos", controllers.CreateTodos)
	r.GET("/todos/:id", controllers.ShowTodo)
	r.DELETE("/todos/:id", controllers.DeleteTodo)
	r.PATCH("/todos/:id", controllers.UpdateTodo)
	r.PATCH("/todos/complete", controllers.CompleteTodos)
	r.GET("/categories", controllers.GetCategories)
	r.POST("/categories", controllers.CreateCategories)
	r.DELETE("/categories/:id", controllers.DeleteCategory)
	r.Run()
}

