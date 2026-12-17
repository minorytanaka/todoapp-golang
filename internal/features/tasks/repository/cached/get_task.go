package tasks_cached_repository

import (
	"context"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
)

func (r *CachedRepository) GetTask(
	ctx context.Context,
	id int,
) (core_domain.Task, error) {
	if task, ok := r.getTaskFromCache(ctx, id); ok {
		return task, nil
	}

	task, err := r.mainRepository.GetTask(ctx, id)
	if err != nil {
		return core_domain.Task{}, err
	}

	r.cacheTask(ctx, task)

	return task, nil
}
