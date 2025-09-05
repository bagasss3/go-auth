package handler

import (
	"net/http"

	"github.com/bagasss3/go-auth/internal/config"
	"github.com/bagasss3/go-auth/internal/helper"
	"github.com/bagasss3/go-auth/internal/service"
	"github.com/bagasss3/go-auth/pkg/model"
	"github.com/bagasss3/go-auth/pkg/response"
	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
)

type authHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *authHandler {
	return &authHandler{
		authService: authService,
	}
}

func (h *authHandler) Register(g *echo.Group) {
	api := g.Group("/auth")
	{
		api.POST("/register", h.register)
		api.POST("/login", h.login)
		api.POST("/refresh", h.refreshToken)
	}
}

func (h *authHandler) register(c echo.Context) error {
	var req *model.CreateUserRequest

	if err := c.Bind(&req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), config.BadRequest)
	}

	if err := c.Validate(req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, config.BadRequest, helper.GetValueBetween(err.Error(), "Error:", "tag"))
	}

	result, err := h.authService.Register(c.Request().Context(), req)
	if err != nil {
		log.Error(err)
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusCreated, result, "User registered successfully")
}

func (h *authHandler) login(c echo.Context) error {
	var req *model.LoginRequest

	if err := c.Bind(&req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), config.BadRequest)
	}

	if err := c.Validate(req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, config.BadRequest, helper.GetValueBetween(err.Error(), "Error:", "tag"))
	}

	result, err := h.authService.Login(c.Request().Context(), req)
	if err != nil {
		log.Error(err)
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, result, "Login successful")
}

func (h *authHandler) refreshToken(c echo.Context) error {
	var req *model.RefreshTokenRequest

	if err := c.Bind(&req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), config.BadRequest)
	}

	if err := c.Validate(req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, config.BadRequest, helper.GetValueBetween(err.Error(), "Error:", "tag"))
	}

	result, err := h.authService.RefreshToken(c.Request().Context(), req)
	if err != nil {
		log.Error(err)
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, result, "Token refreshed successfully")
}
