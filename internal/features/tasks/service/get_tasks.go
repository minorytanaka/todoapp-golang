package tasks_service

import (
	"context"
	"fmt"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
	core_errors "github.com/minorytanaka/todoapp-golang/internal/core/errors"
)

func (s *TasksService) GetTasks(
	ctx context.Context,
	userID *int,
	limit *int,
	offset *int,
) ([]core_domain.Task, error) {
	const (
		defaultLimit  = 20
		maxLimit      = 50
		defaultOffset = 0
		maxOffset     = 10_000
	)

	l := defaultLimit
	if limit != nil {
		l = *limit
	}
	if l < 1 || l > maxLimit {
		return nil, fmt.Errorf(
			"limit must be between 1 and %d: %w",
			maxLimit,
			core_errors.ErrInvalidArgument,
		)
	}

	o := defaultOffset
	if offset != nil {
		o = *offset
	}
	if o < 0 || o > maxOffset {
		return nil, fmt.Errorf(
			"offset must be between 0 and %d: %w",
			maxOffset,
			core_errors.ErrInvalidArgument,
		)
	}

	tasks, err := s.tasksRepository.GetTasks(ctx, userID, l, o)
	if err != nil {
		return nil, fmt.Errorf("get tasks from repository: %w", err)
	}

	return tasks, nil
}
