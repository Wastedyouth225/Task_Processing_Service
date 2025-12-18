package service

import (
	"context"
	"sync"
	"time"

	"github.com/Wastedyouth225/Task_Processing_Service/internal/model"
	"github.com/Wastedyouth225/Task_Processing_Service/internal/queue"
	"github.com/google/uuid"
)

type TaskService struct {
	taskQueue chan model.Task
	wg        sync.WaitGroup
}

func NewTaskService() *TaskService {
	return &TaskService{
		taskQueue: make(chan model.Task, 100),
	}
}

func (s *TaskService) CreateTask(taskType, payload string) model.Task {
	now := time.Now()
	task := model.Task{
		ID:        uuid.NewString(),
		Type:      taskType,
		Payload:   payload,
		Status:    model.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.taskQueue <- task
	return task
}

func (s *TaskService) StartWorkers(ctx context.Context, n int) {
	for i := 0; i < n; i++ {
		s.wg.Add(1)
		go queue.Worker(ctx, s.taskQueue, &s.wg, i)
	}
}

func (s *TaskService) Stop() {
	close(s.taskQueue)
	s.wg.Wait()
}
