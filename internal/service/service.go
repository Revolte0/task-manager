package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Revolte0/task-manager/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	t := &TaskService{
		repo: repo,
	}
	return t
}

func (t *TaskService) CompleteTask(ctx context.Context, id int) error {
	res, err := t.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("error task: %v", err)
	}
	if res.Completed == true {
		return errors.New("task already completed")
	}
	res.Completed = true
	return t.repo.Update(res)
}
