package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "go-me",
	Short: "Go-me generates README.md for your project using AI",
	Long:  `Go-me is a CLI tool that scans your project folder and generates a professional README using OpenAI.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
