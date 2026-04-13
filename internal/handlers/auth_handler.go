package handlers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/kartik/taskflow/internal/dto"
	"github.com/kartik/taskflow/internal/services"
	"github.com/kartik/taskflow/internal/utils"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"body": "invalid request body"})
	}

	if req.Name == "" {
		return utils.ValidationError(c, "validation failed", map[string]string{"name": "is required"})
	}

	if req.Email == "" {
		return utils.ValidationError(c, "validation failed", map[string]string{"email": "is required"})
	}

	if req.Password == "" {
		return utils.ValidationError(c, "validation failed", map[string]string{"password": "is required"})
	}

	if len(req.Password) < 6 {
		return utils.ValidationError(c, "validation failed", map[string]string{"password": "must be at least 6 characters"})
	}

	result, err := h.authService.Register(req)
	if err != nil {
		return utils.Error(c, fiber.StatusConflict, err.Error())
	}

	return utils.Success(c, fiber.StatusCreated, "User registered successfully", result)
}

// Login godoc
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		fmt.Println("Error", err)
		return utils.ValidationError(c, "validation failed", map[string]string{"body": "invalid request body"})
	}

	if req.Email == "" {
		return utils.ValidationError(c, "validation failed", map[string]string{"email": "is required"})
	}

	if req.Password == "" {
		return utils.ValidationError(c, "validation failed", map[string]string{"password": "is required"})
	}

	result, err := h.authService.Login(req)
	if err != nil {
		return utils.Error(c, fiber.StatusUnauthorized, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Login successful", result)
}
