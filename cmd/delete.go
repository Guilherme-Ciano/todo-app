package cmd

import (
	"fmt"
	"todo-app/internal/services"
	"todo-app/internal/storage"

	"github.com/spf13/cobra"
)

var deleteID int


func NewDeleteCmd(s storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Exclui (move para lixeira) uma tarefa",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := services.NewTaskService(s)

			if err := svc.DeleteTask(deleteID); err != nil {
				return fmt.Errorf("erro ao deletar tarefa: %w", err)
			}

			fmt.Printf("🗑️ Tarefa %d movida para lixeira\n", deleteID)
			return nil
		},
	}

	cmd.Flags().IntVar(&deleteID, "id", 0, "ID da tarefa a ser excluída")
	_ = cmd.MarkFlagRequired("id")

	return cmd
}