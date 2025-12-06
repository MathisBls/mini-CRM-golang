package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"tp1/internal/domain"
	"tp1/internal/store"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "crm",
	Short: "Gestionnaire de contacts en ligne de commande",
	Long:  "Un gestionnaire de contacts simple et efficace avec support de multiples backends de stockage",
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "fichier de configuration (par défaut: config.yaml)")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
		} else {
			fmt.Fprintf(os.Stderr, "Erreur lors de la lecture du fichier de configuration: %v\n", err)
		}
	}
}

func GetStorerType() string {
	storerType := viper.GetString("storer.type")
	if storerType == "" {
		return "memory"
	}
	return storerType
}

func GetJSONFilePath() string {
	filepath := viper.GetString("storer.json.filepath")
	if filepath == "" {
		return "contacts.json"
	}
	return filepath
}

func GetSQLitePath() string {
	path := viper.GetString("storer.gorm.filepath")
	if path == "" {
		return "crm.db"
	}
	return path
}

func NewStorer() domain.Storer {
	storerType := GetStorerType()

	switch storerType {
	case "json":
		jsonStore, err := store.NewJSONStore(GetJSONFilePath())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lors de la création du JSONStore: %v\n", err)
			os.Exit(1)
		}
		return jsonStore

	case "gorm":
		return store.NewGORM(GetSQLitePath())

	case "memory":
		fallthrough
	default:
		return store.New()
	}
}

