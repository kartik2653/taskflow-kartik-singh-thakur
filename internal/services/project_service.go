package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/dto"
	"github.com/kartik/taskflow/internal/models"
	"github.com/kartik/taskflow/internal/repository"
	"gorm.io/gorm"
)

type ProjectService struct {
	projectRepo *repository.ProjectRepository
	taskRepo    *repository.TaskRepository
}

func NewProjectService(projectRepo *repository.ProjectRepository, taskRepo *repository.TaskRepository) *ProjectService {
	return &ProjectService{
		projectRepo: projectRepo,
		taskRepo:    taskRepo,
	}
}

func (s *ProjectService) Create(ownerID uuid.UUID, req dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	project := &models.Project{
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     ownerID,
	}

	if err := s.projectRepo.Create(project); err != nil {
		return nil, errors.New("failed to create project")
	}

	return &dto.ProjectResponse{
		ID:          project.ID,
		Name:        project.Name,
		Description: project.Description,
		OwnerID:     project.OwnerID,
		CreatedAt:   project.CreatedAt,
	}, nil
}

func (s *ProjectService) GetByID(id uuid.UUID, userID uuid.UUID) (*dto.ProjectResponse, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, errors.New("failed to fetch project")
	}

	if project.OwnerID != userID {
		return nil, errors.New("you don't have access to this project")
	}

	var tasks []dto.TaskResponse
	for _, t := range project.Tasks {
		tasks = append(tasks, *s.buildTaskResponse(&t))
	}

	return &dto.ProjectResponse{
		ID:          project.ID,
		Name:        project.Name,
		Description: project.Description,
		OwnerID:     project.OwnerID,
		Owner: dto.UserResponse{
			ID:    project.Owner.ID,
			Name:  project.Owner.Name,
			Email: project.Owner.Email,
		},
		Tasks:     tasks,
		CreatedAt: project.CreatedAt,
	}, nil
}

func (s *ProjectService) buildTaskResponse(t *models.Task) *dto.TaskResponse {
	resp := &dto.TaskResponse{
		ID:          t.ID,
		ProjectID:   t.ProjectID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		Priority:    t.Priority,
		AssigneeID:  t.AssigneeID,
		CreatorID:   t.CreatorID,
		DueDate:     t.DueDate,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}

	if t.Assignee.ID != uuid.Nil {
		resp.Assignee = &dto.UserResponse{
			ID:    t.Assignee.ID,
			Name:  t.Assignee.Name,
			Email: t.Assignee.Email,
		}
	}

	if t.Creator.ID != uuid.Nil {
		resp.Creator = &dto.UserResponse{
			ID:    t.Creator.ID,
			Name:  t.Creator.Name,
			Email: t.Creator.Email,
		}
	}

	return resp
}

func (s *ProjectService) ListByUser(userID uuid.UUID, page, limit int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	total, err := s.projectRepo.CountByUser(userID)
	if err != nil {
		return nil, errors.New("failed to count projects")
	}

	projects, err := s.projectRepo.FindAllByUser(userID, limit, offset)
	if err != nil {
		return nil, errors.New("failed to fetch projects")
	}

	var data []dto.ProjectResponse
	for _, p := range projects {
		data = append(data, dto.ProjectResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			OwnerID:     p.OwnerID,
			Owner: dto.UserResponse{
				ID:    p.Owner.ID,
				Name:  p.Owner.Name,
				Email: p.Owner.Email,
			},
			CreatedAt: p.CreatedAt,
		})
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

func (s *ProjectService) GetStats(id uuid.UUID, userID uuid.UUID) (*dto.ProjectStatsResponse, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, errors.New("failed to fetch project")
	}

	if project.OwnerID != userID {
		return nil, errors.New("you don't have access to this project")
	}

	total, byStatus, byAssignee, err := s.taskRepo.GetStatsByProjectID(id)
	if err != nil {
		return nil, errors.New("failed to fetch stats")
	}

	return &dto.ProjectStatsResponse{
		TotalTasks:      total,
		TasksByStatus:   byStatus,
		TasksByAssignee: byAssignee,
	}, nil
}

func (s *ProjectService) Update(id uuid.UUID, userID uuid.UUID, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, errors.New("failed to fetch project")
	}

	if project.OwnerID != userID {
		return nil, errors.New("you don't have permission to update this project")
	}

	if req.Name != "" {
		project.Name = req.Name
	}
	if req.Description != "" {
		project.Description = req.Description
	}

	if err := s.projectRepo.Update(project); err != nil {
		return nil, errors.New("failed to update project")
	}

	return &dto.ProjectResponse{
		ID:          project.ID,
		Name:        project.Name,
		Description: project.Description,
		OwnerID:     project.OwnerID,
		CreatedAt:   project.CreatedAt,
	}, nil
}

func (s *ProjectService) Delete(id uuid.UUID, userID uuid.UUID) error {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("project not found")
		}
		return errors.New("failed to fetch project")
	}

	if project.OwnerID != userID {
		return errors.New("you don't have permission to delete this project")
	}

	return s.projectRepo.Delete(id)
}
