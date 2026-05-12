package initializers

import (
	
	"momentum-backend/models"
)


func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
	DB.AutoMigrate(&models.Todo{})
}