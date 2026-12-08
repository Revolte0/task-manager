package repository

import "github.com/Revolte0/task-manager/internal/model"

type TaskRepository interface {
	Save(task model.Task) error
	GetByID(id int) (model.Task, error)
	Update(task model.Task) error
}
