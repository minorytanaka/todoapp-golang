package tasks_cached_repository

import (
	"fmt"

	core_redis_pool "github.com/minorytanaka/todoapp-golang/internal/core/repository/redis/pool"
	tasks_service "github.com/minorytanaka/todoapp-golang/internal/features/tasks/service"
)

type CachedRepository struct {
	pool           core_redis_pool.Pool
	mainRepository tasks_service.TasksRepository
}

var _ tasks_service.TasksRepository = (*CachedRepository)(nil)

func NewCachedRepository(
	pool core_redis_pool.Pool,
	mainRepository tasks_service.TasksRepository,
) *CachedRepository {
	return &CachedRepository{
		pool:           pool,
		mainRepository: mainRepository,
	}
}

func taskKey(id int) string {
	return fmt.Sprintf("task:%d", id)
}

func tasksListKey(userID *int) string {
	if userID == nil {
		return "tasks:all"
	}

	return fmt.Sprintf("tasks:%d", *userID)
}

func tasksListField(limit int, offset int) string {
	return fmt.Sprintf("%d:%d", limit, offset)
}
