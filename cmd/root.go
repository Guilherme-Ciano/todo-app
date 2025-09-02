package cmd

import (
	"fmt"
	"os"
	"todo-app/internal/storage"

	"github.com/spf13/cobra"
)

func NewRootCmd(s storage.Storage, version, buildTime string) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "todo-app",
		Short: "Um gerenciador simples de tarefas em Go",
		Long: `Um aplicativo de linha de comando para gerenciar tarefas.
Permite adicionar, listar, concluir e deletar tarefas.
`,
	}

	rootCmd.AddCommand(NewAddCmd(s))
	rootCmd.AddCommand(NewListCmd(s))
	rootCmd.AddCommand(NewDeleteCmd(s))
	rootCmd.AddCommand(NewDoneCmd(s))
	rootCmd.AddCommand(NewUndoCmd(s))
	rootCmd.AddCommand(NewVersionCmd(version, buildTime))

	return rootCmd
}

func Execute(s storage.Storage) {
	rootCmd := NewRootCmd(s, "dev", "unknown")
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}