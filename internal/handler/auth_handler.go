package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bibashjaprel/altia-auth/internal/dto"
	"github.com/bibashjaprel/altia-auth/internal/middleware"
	"github.com/bibashjaprel/altia-auth/internal/service"
	"github.com/bibashjaprel/altia-auth/internal/utils"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.auth.Register(c.Request.Context(), req.Email, req.Password, req.Name)
	switch {
	case errors.Is(err, service.ErrEmailTaken):
		utils.Error(c, http.StatusConflict, err.Error())
		return
	case err != nil:
		utils.Error(c, http.StatusInternalServerError, "failed to register user")
		return
	}

	utils.Success(c, http.StatusCreated, "user registered successfully", service.ToUserResponse(user))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		utils.Error(c, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		utils.Error(c, http.StatusInternalServerError, "failed to login")
		return
	}

	utils.Success(c, http.StatusOK, "login successful", res)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	switch {
	case errors.Is(err, service.ErrInvalidRefreshToken):
		utils.Error(c, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		utils.Error(c, http.StatusInternalServerError, "failed to refresh token")
		return
	}

	utils.Success(c, http.StatusOK, "token refreshed", res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to logout")
		return
	}

	utils.Success(c, http.StatusOK, "logged out successfully", nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt64(middleware.ContextUserIDKey)

	user, err := h.auth.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "user not found")
		return
	}

	utils.Success(c, http.StatusOK, "user fetched successfully", service.ToUserResponse(user))
}
