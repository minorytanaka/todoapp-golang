package tasks_cached_repository

import (
	"context"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
)

func (r *CachedRepository) CreateTask(
	ctx context.Context,
	task core_domain.Task,
) (core_domain.Task, error) {
	createdTask, err := r.mainRepository.CreateTask(ctx, task)
	if err != nil {
		return core_domain.Task{}, err
	}

	r.cacheTask(ctx, createdTask)
	r.invalidateTasks(ctx, createdTask.AuthorUserID, nil)

	return createdTask, nil
}
