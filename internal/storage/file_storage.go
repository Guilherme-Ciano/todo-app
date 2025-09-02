package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
	"todo-app/internal/models"
)

type FileStorage struct {
	filePath string
	mu       sync.Mutex
	nextID   int
}


func NewFileStorage(path string) (*FileStorage, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if _, err := os.Create(path); err != nil {
			return nil, fmt.Errorf("erro ao criar arquivo de fallback: %w", err)
		}
	}

	fs := &FileStorage{filePath: path, nextID: 1}
	tasks, err := fs.ListTasks(true)
	if err == nil {
		for _, t := range tasks {
			if t.ID >= fs.nextID {
				fs.nextID = t.ID + 1
			}
		}
	}
	return fs, nil
}

func (fs *FileStorage) Close() error {
	return nil
}

func (fs *FileStorage) AddTask(title, desc string, priority int) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	tasks, err := fs.readTasksFromFile()
	if err != nil {
		return err
	}

	newTask := models.Task{
		ID:          fs.nextID,
		Title:       title,
		Description: desc,
		Priority:    priority,
		Done:        false,
		Deleted:     false,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	tasks = append(tasks, newTask)
	fs.nextID++

	return fs.writeTasksToFile(tasks)
}

func (fs *FileStorage) ListTasks(showDeleted bool) ([]models.Task, error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	allTasks, err := fs.readTasksFromFile()
	if err != nil {
		return nil, err
	}

	if showDeleted {
		return allTasks, nil
	}

	var activeTasks []models.Task
	for _, t := range allTasks {
		if !t.Deleted {
			activeTasks = append(activeTasks, t)
		}
	}
	return activeTasks, nil
}

func (fs *FileStorage) MarkDone(id int) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	tasks, err := fs.readTasksFromFile()
	if err != nil {
		return err
	}

	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Done = true
			return fs.writeTasksToFile(tasks)
		}
	}

	return fmt.Errorf("tarefa com ID %d não encontrada", id)
}

func (fs *FileStorage) SoftDelete(id int) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	tasks, err := fs.readTasksFromFile()
	if err != nil {
		return err
	}

	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Deleted = true
			deletedAt := time.Now().Format(time.RFC3339)
			tasks[i].DeletedAt = &deletedAt
			return fs.writeTasksToFile(tasks)
		}
	}

	return fmt.Errorf("tarefa com ID %d não encontrada", id)
}

func (fs *FileStorage) RestoreTask(id int) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	tasks, err := fs.readTasksFromFile()
	if err != nil {
		return err
	}

	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Deleted = false
			tasks[i].DeletedAt = nil
			return fs.writeTasksToFile(tasks)
		}
	}

	return fmt.Errorf("tarefa com ID %d não encontrada", id)
}

func (fs *FileStorage) readTasksFromFile() ([]models.Task, error) {
	data, err := os.ReadFile(fs.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Task{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []models.Task{}, nil
	}
	var tasks []models.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (fs *FileStorage) writeTasksToFile(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fs.filePath, data, 0644)
}