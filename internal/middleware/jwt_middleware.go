package middleware

import (
	"net/http"
	"strings"

	"github.com/bagasss3/go-auth/pkg/auth"
	"github.com/labstack/echo/v4"
)

type JWTMiddleware struct {
	jwtManager *auth.JWTManager
}

func NewJWTMiddleware(jwtManager *auth.JWTManager) *JWTMiddleware {
	return &JWTMiddleware{
		jwtManager: jwtManager,
	}
}

func (m *JWTMiddleware) AuthRequired() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}

			tokenParts := strings.Split(authHeader, " ")
			if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
			}

			tokenString := tokenParts[1]
			claims, err := m.jwtManager.ValidateAccessToken(tokenString)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
			}

			c.Set("jwt_claims", claims)

			return next(c)
		}
	}
}
