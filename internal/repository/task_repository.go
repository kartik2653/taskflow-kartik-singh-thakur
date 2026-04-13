package repository

import (
	"github.com/google/uuid"
	"github.com/kartik/taskflow/internal/models"
	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) FindByID(id uuid.UUID) (*models.Task, error) {
	var task models.Task
	err := r.db.Preload("Assignee").Preload("Creator").Where("id = ?", id).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) FindByProjectID(projectID uuid.UUID, status string, assigneeID string, limit, offset int) ([]models.Task, error) {
	var tasks []models.Task
	query := r.db.Preload("Assignee").Preload("Creator").Where("project_id = ?", projectID)

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if assigneeID != "" {
		query = query.Where("assignee_id = ?", assigneeID)
	}

	err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) CountByProjectID(projectID uuid.UUID, status string, assigneeID string) (int64, error) {
	var count int64
	query := r.db.Model(&models.Task{}).Where("project_id = ?", projectID)

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if assigneeID != "" {
		query = query.Where("assignee_id = ?", assigneeID)
	}

	err := query.Count(&count).Error
	return count, err
}

func (r *TaskRepository) GetStatsByProjectID(projectID uuid.UUID) (total int64, byStatus map[string]int64, byAssignee map[string]int64, err error) {
	byStatus = make(map[string]int64)
	byAssignee = make(map[string]int64)

	// Total tasks
	err = r.db.Model(&models.Task{}).Where("project_id = ?", projectID).Count(&total).Error
	if err != nil {
		return
	}

	// Group by status
	rows, err := r.db.Model(&models.Task{}).
		Select("status, count(*) as count").
		Where("project_id = ?", projectID).
		Group("status").Rows()
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var status string
			var count int64
			rows.Scan(&status, &count)
			byStatus[status] = count
		}
	}

	// Group by assignee
	// Joining with users to get names might be better, but for now we'll use IDs/Names if available or just IDs
	rows, err = r.db.Model(&models.Task{}).
		Select("users.name, count(*) as count").
		Joins("left join users on users.id = tasks.assignee_id").
		Where("project_id = ?", projectID).
		Group("users.name").Rows()
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var name *string
			var count int64
			rows.Scan(&name, &count)
			displayName := "Unassigned"
			if name != nil {
				displayName = *name
			}
			byAssignee[displayName] = count
		}
	}

	return
}

func (r *TaskRepository) FindByAssigneeID(assigneeID uuid.UUID) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Preload("Assignee").Where("assignee_id = ?", assigneeID).Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *TaskRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Task{}, "id = ?", id).Error
}
