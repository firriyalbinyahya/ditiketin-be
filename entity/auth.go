package entity

import "time"

type Register struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type Login struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserLoginResponse struct {
	Username       string     `json:"username"`
	Email          string     `json:"email"`
	Role           string     `json:"role"`
	AccessToken    string     `json:"access_token"`
	AccessExpired  *time.Time `json:"access_expired"`
	RefreshToken   string     `json:"refresh_token"`
	RefreshExpired *time.Time `json:"refresh_expired"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
