package handlers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/dto"
	"github.com/kartik/taskflow/internal/services"
	"github.com/kartik/taskflow/internal/utils"
)

type ProjectHandler struct {
	projectService *services.ProjectService
}

func NewProjectHandler(projectService *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{projectService: projectService}
}

// CreateProject godoc
// POST /api/v1/projects
func (h *ProjectHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var req dto.CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"body": "invalid request body"})
	}

	if req.Name == "" {
		return utils.ValidationError(c, "validation failed", map[string]string{"name": "is required"})
	}

	result, err := h.projectService.Create(userID, req)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, fiber.StatusCreated, "Project created successfully", result)
}

// ListProjects godoc
// GET /api/v1/projects
func (h *ProjectHandler) List(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	page := 1
	if p := c.Query("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
	}
	limit := 10
	if l := c.Query("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}

	result, err := h.projectService.ListByUser(userID, page, limit)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Projects fetched", result)
}

// GetProjectStats godoc
// GET /api/v1/projects/:id/stats
func (h *ProjectHandler) GetStats(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid project ID"})
	}

	result, err := h.projectService.GetStats(id, userID)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Project statistics fetched", result)
}

// GetProject godoc
// GET /api/v1/projects/:id
func (h *ProjectHandler) Get(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	projectID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid project ID"})
	}

	result, err := h.projectService.GetByID(projectID, userID)
	if err != nil {
		return utils.Error(c, fiber.StatusNotFound, "not found")
	}

	return utils.Success(c, fiber.StatusOK, "Project fetched", result)
}

// UpdateProject godoc
// PUT /api/v1/projects/:id
func (h *ProjectHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	projectID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid project ID"})
	}

	var req dto.UpdateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"body": "invalid request body"})
	}

	result, err := h.projectService.Update(projectID, userID, req)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Project updated successfully", result)
}

// DeleteProject godoc
// DELETE /api/v1/projects/:id
func (h *ProjectHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	projectID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid project ID"})
	}

	if err := h.projectService.Delete(projectID, userID); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Project deleted successfully", nil)
}
