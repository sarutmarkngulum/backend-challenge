package services

import "time"

type RegisterUserInput struct {
	Name     string
	Email    string
	Password string
}

type LoginUserInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserOutput struct {
	AccessToken string `json:"access_token"`
}

type UserOutput struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateUserInput struct {
	Name  string
	Email string
}

type DeleteUserOutput struct {
	Message string `json:"message"`
}
