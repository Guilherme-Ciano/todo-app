package cmd

import (
	"errors"
	"fmt"
	"time"
	"todo-app/internal/models"
	"todo-app/internal/services"
	"todo-app/internal/storage"

	"github.com/spf13/cobra"
)

var (
    title    string
    description string
    priority int
)

func NewAddCmd(s storage.Storage) *cobra.Command {
    cmd := &cobra.Command{
        Use:   "add",
        Short: "Adiciona uma nova tarefa",
        RunE: func(cmd *cobra.Command, args []string) error {
            svc := services.NewTaskService(s)

            task, err := buildTask(title, priority)
            if err != nil {
                return fmt.Errorf("construção da tarefa falhou: %w", err)
            }

            if err := svc.AddTask(task.Title, "", task.Priority); err != nil {
                return fmt.Errorf("erro ao salvar tarefa: %w", err)
            }

            cmd.Printf("✅ Tarefa adicionada: %s (expira em %s, prioridade %d)\n",
                task.Title, task.Description, task.Priority)
            return nil
        },
    }

    cmd.Flags().StringVar(&title, "title", "", "Título da tarefa (obrigatório)")
    cmd.Flags().IntVar(&priority, "p", 0, "Prioridade da tarefa (0 a 5)")

    _ = cmd.MarkFlagRequired("title")

    return cmd
}

var ErrInvalidPriority = errors.New("prioridade deve estar entre 0 e 5")

func buildTask(title string, priority int) (models.Task, error) {
    currentTime := time.Now()

    if title == "" {
        return models.Task{}, errors.New("title não pode ser vazio")
    }

    if priority < 0 || priority > 5 {
        return models.Task{}, ErrInvalidPriority
    }

    return models.Task{
        Title:       title,
        Priority:    priority,
        Description: description,
        Done:        false,
        Deleted:     false,
        CreatedAt:   currentTime.Format(time.RFC3339),
    }, nil
}