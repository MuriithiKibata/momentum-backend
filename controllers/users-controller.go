package controllers

import (
	"fmt"
	"momentum-backend/initializers"
	"momentum-backend/models"
	"net/http"
	"os"
	"time"
	"strings"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

func SignUp(c *gin.Context) {
	var Body models.RegInput
	// Create the body to store the request

	if c.Bind(&Body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read body",
		})
		return
	}

	// Hash the password

	hash, err := bcrypt.GenerateFromPassword([]byte(Body.Password), 10)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to Hash Password",
		})
		return
	}
	// Create the user
	names := strings.Split(Body.Fullname, " ")

	user := models.User{Email: Body.Email, Password: string(hash), 
		                FirstName: names[0], LastName: names[1]}

	result := initializers.DB.Create(&user)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Bad Request. User could not be created",
		})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour * 24 * 30).Unix(),
	})

	signedToken, err := token.SignedString([]byte(os.Getenv("SECRET")))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Token could not be signed",
			"reason": err,
		})
		return
	}

	//Respond

	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"token": signedToken,
	})

}
func Login(c *gin.Context) {
	var Body models.AuthInput
	// Get the email and the password of the body
	var user models.User

	if err := c.Bind(&Body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "An error occured",
			"reason": err,
		})
	}

	fmt.Println(Body.Email)
	initializers.DB.First(&user, "email = ?", Body.Email)
	// Look for the requested user
	if user.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Invalid Email",
		})
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(Body.Password))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Incorrect Password",
			"reason": err.Error(),
		})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour * 24 * 30).Unix(),
	})

	signedToken, err := token.SignedString([]byte(os.Getenv("SECRET")))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Token could not be signed",
			"reason": err.Error(),
		})
		return
	}
	//Respond

	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"token": signedToken,
	})
	// Compare sent in pass with saved user pass hash

	// Generate JWT and send it
}

func Validate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "I'm Logged in",
	})
}
