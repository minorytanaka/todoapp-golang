package tasks_cached_repository

import (
	"context"
	"encoding/json"
	"errors"

	core_domain "github.com/minorytanaka/todoapp-golang/internal/core/domain"
	core_logger "github.com/minorytanaka/todoapp-golang/internal/core/logger"
	core_redis_pool "github.com/minorytanaka/todoapp-golang/internal/core/repository/redis/pool"
	"go.uber.org/zap"
)

func (r *CachedRepository) getTaskFromCache(
	ctx context.Context,
	id int,
) (core_domain.Task, bool) {
	log := core_logger.FromContext(ctx)

	bytes, err := r.pool.Get(ctx, taskKey(id)).Bytes()
	if err != nil {
		if !errors.Is(err, core_redis_pool.ErrNotFound) {
			log.Error("read task from cache", zap.Int("task_id", id), zap.Error(err))
		}

		return core_domain.Task{}, false
	}

	var taskModel TaskModel
	if err := json.Unmarshal(bytes, &taskModel); err != nil {
		log.Error("unmarshal task from cache", zap.Int("task_id", id), zap.Error(err))

		return core_domain.Task{}, false
	}

	log.Debug("task cache hit", zap.Int("task_id", id))

	return taskDomainFromModel(taskModel), true
}

func (r *CachedRepository) cacheTask(
	ctx context.Context,
	task core_domain.Task,
) {
	log := core_logger.FromContext(ctx)

	bytes, err := json.Marshal(taskModelFromDomain(task))
	if err != nil {
		log.Error("marshal task for cache", zap.Int("task_id", task.ID), zap.Error(err))
		return
	}

	if err := r.pool.Set(ctx, taskKey(task.ID), bytes, r.pool.TTL()).Err(); err != nil {
		log.Error("write task to cache", zap.Int("task_id", task.ID), zap.Error(err))
	}
}

func (r *CachedRepository) getTasksFromCache(
	ctx context.Context,
	userID *int,
	limit int,
	offset int,
) ([]core_domain.Task, bool) {
	log := core_logger.FromContext(ctx)

	key := tasksListKey(userID)
	field := tasksListField(limit, offset)

	bytes, err := r.pool.HGet(ctx, key, field).Bytes()
	if err != nil {
		if !errors.Is(err, core_redis_pool.ErrNotFound) {
			log.Error("read tasks from cache", zap.String("key", key), zap.Error(err))
		}

		return nil, false
	}

	var taskModels []TaskModel
	if err := json.Unmarshal(bytes, &taskModels); err != nil {
		log.Error("unmarshal tasks from cache", zap.String("key", key), zap.Error(err))

		return nil, false
	}

	log.Debug("tasks cache hit", zap.String("key", key), zap.String("field", field))

	return taskDomainsFromModels(taskModels), true
}

func (r *CachedRepository) cacheTasks(
	ctx context.Context,
	userID *int,
	limit int,
	offset int,
	tasks []core_domain.Task,
) {
	log := core_logger.FromContext(ctx)

	key := tasksListKey(userID)
	field := tasksListField(limit, offset)

	bytes, err := json.Marshal(taskModelsFromDomains(tasks))
	if err != nil {
		log.Error("marshal tasks for cache", zap.String("key", key), zap.Error(err))
		return
	}

	if err := r.pool.HSet(ctx, key, field, bytes).Err(); err != nil {
		log.Error("write tasks to cache", zap.String("key", key), zap.Error(err))
		return
	}

	if err := r.pool.Expire(ctx, key, r.pool.TTL()).Err(); err != nil {
		log.Error("set ttl for tasks cache", zap.String("key", key), zap.Error(err))
	}
}

func (r *CachedRepository) invalidateTasks(
	ctx context.Context,
	authorUserID int,
	taskID *int,
) {
	keys := []string{tasksListKey(nil), tasksListKey(&authorUserID)}
	if taskID != nil {
		keys = append(keys, taskKey(*taskID))
	}

	if err := r.pool.Del(ctx, keys...).Err(); err != nil {
		core_logger.FromContext(ctx).Error(
			"invalidate tasks cache",
			zap.Strings("keys", keys),
			zap.Error(err),
		)
	}
}
