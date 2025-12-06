package cmd

import (
	"github.com/spf13/cobra"
	"tp1/internal/handler"
)

var (
	nomFlag   string
	emailFlag string
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Ajouter un nouveau contact",
	Long:  "Ajoute un nouveau contact au CRM. Mode interactif si aucun flag n'est fourni.",
	Run: func(cmd *cobra.Command, args []string) {
		storer := NewStorer()
		h := handler.New(storer)

		if nomFlag != "" && emailFlag != "" {
			h.AjouterContactViaFlags(nomFlag, emailFlag)
		} else {
			h.AjouterContact()
		}
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&nomFlag, "nom", "n", "", "Nom du contact")
	addCmd.Flags().StringVarP(&emailFlag, "email", "e", "", "Email du contact")
}

