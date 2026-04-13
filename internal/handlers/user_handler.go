package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/dto"
	"github.com/kartik/taskflow/internal/services"
	"github.com/kartik/taskflow/internal/utils"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetProfile godoc
// GET /api/v1/users/me
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	result, err := h.userService.GetProfile(userID)
	if err != nil {
		return utils.Error(c, fiber.StatusNotFound, "not found")
	}

	return utils.Success(c, fiber.StatusOK, "User profile fetched", result)
}

// UpdateProfile godoc
// PUT /api/v1/users/me
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var req dto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"body": "invalid request body"})
	}

	result, err := h.userService.UpdateProfile(userID, req)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Profile updated successfully", result)
}
