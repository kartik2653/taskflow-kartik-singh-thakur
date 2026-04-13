package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/dto"
	"github.com/kartik/taskflow/internal/models"
	"github.com/kartik/taskflow/internal/repository"
	"gorm.io/gorm"
)

type TaskService struct {
	taskRepo    *repository.TaskRepository
	projectRepo *repository.ProjectRepository
}

func NewTaskService(taskRepo *repository.TaskRepository, projectRepo *repository.ProjectRepository) *TaskService {
	return &TaskService{
		taskRepo:    taskRepo,
		projectRepo: projectRepo,
	}
}

func (s *TaskService) Create(projectID uuid.UUID, userID uuid.UUID, req dto.CreateTaskRequest) (*dto.TaskResponse, error) {
	// Verify project exists and user has access
	project, err := s.projectRepo.FindByID(projectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, errors.New("failed to fetch project")
	}

	if project.OwnerID != userID {
		return nil, errors.New("you don't have access to this project")
	}

	priority := req.Priority
	if priority == "" {
		priority = models.TaskPriorityMedium
	}

	task := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      models.TaskStatusTodo,
		Priority:    priority,
		ProjectID:   projectID,
		AssigneeID:  req.AssigneeID,
		CreatorID:   userID,
		DueDate:     req.DueDate,
	}

	if err := s.taskRepo.Create(task); err != nil {
		return nil, errors.New("failed to create task")
	}

	return s.buildTaskResponse(task), nil
}

func (s *TaskService) GetByID(taskID uuid.UUID, userID uuid.UUID) (*dto.TaskResponse, error) {
	task, err := s.taskRepo.FindByID(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("task not found")
		}
		return nil, errors.New("failed to fetch task")
	}

	// Verify access through project ownership
	project, err := s.projectRepo.FindByID(task.ProjectID)
	if err != nil {
		return nil, errors.New("failed to verify access")
	}
	if project.OwnerID != userID {
		return nil, errors.New("you don't have access to this task")
	}

	return s.buildTaskResponse(task), nil
}

func (s *TaskService) ListByProject(projectID uuid.UUID, userID uuid.UUID, status string, assigneeID string, page, limit int) (*dto.PaginatedResponse, error) {
	// Verify project access
	project, err := s.projectRepo.FindByID(projectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, errors.New("failed to fetch project")
	}

	if project.OwnerID != userID {
		return nil, errors.New("you don't have access to this project")
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	total, err := s.taskRepo.CountByProjectID(projectID, status, assigneeID)
	if err != nil {
		return nil, errors.New("failed to count tasks")
	}

	tasks, err := s.taskRepo.FindByProjectID(projectID, status, assigneeID, limit, offset)
	if err != nil {
		return nil, errors.New("failed to fetch tasks")
	}

	var data []dto.TaskResponse
	for _, t := range tasks {
		data = append(data, *s.buildTaskResponse(&t))
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return &dto.PaginatedResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *TaskService) Update(taskID uuid.UUID, userID uuid.UUID, req dto.UpdateTaskRequest) (*dto.TaskResponse, error) {
	task, err := s.taskRepo.FindByID(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("task not found")
		}
		return nil, errors.New("failed to fetch task")
	}

	// Verify access
	project, err := s.projectRepo.FindByID(task.ProjectID)
	if err != nil {
		return nil, errors.New("failed to verify access")
	}
	if project.OwnerID != userID && (task.AssigneeID == nil || *task.AssigneeID != userID) {
		return nil, errors.New("you don't have permission to update this task")
	}

	if req.Title != "" {
		task.Title = req.Title
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	if req.Status != "" {
		task.Status = req.Status
	}
	if req.Priority != "" {
		task.Priority = req.Priority
	}
	if req.AssigneeID != nil {
		task.AssigneeID = req.AssigneeID
	}
	if req.DueDate != nil {
		task.DueDate = req.DueDate
	}

	if err := s.taskRepo.Update(task); err != nil {
		return nil, errors.New("failed to update task")
	}

	return s.buildTaskResponse(task), nil
}

func (s *TaskService) Delete(taskID uuid.UUID, userID uuid.UUID) error {
	task, err := s.taskRepo.FindByID(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("task not found")
		}
		return errors.New("failed to fetch task")
	}

	project, err := s.projectRepo.FindByID(task.ProjectID)
	if err != nil {
		return errors.New("failed to verify access")
	}
	if project.OwnerID != userID && task.CreatorID != userID {
		return errors.New("you don't have permission to delete this task")
	}

	return s.taskRepo.Delete(taskID)
}

func (s *TaskService) UpdateStatus(taskID uuid.UUID, userID uuid.UUID, req dto.UpdateTaskStatusRequest) (*dto.TaskResponse, error) {
	task, err := s.taskRepo.FindByID(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("task not found")
		}
		return nil, errors.New("failed to fetch task")
	}

	project, err := s.projectRepo.FindByID(task.ProjectID)
	if err != nil {
		return nil, errors.New("failed to verify access")
	}
	if project.OwnerID != userID {
		return nil, errors.New("you don't have permission to update this task")
	}

	task.Status = req.Status
	if err := s.taskRepo.Update(task); err != nil {
		return nil, errors.New("failed to update task status")
	}

	return s.buildTaskResponse(task), nil
}

func (s *TaskService) AssignTask(taskID uuid.UUID, userID uuid.UUID, req dto.AssignTaskRequest) (*dto.TaskResponse, error) {
	task, err := s.taskRepo.FindByID(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("task not found")
		}
		return nil, errors.New("failed to fetch task")
	}

	project, err := s.projectRepo.FindByID(task.ProjectID)
	if err != nil {
		return nil, errors.New("failed to verify access")
	}
	if project.OwnerID != userID {
		return nil, errors.New("you don't have permission to assign this task")
	}

	task.AssigneeID = req.AssigneeID
	if err := s.taskRepo.Update(task); err != nil {
		return nil, errors.New("failed to assign task")
	}

	// Re-fetch to get updated assignee preload
	task, _ = s.taskRepo.FindByID(taskID)

	return s.buildTaskResponse(task), nil
}

func (s *TaskService) buildTaskResponse(task *models.Task) *dto.TaskResponse {
	resp := &dto.TaskResponse{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Priority:    task.Priority,
		ProjectID:   task.ProjectID,
		AssigneeID:  task.AssigneeID,
		DueDate:     task.DueDate,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if task.Assignee != nil {
		resp.Assignee = &dto.UserResponse{
			ID:    task.Assignee.ID,
			Name:  task.Assignee.Name,
			Email: task.Assignee.Email,
		}
	}

	if task.Creator.ID != uuid.Nil {
		resp.Creator = &dto.UserResponse{
			ID:    task.Creator.ID,
			Name:  task.Creator.Name,
			Email: task.Creator.Email,
		}
	}

	return resp
}
