package statistics_postgres_repository

import (
	"time"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
)

type TaskModel struct {
	ID           int
	Version      int
	Title        string
	Description  *string
	Completed    bool
	CompletedAt  *time.Time
	CreatedAt    time.Time
	AuthorUserID int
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

func taskDomainsFromModels(tasksModels []TaskModel) []core_domain.Task {
	domains := make([]core_domain.Task, len(tasksModels))

	for i, model := range tasksModels {
		domains[i] = taskDomainFromModel(model)
	}

	return domains
}
