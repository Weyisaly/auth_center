package model

import "gorm.io/gorm"

type Admin struct {
	gorm.Model
	Login       string `json:"login"`
	Password    string `json:"password"`
	UserRole    string `json:"user_role"`
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	PhoneNumber string `json:"phone_number"`
}
