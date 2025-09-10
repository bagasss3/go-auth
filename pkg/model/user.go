package model

import (
	"context"

	"github.com/guregu/null/v5"
)

var (
	UserKey string = "user"
)

type UserRole string

const (
	UserRoleAdmin  UserRole = "admin"
	UserRoleAuthor UserRole = "author"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
)

type User struct {
	ID            string      `json:"id" gorm:"type:text;primary_key"`
	Email         string      `json:"email" gorm:"type:varchar(255);uniqueIndex;not null"`
	Password      null.String `json:"-" gorm:"type:varchar(255)"`
	OAuthProvider null.String `json:"oauth_provider,omitempty" gorm:"type:varchar(50);column:oauth_provider"`
	OAuthID       null.String `json:"oauth_id,omitempty" gorm:"type:varchar(255);column:oauth_id"`
	Role          UserRole    `json:"role" gorm:"type:user_role;not null;default:author"`
	Status        UserStatus  `json:"status" gorm:"type:user_status;not null;default:active"`
	CreatedAt     int64       `json:"created_at" gorm:"not null"`
	CreatedBy     null.String `json:"created_by,omitempty" gorm:"type:text"`
	UpdatedAt     int64       `json:"updated_at" gorm:"not null"`
	UpdatedBy     null.String `json:"updated_by,omitempty" gorm:"type:text"`
}

type CreateUserRequest struct {
	Email    string   `json:"email" validate:"required,email"`
	Password string   `json:"password" validate:"required,min=6"`
	Role     UserRole `json:"role" validate:"required,oneof=admin author"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	User         *User  `json:"user"`
}

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, user *User) (*User, error)
	Update(ctx context.Context, user *User, id string) (*User, error)
	FindAll(ctx context.Context) ([]*User, error)
	Delete(ctx context.Context, id string) error
	PluckAllBy(ctx context.Context, pagination Pagination, conditions []*GormWhere) ([]string, error)
	FindAllByIDs(ctx context.Context, ids []string) ([]*User, error)
}

type UserMethodService interface {
	FindByID(ctx context.Context, id string) (*User, error)
	Create(ctx context.Context, req *CreateUserRequest) (*User, error)
}
