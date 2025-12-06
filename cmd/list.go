package cmd

import (
	"github.com/spf13/cobra"
	"tp1/internal/handler"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Lister tous les contacts",
	Long:  "Affiche la liste de tous les contacts enregistrés",
	Run: func(cmd *cobra.Command, args []string) {
		storer := NewStorer()
		h := handler.New(storer)
		h.ListerContacts()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

