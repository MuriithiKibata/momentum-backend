package models
import "time"
type AuthInput struct {
    Email    string `json:"email" binding:"required"`
    Password string `json:"password" binding:"required"`
}

type Todos struct {
    Name string `json:"name"`
    DateDue time.Time `json:"date_due" format:"2006-01-02"`
    Completed bool `json:"completed"`
    DependentOn *uint
}