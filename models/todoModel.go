package models

import (
	"time"
	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	Name string
	DateDue time.Time
	Priority string
	Description *string `gorm:"type:text"`
	Completed bool `gorm:"default:false"`
	DependentOn *uint
	Dependency *Todo `gorm:"foreignKey:DependentOn"`
	CategoryID *uint
	Category *Category
}