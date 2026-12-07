package tasks_service

import (
	"context"
	"fmt"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
)

func (s *TasksService) GetTask(
	ctx context.Context,
	id int,
) (core_domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, id)
	if err != nil {
		return core_domain.Task{}, fmt.Errorf("get task from repository: %w", err)
	}

	return task, nil
}
