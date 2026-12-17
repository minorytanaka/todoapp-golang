package tasks_cached_repository

import (
	"context"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
)

func (r *CachedRepository) GetTasks(
	ctx context.Context,
	userID *int,
	limit int,
	offset int,
) ([]core_domain.Task, error) {
	if tasks, ok := r.getTasksFromCache(ctx, userID, limit, offset); ok {
		return tasks, nil
	}

	tasks, err := r.mainRepository.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	r.cacheTasks(ctx, userID, limit, offset, tasks)

	return tasks, nil
}
