package middleware

import (
	"github.com/bagasss3/go-auth/pkg/auth"
	"github.com/bagasss3/go-auth/pkg/model"
	"github.com/labstack/echo/v4"
)

func GetUserFromContext(c echo.Context) (*auth.JWTClaims, bool) {
	claims, ok := c.Get("jwt_claims").(*auth.JWTClaims)
	return claims, ok
}

func GetUserIDFromContext(c echo.Context) (string, bool) {
	claims, ok := GetUserFromContext(c)
	if !ok {
		return "", false
	}
	return claims.UserID, true
}

func GetUserEmailFromContext(c echo.Context) (string, bool) {
	claims, ok := GetUserFromContext(c)
	if !ok {
		return "", false
	}
	return claims.Email, true
}

func GetUserRoleFromContext(c echo.Context) (model.UserRole, bool) {
	claims, ok := GetUserFromContext(c)
	if !ok {
		return "", false
	}
	return claims.Role, true
}

func GetJWTClaimsFromContext(c echo.Context) (*auth.JWTClaims, bool) {
	claims, ok := c.Get("jwt_claims").(*auth.JWTClaims)
	return claims, ok
}

func IsUserAuthenticated(c echo.Context) bool {
	_, ok := GetUserFromContext(c)
	return ok
}
