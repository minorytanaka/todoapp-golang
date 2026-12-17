package tasks_cached_repository

import (
	"time"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
)

type TaskModel struct {
	ID           int        `json:"id"`
	Version      int        `json:"version"`
	Title        string     `json:"title"`
	Description  *string    `json:"description"`
	Completed    bool       `json:"completed"`
	CompletedAt  *time.Time `json:"completed_at"`
	CreatedAt    time.Time  `json:"created_at"`
	AuthorUserID int        `json:"author_user_id"`
}

func taskModelFromDomain(task core_domain.Task) TaskModel {
	return TaskModel{
		ID:           task.ID,
		Version:      task.Version,
		Title:        task.Title,
		Description:  task.Description,
		Completed:    task.Completed,
		CompletedAt:  task.CompletedAt,
		CreatedAt:    task.CreatedAt,
		AuthorUserID: task.AuthorUserID,
	}
}

func taskModelsFromDomains(tasks []core_domain.Task) []TaskModel {
	models := make([]TaskModel, len(tasks))

	for i, task := range tasks {
		models[i] = taskModelFromDomain(task)
	}

	return models
}

func taskDomainFromModel(taskModel TaskModel) core_domain.Task {
	return core_domain.NewTask(
		taskModel.ID,
		taskModel.Version,
		taskModel.Title,
		taskModel.Description,
		taskModel.Completed,
		taskModel.CompletedAt,
		taskModel.CreatedAt,
		taskModel.AuthorUserID,
	)
}

func taskDomainsFromModels(taskModels []TaskModel) []core_domain.Task {
	domains := make([]core_domain.Task, len(taskModels))

	for i, model := range taskModels {
		domains[i] = taskDomainFromModel(model)
	}

	return domains
}
