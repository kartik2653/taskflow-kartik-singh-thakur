package dto

type ProjectStatsResponse struct {
	TotalTasks      int64            `json:"total_tasks"`
	TasksByStatus   map[string]int64 `json:"tasks_by_status"`
	TasksByAssignee map[string]int64 `json:"tasks_by_assignee"`
}
