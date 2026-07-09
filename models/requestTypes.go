package models

import (
	"time"

)
type AuthInput struct {
    Email    string `json:"email" binding:"required"`
    Password string `json:"password" binding:"required"`
}


type RegInput struct {
     Fullname string `json:"full_name" binding:"required"`
     Email    string `json:"email" binding:"required"`
     Password string `json:"password" binding:"required"`
}

type Todos struct {
    Name string `json:"name"`
    DateDue time.Time `json:"date_due" time_format:"2006-01-02"`
    Completed bool `json:"completed"`
    Description *string `json:"description"`
    Priority string `json:"priority"`
    CategoryID int ` json:"category"`
    DependentOn *uint
}

type CategoryReq struct {
    Name string `json:"name"`
}