package cmd

import (
	"fmt"
	"net/http"
	"time"

	"azure.com/novek/nu_device_manager/app"
	api "azure.com/novek/nu_device_manager/router"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var mockServerCommand = &cobra.Command{
	Use:   "mock_serve",
	Short: "serve the mock api",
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
			handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "OPTIONS"}),
			handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
		)
		router := mux.NewRouter()
		proxyThrottleCount, err := config.GetAsInt("DEVICE_PROXY_THROTTLE")
		if err != nil {
			logrus.Error("Error Occurred While getting throttle count from environment variable")
			return err
		}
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

		api, err := api.New(app)
		if err != nil {
			logrus.Error("Unable to create Api")
			return
		}

		err = api.InitMockServerRouter(router, proxyThrottleCount)
		if err != nil {
			logrus.Error("Error Occurred While initiating Api Routes")
			return err
		}
		serverAddr := fmt.Sprintf("%s:%d", "0.0.0.0", 8004)

		server := http.Server{
			Handler:     cors(router),
			Addr:        serverAddr,
			ReadTimeout: time.Minute * 2,
		}
		logrus.Infof("Serving Api at %s", serverAddr)
		err = server.ListenAndServe()
		if err != nil {
			logrus.Error(err)
		}

		return
	},
}

func init() {
	rootCmd.AddCommand(mockServerCommand)
}
