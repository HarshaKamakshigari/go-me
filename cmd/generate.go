package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate README.md",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Generating README... (AI logic goes here)")
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)
}
