package services

import (
	"errors"
	"todo-app/internal/models"
	"todo-app/internal/storage"
)

type TaskService struct {
	Storage storage.Storage
}

func NewTaskService(s storage.Storage) *TaskService {
	return &TaskService{Storage: s}
}

func (s *TaskService) AddTask(title, desc string, priority int) error {
	if title == "" {
		return errors.New("título não pode estar vazio")
	}
	if priority < 0 || priority > 5 {
		return errors.New("prioridade deve estar entre 0 e 5")
	}

	return s.Storage.AddTask(title, desc, priority)
}

func (s *TaskService) ListTasks(showDeleted bool) ([]models.Task, error) {
	return s.Storage.ListTasks(showDeleted)
}

func (s *TaskService) MarkDone(id int) error {
	return s.Storage.MarkDone(id)
}

func (s *TaskService) DeleteTask(id int) error {
	return s.Storage.SoftDelete(id)
}

func (s *TaskService) RestoreTask(id int) error {
	return s.Storage.RestoreTask(id)
}