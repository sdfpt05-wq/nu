package cmd

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/cron"
	"azure.com/novek/nu_device_manager/database"
	api "azure.com/novek/nu_device_manager/router"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var serveCommand = &cobra.Command{
	Use:   "serve",
	Short: "serve the api",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		logrus.Info("Creating Api")

		err = godotenv.Load()
		if err != nil {
			logrus.Error(err)
			return
		}

		cwl, err := config.Get("CORS_WHITE_LIST")
		if err != nil {
			logrus.Error(err)
			return
		}

		cors := handlers.CORS(
			handlers.AllowedOrigins([]string{cwl}),
			handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "OPTIONS"}),
			handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
		)

		app, err := app.New()
		if err != nil {
			logrus.Error("Unable to create App")
			return
		}
		err = app.Init()
		if err != nil {
			return
		}
		defer app.Close()

		logrus.Info("Creating Api")

		api, err := api.New(app)
		if err != nil {
			logrus.Error("Unable to create Api")
			return
		}
		dbClient := database.NewDBConnection()
		router := mux.NewRouter()

		err = api.InitRouter(router, dbClient)
		if err != nil {
			logrus.Error("Error Occured While Intiating Api Routes")
			return err
		}

		host, err := config.Get("API_HOST")
		if err != nil {
			logrus.Error(err)
			return
		}
		port, err := config.Get("API_PORT")
		if err != nil {
			logrus.Error(err)
			return
		}
		serverAddr := fmt.Sprintf("%s:%s", host, port)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		server := http.Server{
			Handler:     cors(router),
			Addr:        serverAddr,
			ReadTimeout: time.Minute * 2,
		}

		cronJob := cron.NewOutboxMessagePublisher()
		go func() {
			cronJob.Start(ctx)
		}()

		logrus.Infof("Serving Api at %s", serverAddr)
		err = server.ListenAndServe()
		if err != nil {
			logrus.Error(err)
		}

		return
	},
}

func init() {
	rootCmd.AddCommand(serveCommand)
}
