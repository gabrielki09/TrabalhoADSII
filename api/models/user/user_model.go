package usermodel

import "time"

type UserModels struct {
	ID        int
	Name      string
	CPF       string
	Login     string
	Password  string
	IsAdmin   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
