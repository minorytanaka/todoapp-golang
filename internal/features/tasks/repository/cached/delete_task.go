package tasks_cached_repository

import (
	"context"
)

func (r *CachedRepository) DeleteTask(
	ctx context.Context,
	id int,
) error {
	task, ok := r.getTaskFromCache(ctx, id)
	if !ok {
		var err error

		task, err = r.mainRepository.GetTask(ctx, id)
		if err != nil {
			return err
		}
	}

	if err := r.mainRepository.DeleteTask(ctx, id); err != nil {
		return err
	}

	r.invalidateTasks(ctx, task.AuthorUserID, &id)

	return nil
}
