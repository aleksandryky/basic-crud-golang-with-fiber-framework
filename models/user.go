package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"size:191"`
	Email    string `json:"email" gorm:"size:191;uniqueIndex;not null"`
	Password string `json:"-" gorm:"not null"`
}
