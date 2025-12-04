package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"tp1/internal/domain"
	"tp1/internal/handler"
	"tp1/internal/store"
)

var (
	updateIDFlag    int
	updateNomFlag   string
	updateEmailFlag string
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Mettre à jour un contact",
	Long:  "Met à jour un contact existant. Mode interactif si l'ID n'est pas fourni via flag.",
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

		var id int
		var nom, email string

		if updateIDFlag > 0 {
			id = updateIDFlag
			nom = updateNomFlag
			email = updateEmailFlag
		} else {
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("ID du contact à modifier : ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			var err error
			id, err = strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("Erreur : l'ID doit être un nombre.")
				return
			}

			fmt.Print("Nouveau nom (laisser vide pour ne pas changer) : ")
			nom, _ = reader.ReadString('\n')
			nom = strings.TrimSpace(nom)

			fmt.Print("Nouvel email (laisser vide pour ne pas changer) : ")
			email, _ = reader.ReadString('\n')
			email = strings.TrimSpace(email)
		}

		h.ModifierContact(id, nom, email)
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
	updateCmd.Flags().IntVarP(&updateIDFlag, "id", "i", 0, "ID du contact à modifier")
	updateCmd.Flags().StringVarP(&updateNomFlag, "nom", "n", "", "Nouveau nom")
	updateCmd.Flags().StringVarP(&updateEmailFlag, "email", "e", "", "Nouvel email")
}

