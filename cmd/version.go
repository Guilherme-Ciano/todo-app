package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewVersionCmd(version, buildTime string) *cobra.Command {
    return &cobra.Command{
        Use:   "version",
        Short: "Exibe a versão do aplicativo",
        Run: func(cmd *cobra.Command, args []string) {
            fmt.Printf("Todo App Version: %s\n", version)
            fmt.Printf("Build Time: %s\n", buildTime)
        },
    }
}