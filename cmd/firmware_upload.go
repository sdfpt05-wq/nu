package cmd

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"azure.com/novek/nu_device_manager/api/firmwareupload"
	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/http/firmware"
	fwu "azure.com/novek/nu_device_manager/interfaces/api/firmwareupload"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

const HTTPTimeout = "HTTP_TIMEOUT"

var firmwareUploadCmd = &cobra.Command{
	Use:   "firmware_upload",
	Short: "Uploads Firmware Build",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		token, err := cmd.Flags().GetString("token")
		if err != nil {
			return err
		}
		path, err := cmd.Flags().GetString("path")
		if err != nil {
			return err
		}
		_, err = os.Stat(path)
		if err != nil {
			logrus.WithError(err).Errorf("Unable to access %s", path)
			return err
		}
		url, err := cmd.Flags().GetString("url")
		if err != nil {
			return err
		}
		release, err := cmd.Flags().GetString("release")
		if err != nil {
			return err
		}
		if release != string(models.MajorRelease) &&
			release != string(models.MinorRelease) &&
			release != string(models.PatchRelease) {
			err = fmt.Errorf("Invalid release, options are ,<%s>,<%s>", string(models.MinorRelease), string(models.MajorRelease))
			return
		}
		version, err := cmd.Flags().GetString("version")
		if err != nil {
			return err
		}
		c := context.Background()
		ctx, err := app.NewContext(c)
		if err != nil {
			return
		}
		// start dependencies
		timeout, err := config.GetAsInt64(HTTPTimeout)
		if err != nil {
			timeout = 120
			log.Printf("no http client timeout variable provided, using default %s", strconv.FormatInt(timeout, 10))
		}

		httpClient := http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		}
		httpRequest := cHttp.Request{}
		// client
		client := firmware.NewClient(httpClient, &httpRequest)

		fwUploadSvc := firmwareupload.NewService(client, ctx)
		req := fwu.FirmwareUploadOpt{
			URL:         url,
			FilePath:    path,
			APIToken:    token,
			Version:     version,
			ReleaseType: models.ReleaseType(release),
		}
		err = fwUploadSvc.Upload(req)
		return
	},
}

func init() {
	rootCmd.AddCommand(firmwareUploadCmd)
	firmwareUploadCmd.Flags().StringP("path", "p", "", "file path")
	err := firmwareUploadCmd.MarkFlagRequired("path")
	if err != nil {
		return
	}
	firmwareUploadCmd.Flags().StringP("url", "u", "", "upload url")
	err = firmwareUploadCmd.MarkFlagRequired("url")
	if err != nil {
		return
	}
	firmwareUploadCmd.Flags().StringP("token", "t", "", "token")
	err = firmwareUploadCmd.MarkFlagRequired("token")
	if err != nil {
		return
	}
	firmwareUploadCmd.Flags().StringP("version", "v", "", "version")
	err = firmwareUploadCmd.MarkFlagRequired("version")
	if err != nil {
		return
	}
	firmwareUploadCmd.Flags().StringP("release", "r", string(models.MinorRelease), "relase type")
}
