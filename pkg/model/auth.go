package model

import "context"

type AuthService interface {
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*AuthResponse, error)
	Register(ctx context.Context, req *CreateUserRequest) (*User, error)
}
