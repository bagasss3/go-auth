package handler

import (
	"net/http"

	"github.com/bagasss3/go-auth/internal/config"
	"github.com/bagasss3/go-auth/internal/helper"
	"github.com/bagasss3/go-auth/internal/middleware"
	"github.com/bagasss3/go-auth/pkg/model"
	"github.com/bagasss3/go-auth/pkg/response"
	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
)

type userHandler struct {
	userService model.UserMethodService
}

func NewUserHandler(userService model.UserMethodService) *userHandler {
	return &userHandler{
		userService: userService,
	}
}

func (h *userHandler) Register(g *echo.Group, jwtMiddleware *middleware.JWTMiddleware) {
	api := g.Group("/user")
	{
		api.POST("", h.create, jwtMiddleware.AuthRequired())
		api.GET("/:id", h.getByID, jwtMiddleware.AuthRequired())
		api.GET("/profile", h.getProfile, jwtMiddleware.AuthRequired())
	}
}

func (h *userHandler) create(c echo.Context) error {
	var req *model.CreateUserRequest

	if err := c.Bind(&req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), config.BadRequest)
	}

	if err := c.Validate(req); err != nil {
		log.Error(err)
		return response.ResponseInterfaceError(c, http.StatusBadRequest, config.BadRequest, helper.GetValueBetween(err.Error(), "Error:", "tag"))
	}

	result, err := h.userService.Create(c.Request().Context(), req)
	if err != nil {
		log.Error(err)
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusCreated, result, "Store Author")
}

func (h *userHandler) getByID(c echo.Context) error {
	id := c.Param("id")

	result, err := h.userService.FindByID(c.Request().Context(), id)
	if err != nil {
		log.Error(err)
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, result, "Find User By ID")
}

func (h *userHandler) getProfile(c echo.Context) error {
	claims, ok := middleware.GetUserFromContext(c)
	if !ok {
		return response.ResponseInterfaceError(c, http.StatusUnauthorized, "User not authenticated", config.BadRequest)
	}

	result, err := h.userService.FindByID(c.Request().Context(), claims.UserID)
	if err != nil {
		log.Error(err)
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, result, "User Profile")
}
