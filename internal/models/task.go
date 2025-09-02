package models

type Task struct {
	ID          int
	Title       string
	Description string
	Priority    int
	Done        bool
	Deleted     bool
	CreatedAt   string
	DeletedAt   *string
}
