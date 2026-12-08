package repository

import (
	"errors"
	"sync"

	"github.com/Revolte0/task-manager/internal/model"
)

type MemoryRepo struct {
	mp map[int]model.Task
	s  sync.RWMutex
}

func NewMemoryRepo() *MemoryRepo {
	m := &MemoryRepo{
		mp: make(map[int]model.Task),
	}
	return m
}

func (m *MemoryRepo) Save(task model.Task) error {
	m.s.Lock()
	defer m.s.Unlock()
	m.mp[task.ID] = task
	return nil
}

func (m *MemoryRepo) GetByID(id int) (model.Task, error) {
	m.s.RLock()
	defer m.s.RUnlock()
	val, ok := m.mp[id]
	if ok == false {
		return model.Task{}, errors.New("task not found")
	} else {
		return val, nil
	}
}

func (m *MemoryRepo) Update(task model.Task) error {
	m.s.Lock()
	defer m.s.Unlock()
	m.mp[task.ID] = task
	return nil
}
