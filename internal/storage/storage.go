package storage

import "todo-app/internal/models"

type Storage interface {
    AddTask(title, desc string, priority int) error
    ListTasks(showDeleted bool) ([]models.Task, error)
    MarkDone(id int) error
    SoftDelete(id int) error
    RestoreTask(id int) error
    Close() error
}