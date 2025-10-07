package cmd

import (
	"azure.com/novek/nu_device_manager/api/auth"
	db "azure.com/novek/nu_device_manager/database"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/utils"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var createAPIKeyCmd = &cobra.Command{
	Use:   "create_api_key",
	Short: "Create API Key",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		aLevel, err := cmd.Flags().GetUint("level")
		if err != nil {
			logrus.Error(err)
			return err
		}

		authLevel := models.AuthLevel(aLevel)
		switch models.AuthLevel(aLevel) {
		case models.ViewerAuthLevel:
		case models.WriterAuthLevel:
		case models.SudoAuthLevel:
			break
		default:
			logrus.Error("Invalid auth level")
			return
		}

		if err != nil {
			return err
		}
		apiKey := &models.APIKey{
			Valid:     true,
			Active:    true,
			AuthLevel: authLevel,
		}
		keyS, err := utils.GenerateRandomString(int(models.DefaultAPIKeySize))
		if err != nil {
			logrus.WithError(err).Error("Unable to generate API key")
			return
		}
		apiKey.APIKey = keyS
		if err != nil {
			return
		}
		dbClient := db.NewDBConnection()
		authRepo := auth.NewRepository(dbClient)
		err = authRepo.CreateAPIKey(apiKey)
		if err != nil {
			return
		}
		logrus.Infof("API Key:%s", keyS)
		return
	},
}

func init() {
	rootCmd.AddCommand(createAPIKeyCmd)
	createAPIKeyCmd.Flags().UintP("level", "l", uint(models.NoAuthLevel), "auth level, viewer:1, writer:2, sudo:3")
	err := createAPIKeyCmd.MarkFlagRequired("level")
	if err != nil {
		return
	}
}
