package tasks_cached_repository

import (
	"context"
	"errors"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
	core_errors "github.com/minorytanaka/todoapp-golang/internal/core/errors"
)

func (r *CachedRepository) PatchTask(
	ctx context.Context,
	id int,
	task core_domain.Task,
) (core_domain.Task, error) {
	patchedTask, err := r.mainRepository.PatchTask(ctx, id, task)
	if err != nil {
		if errors.Is(err, core_errors.ErrConflict) {
			r.invalidateTasks(ctx, task.AuthorUserID, &id)
		}

		return core_domain.Task{}, err
	}

	r.cacheTask(ctx, patchedTask)
	r.invalidateTasks(ctx, patchedTask.AuthorUserID, nil)

	return patchedTask, nil
}
