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

var deleteIDFlag int

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Supprimer un contact",
	Long:  "Supprime un contact par son ID. Mode interactif si l'ID n'est pas fourni via flag.",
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
		if deleteIDFlag > 0 {
			id = deleteIDFlag
		} else {
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("ID du contact à supprimer : ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			var err error
			id, err = strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("Erreur : l'ID doit être un nombre.")
				return
			}
		}

		h.SupprimerContact(id)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().IntVarP(&deleteIDFlag, "id", "i", 0, "ID du contact à supprimer")
}

