package cmd

import (
	"fmt"
	"todo-app/internal/services"
	"todo-app/internal/storage"

	"github.com/spf13/cobra"
)

var doneID int

func NewDoneCmd(s storage.Storage) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "done",
		Short: "Marca uma tarefa como concluída",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := services.NewTaskService(s)

			if err := svc.MarkDone(doneID); err != nil {
				return fmt.Errorf("erro ao marcar tarefa como concluída: %w", err)
			}

			fmt.Printf("✅ Tarefa %d marcada como concluída\n", doneID)
			return nil
		},
	}

	cmd.Flags().IntVar(&doneID, "id", 0, "ID da tarefa a ser marcada como concluída")
	_ = cmd.MarkFlagRequired("id")

	return cmd
}