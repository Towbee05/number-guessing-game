package cmd

import (
	"number_guessing/internal"

	"github.com/spf13/cobra"
)

var gameCmd = &cobra.Command{
	Use:   "start",
	Short: "start a number guessing game",
	Long:  "start a number guessing game, play through the cli. Have fun",
	Run: func(cmd *cobra.Command, args []string) {
		internal.Game()
	},
}

func init() {
	rootCmd.AddCommand(gameCmd)
}
