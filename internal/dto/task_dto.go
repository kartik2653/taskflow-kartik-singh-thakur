package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/models"
)

type CreateTaskRequest struct {
	Title       string              `json:"title" validate:"required"`
	Description string              `json:"description"`
	Priority    models.TaskPriority `json:"priority"`
	AssigneeID  *uuid.UUID          `json:"assignee_id"`
	DueDate     *time.Time          `json:"due_date"`
}

type UpdateTaskRequest struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Status      models.TaskStatus   `json:"status"`
	Priority    models.TaskPriority `json:"priority"`
	AssigneeID  *uuid.UUID          `json:"assignee_id"`
	DueDate     *time.Time          `json:"due_date"`
}

type UpdateTaskStatusRequest struct {
	Status models.TaskStatus `json:"status" validate:"required"`
}

type AssignTaskRequest struct {
	AssigneeID *uuid.UUID `json:"assignee_id"`
}

type TaskResponse struct {
	ID          uuid.UUID           `json:"id"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Status      models.TaskStatus   `json:"status"`
	Priority    models.TaskPriority `json:"priority"`
	ProjectID   uuid.UUID           `json:"project_id"`
	AssigneeID  *uuid.UUID          `json:"assignee_id"`
	Assignee    *UserResponse       `json:"assignee,omitempty"`
	CreatorID   uuid.UUID           `json:"creator_id"`
	Creator     *UserResponse       `json:"creator,omitempty"`
	DueDate     *time.Time          `json:"due_date"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}
