package store

import (
	"github.com/yakkeita/go-rest-api/internal/model"
)

type TaskStore interface {
	GetAll() []model.Task
	GetByID(id int) (*model.Task, bool)
	Create(task model.Task) model.Task
	Update(id int, task model.Task) (*model.Task, bool)
	Delete(id int) bool
}

type inMemoryTaskStore struct {
	tasks []model.Task
}

func NewInMemoryTaskStore() TaskStore {
	return &inMemoryTaskStore{
		tasks: []model.Task{
			{ID: 1, Title: "Faire les courses", Done: false},
			{ID: 2, Title: "Lire un livre", Done: true},
		},
	}
}

func (s *inMemoryTaskStore) GetAll() []model.Task {
	return s.tasks
}

func (s *inMemoryTaskStore) GetByID(id int) (*model.Task, bool) {
	for _, t := range s.tasks {
		if t.ID == id {
			return &t, true
		}
	}
	return nil, false
}

func (s *inMemoryTaskStore) Create(task model.Task) model.Task {
	id := 1
	if len(s.tasks) > 0 {
		id = s.tasks[len(s.tasks)-1].ID + 1
	}
	task.ID = id
	s.tasks = append(s.tasks, task)
	return task
}

func (s *inMemoryTaskStore) Update(id int, task model.Task) (*model.Task, bool) {
	for i, t := range s.tasks {
		if t.ID == id {
			task.ID = id
			s.tasks[i] = task
			return &task, true
		}
	}
	return nil, false
}

func (s *inMemoryTaskStore) Delete(id int) bool {
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return true
		}
	}
	return false
}
