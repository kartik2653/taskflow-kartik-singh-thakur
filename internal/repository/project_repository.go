package repository

import (
	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/models"
	"gorm.io/gorm"
)

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(project *models.Project) error {
	return r.db.Create(project).Error
}

func (r *ProjectRepository) FindByID(id uuid.UUID) (*models.Project, error) {
	var project models.Project
	err := r.db.Preload("Owner").
		Preload("Tasks").
		Preload("Tasks.Assignee").
		Preload("Tasks.Creator").
		Where("id = ?", id).First(&project).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepository) FindAllByUser(userID uuid.UUID, limit, offset int) ([]models.Project, error) {
	var projects []models.Project
	err := r.db.Preload("Owner").
		Where("owner_id = ?", userID).
		Or("id IN (?)", r.db.Table("tasks").Select("project_id").Where("assignee_id = ?", userID)).
		Limit(limit).Offset(offset).
		Order("created_at DESC").Find(&projects).Error
	return projects, err
}

func (r *ProjectRepository) CountByUser(userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Project{}).
		Where("owner_id = ?", userID).
		Or("id IN (?)", r.db.Table("tasks").Select("project_id").Where("assignee_id = ?", userID)).
		Count(&count).Error
	return count, err
}

func (r *ProjectRepository) Update(project *models.Project) error {
	return r.db.Save(project).Error
}

func (r *ProjectRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Project{}, "id = ?", id).Error
}
