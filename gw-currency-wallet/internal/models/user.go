package models

import "github.com/google/uuid"

type User struct {
	ID             uuid.UUID
	Username       string
	Password       string
	HashedPassword string
	Email          string
}

type RegistrationUserRequest struct {
	Username string `json:"username" binding:"required,min=5"`
	Password string `json:"password" binding:"required,min=8"`
	Email    string `json:"email" binding:"required"`
}

type AutorizationUserRequest struct {
	Username string `json:"username" binding:"required,min=5"`
	Password string `json:"password" binding:"required,min=8"`
}
