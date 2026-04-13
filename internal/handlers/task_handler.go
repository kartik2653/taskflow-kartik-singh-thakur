package handlers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/dto"
	"github.com/kartik/taskflow/internal/services"
	"github.com/kartik/taskflow/internal/utils"
)

type TaskHandler struct {
	taskService *services.TaskService
}

func NewTaskHandler(taskService *services.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// CreateTask godoc
// POST /api/v1/projects/:id/tasks
func (h *TaskHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	projectID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid project ID"})
	}

	var req dto.CreateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"body": "invalid request body"})
	}

	if req.Title == "" {
		return utils.ValidationError(c, "validation failed", map[string]string{"title": "is required"})
	}

	result, err := h.taskService.Create(projectID, userID, req)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusCreated, "Task created successfully", result)
}

// ListTasks godoc
// GET /api/v1/projects/:id/tasks
func (h *TaskHandler) ListByProject(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	projectID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid project ID"})
	}

	status := c.Query("status")
	assignee := c.Query("assignee")
	page := 1
	if p := c.Query("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
	}
	limit := 10
	if l := c.Query("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}

	result, err := h.taskService.ListByProject(projectID, userID, status, assignee, page, limit)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Tasks fetched", result)
}

// GetTask godoc
// GET /api/v1/tasks/:id
func (h *TaskHandler) Get(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	taskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid task ID"})
	}

	result, err := h.taskService.GetByID(taskID, userID)
	if err != nil {
		return utils.Error(c, fiber.StatusNotFound, "not found")
	}

	return utils.Success(c, fiber.StatusOK, "Task fetched", result)
}

// UpdateTask godoc
// PATCH /api/v1/tasks/:id
func (h *TaskHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	taskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid task ID"})
	}

	var req dto.UpdateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"body": "invalid request body"})
	}

	result, err := h.taskService.Update(taskID, userID, req)
	if err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Task updated successfully", result)
}

// DeleteTask godoc
// DELETE /api/v1/tasks/:id
func (h *TaskHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	taskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "validation failed", map[string]string{"id": "invalid task ID"})
	}

	if err := h.taskService.Delete(taskID, userID); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Task deleted successfully", nil)
}
