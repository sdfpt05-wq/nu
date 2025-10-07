package cmd

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/api/proxy"
	"azure.com/novek/nu_device_manager/api/updates"
	"azure.com/novek/nu_device_manager/database"
	"azure.com/novek/nu_device_manager/http/device"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/resolver"
	"azure.com/novek/nu_device_manager/tracing"

	// "azure.com/novek/nu_device_manager/utils"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/comms"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"
	cfn "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/resolvers/config"
	synch "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/resolvers/sync"

	"github.com/spf13/cobra"
)

const (
	bufferSize = 10
)

var deviceEventsSelfHealCMD = &cobra.Command{
	Use:   "self_heal",
	Short: "Starts self heal messages publisher",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get database connection
		db := database.NewDBConnection()

		// Initialize dependencies
		timeout := config.GetAsInt64OrDefault(HTTPTimeout, 120)
		httpClient := http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		}
		httpRequest := cHttp.Request{}
		client := device.NewClient(httpClient, &httpRequest)

		// Initialize tracing
		tracer := tracing.GetTracerInstance()

		repositories := struct {
			devicesRepo *devices.Repository
			fwdRepo     *firmwaredownload.Repository
			fwrRepo     *firmwarerelease.Repository
			orgRepo     *organization.Repository
			proxyRepo   *proxy.Repository
			updatesRepo *updates.Repository
		}{
			devices.NewRepository(db),
			firmwaredownload.NewRepository(db),
			firmwarerelease.NewRepository(db),
			organization.NewRepository(db),
			proxy.NewRepository(db),
			updates.NewRepository(db),
		}

		orgSvc := organization.NewService(repositories.orgRepo)
		updateService := updates.NewService(repositories.updatesRepo, repositories.devicesRepo, repositories.orgRepo, repositories.fwrRepo, repositories.fwdRepo)
		fwdService := firmwaredownload.NewService(repositories.fwdRepo, repositories.devicesRepo, repositories.fwrRepo, updateService)
		devSvc := devices.NewService(repositories.devicesRepo, repositories.orgRepo)
		proxyService := proxy.NewService(repositories.proxyRepo, client, repositories.devicesRepo, false, devSvc, repositories.orgRepo, orgSvc, repositories.fwrRepo, repositories.updatesRepo, fwdService, tracer)
		resolverSvc := resolver.NewService(db, proxyService)

		comm, err := comms.NewAzureServiceBus(nil)
		if err != nil {
			return err
		}
		syncSvc := synch.NewSyncService(resolverSvc, comm)

		snapshot1, err := syncSvc.ReceiveSnapShot(comms.DeviceManagerSync.DestinationFromEnv())
		if err != nil {
			return err
		}
		snapshot2, err := resolverSvc.Snap(snapshot1.Filters)

		diff := syncSvc.Diff(*snapshot1, snapshot2)

		messagesChannel := make(chan models.DeviceMessage, bufferSize) // Adjust bufferSize based on your requirements

		go func() {
			defer close(messagesChannel) // Defer closing the channel to ensure it's closed after all messages are sent
			uuids := convertSnapshotIDsToUUIDs(diff.IDs)
			dvMessages, err := repositories.devicesRepo.FindDeviceMessagesByMessageIDs(uuids)
			if err != nil {
				// Handle the error appropriately
				return
			}

			for _, msg := range dvMessages {
				messagesChannel <- msg
			}
		}()
		return nil
	},
}

func convertSnapshotIDsToUUIDs(snapshotIDs []cfn.ID) []uuid.UUID {
	var uuids []uuid.UUID
	for _, idStruct := range snapshotIDs {
		uuids = append(uuids, idStruct.ID)
	}
	return uuids
}

func init() {
	rootCmd.AddCommand(deviceEventsSelfHealCMD)
}
