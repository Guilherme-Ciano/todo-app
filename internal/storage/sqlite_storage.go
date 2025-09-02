package storage

import (
	"database/sql"
	"fmt"
	"todo-app/internal/models"

	_ "modernc.org/sqlite"
)

type SQLiteStorage struct {
    db *sql.DB
}

func NewSQLiteStorage(path string) (*SQLiteStorage, error) {
    db, err := sql.Open("sqlite", path)
    if err != nil {
        return nil, fmt.Errorf("erro ao abrir banco de dados SQLite: %w", err)
    }

    createTable := `
    CREATE TABLE IF NOT EXISTS tasks (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT NOT NULL,
        description TEXT,
        priority INTEGER DEFAULT 0,
        done BOOLEAN DEFAULT FALSE,
        deleted BOOLEAN DEFAULT FALSE,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        deleted_at DATETIME
    );`

    if _, err := db.Exec(createTable); err != nil {
        db.Close()
        return nil, fmt.Errorf("erro ao criar tabela tasks: %w", err)
    }

    return &SQLiteStorage{db: db}, nil
}

func (s *SQLiteStorage) Close() error {
    if s.db != nil {
        return s.db.Close()
    }
    return nil
}

func (s *SQLiteStorage) AddTask(title, desc string, priority int) error {
    _, err := s.db.Exec(`INSERT INTO tasks (title, description, priority) VALUES (?, ?, ?)`, title, desc, priority)
    return err
}

func (s *SQLiteStorage) ListTasks(showDeleted bool) ([]models.Task, error) {
    query := `SELECT id, title, description, priority, done, deleted, created_at, deleted_at FROM tasks`
    if !showDeleted {
        query += " WHERE deleted=0"
    }

    rows, err := s.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var tasks []models.Task
    for rows.Next() {
        var t models.Task
        var deletedAt sql.NullString
        err = rows.Scan(&t.ID, &t.Title, &t.Description, &t.Priority, &t.Done, &t.Deleted, &t.CreatedAt, &deletedAt)
        if err != nil {
            return nil, err
        }
        if deletedAt.Valid {
            t.DeletedAt = &deletedAt.String
        }
        tasks = append(tasks, t)
    }
    return tasks, nil
}


func (s *SQLiteStorage) MarkDone(id int) error {
    _, err := s.db.Exec(`UPDATE tasks SET done=1 WHERE id=?`, id)
    return err
}


func (s *SQLiteStorage) SoftDelete(id int) error {
    _, err := s.db.Exec(`UPDATE tasks SET deleted=1, deleted_at=CURRENT_TIMESTAMP WHERE id=?`, id)
    return err
}

func (s *SQLiteStorage) RestoreTask(id int) error {
    _, err := s.db.Exec(`UPDATE tasks SET deleted=0, deleted_at=NULL WHERE id=?`, id)
    return err
}