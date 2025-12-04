package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"tp1/internal/domain"
	"tp1/internal/handler"
	"tp1/internal/store"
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
		var storer domain.Storer
		storerType := GetStorerType()

		switch storerType {
        case "json":
        	jsonStore, err := store.NewJSONStore(GetJSONFilePath())
        	if err != nil {
        		fmt.Fprintf(os.Stderr, "Erreur JSONStore: %v\n", err)
        		os.Exit(1)
        	}
        	storer = jsonStore

        case "gorm":
        	storer = store.NewGORM(GetSQLitePath())

        default:
        	storer = store.New()
        }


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

