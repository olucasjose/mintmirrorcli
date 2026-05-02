package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "mintmirrorcli",
	Short: "CLI para otimização de mirrors do Linux Mint",
	Long:  `Uma ferramenta de linha de comando para testar, ranquear e aplicar os mirrors mais rápidos para o Linux Mint e sua base (Ubuntu/Debian).`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
