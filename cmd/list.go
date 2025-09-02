package cmd

import (
	"fmt"
	"os"
	"todo-app/internal/models"
	"todo-app/internal/services"
	"todo-app/internal/storage"

	"github.com/jedib0t/go-pretty/table"
	"github.com/spf13/cobra"
)

var showDeleted bool

func NewListCmd(s storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lista as tarefas",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := services.NewTaskService(s)

			tasks, err := svc.ListTasks(showDeleted)
			if err != nil {
				return fmt.Errorf("erro ao listar tarefas: %w", err)
			}

			if len(tasks) == 0 {
				fmt.Println("Nenhuma tarefa encontrada.")
				return nil
			}

			renderTasksTable(tasks)
			return nil
		},
	}
	
	cmd.Flags().BoolVar(&showDeleted, "all", false, "Mostrar inclusive tarefas deletadas")
	
	return cmd
}

func renderTasksTable(tasks []models.Task) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"ID", "Título", "Prioridade", "Status", "Criado em", "Deletada"})

	for _, task := range tasks {
		status := "pendente"
		if task.Done {
			status = "concluída"
		}
		
		t.AppendRow(table.Row{
			task.ID,
			task.Title,
			task.Priority,
			status,
			task.CreatedAt,
			task.Deleted,
		})
	}
	
	t.Render()
}