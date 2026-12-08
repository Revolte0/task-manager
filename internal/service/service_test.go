package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Revolte0/task-manager/internal/model"
)

type MockRepo struct {
	tasks map[int]model.Task
	err   error
}

func MockRepoNew() *MockRepo {
	t := &MockRepo{
		tasks: make(map[int]model.Task),
	}
	return t
}

func (t *MockRepo) Save(task model.Task) error {
	if t.err != nil {
		return t.err
	}
	t.tasks[task.ID] = task
	return nil
}

func (t *MockRepo) Update(task model.Task) error {
	if t.err != nil {
		return t.err
	}
	t.tasks[task.ID] = task
	return nil
}

func (t *MockRepo) GetByID(id int) (model.Task, error) {
	if t.err != nil {
		return model.Task{}, t.err
	}
	task, ok := t.tasks[id]
	if !ok {
		return model.Task{}, errors.New("task not found")
	}
	return task, nil
}

func TestCompleteTask_Success(t *testing.T) {
	repo := MockRepoNew()

	repo.tasks[1] = model.Task{ID: 1, Title: "Test Task", Completed: false}

	svc := NewTaskService(repo)

	err := svc.CompleteTask(context.Background(), 1)
	if err != nil {
		t.Fatalf("ожидали nil, получили %v", err)
	}

	updateTask := repo.tasks[1]
	if !updateTask.Completed {
		t.Errorf("Ожидали, что задача будет завершена, но Completed = false")
	}

}

func TestCompleteTask_AlreadyCompleted(t *testing.T) {
	repo2 := MockRepoNew()

	repo2.tasks[1] = model.Task{ID: 1, Title: "Bad Test Task", Completed: true}

	svc2 := NewTaskService(repo2)

	err := svc2.CompleteTask(context.Background(), 1)
	if err == nil {
		t.Fatalf("ждали ошибку, но не получили")
	}

}

func TestCompleteTask_RepositoryError(t *testing.T) {
	repo3 := MockRepoNew()

	repo3.err = errors.New("connection refused")

	svc3 := NewTaskService(repo3)
	err := svc3.CompleteTask(context.Background(), 1)
	if err == nil {
		t.Fatalf("ожидали ошибку, но ее нету")
	}
}
