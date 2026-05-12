package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)
func ValidateToken(c *gin.Context) {
	fmt.Println("In middleware")

	
	c.Next()
}