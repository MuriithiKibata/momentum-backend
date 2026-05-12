package models

import (
	"time"

	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	Name string
	DateDue time.Time
	Completed bool `gorm:"default:false"`
	DependentOn *uint
	Dependency *Todo `gorm:"foreignKey:DependentOn"`
}