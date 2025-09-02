package cmd

import (
	"fmt"
	"todo-app/internal/services"
	"todo-app/internal/storage"

	"github.com/spf13/cobra"
)

var undoID int

func NewUndoCmd(s storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "undo",
		Short: "Restaura uma tarefa excluída",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := services.NewTaskService(s)

			if err := svc.RestoreTask(undoID); err != nil {
				return fmt.Errorf("erro ao restaurar tarefa: %w", err)
			}

			fmt.Printf("♻️ Tarefa %d restaurada da lixeira\n", undoID)
			return nil
		},
	}

	cmd.Flags().IntVar(&undoID, "id", 0, "ID da tarefa a ser restaurada")
	_ = cmd.MarkFlagRequired("id")

	return cmd
}