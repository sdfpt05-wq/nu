package cmd

import (
	"time"

	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/api/updates"
	"azure.com/novek/nu_device_manager/database"
	"azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var processUpdateErrorsCmd = &cobra.Command{
	Use:   "process_update_errors",
	Short: "Process update errors.",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		dbClient := database.NewDBConnection()
		deviceRepo := devices.NewRepository(dbClient)
		orgRepo := organization.NewRepository(dbClient)
		updateRepo := updates.NewRepository(dbClient)
		fwrRepo := firmwarerelease.NewRepository(dbClient)
		fwdRepo := firmwaredownload.NewRepository(dbClient)
		updateSvc := updates.NewService(updateRepo, deviceRepo, orgRepo, fwrRepo, fwdRepo)
		deviceService := devices.NewService(deviceRepo, orgRepo)
		fwdSvc := firmwaredownload.NewService(fwdRepo, deviceRepo, fwrRepo, updateSvc)
		devices, err := deviceService.FindAll()
		if err != nil {
			logrus.WithError(err).Error("unable to find devices")
			return err
		}

		for _, device := range devices {
			var updates []models.UpdateSession
			updates, err := updateSvc.GetUpdateSessionsByDeviceID(device.ID)
			if err != nil {
				logrus.WithError(err).Error("unable to find updates for device")
				return err
			}
			lastPosition := len(updates) - 1
			for position, update := range updates {
				now := time.Now().UTC()
				last := position == lastPosition
				if last {
					// Update this with delay information
					lastEvent, err := fwdSvc.GetEventByID(&update.ID)
					if err != nil {
						if db.IsRecordNotFoundError(err) {
							// This device does not have any download events yet
							logrus.WithError(err).Error("No download events for device")
							if update.Acknowledged {
								maxTime := now.Add(time.Minute * -15)
								if update.AcknowledgedAt.Before(maxTime) {
									update.Error = true
									errorMessage := "Acknowledged, No Download"
									update.ErrorMessage = &errorMessage
								}
							} else {
								maxTime := now.Add(time.Minute * -75)
								if update.ScheduledAt.Before(maxTime) {
									update.Error = true
									errorMessage := "Not Acknowledged in Past Hour"
									update.ErrorMessage = &errorMessage
								}
							}
							err = updateSvc.CreateUpdateSession(&update)
							logrus.WithError(err).Error("error saving session")
							continue
						}
						logrus.WithError(err).Error("Unable to find events for device")
						return err
					}
					// Recover updates from any errors triggered when a delay wa experienced
					if lastEvent != nil {
						if update.Error && update.ErrorMessage != nil &&
							(*update.ErrorMessage == "Acknowledged, No Download" || *update.ErrorMessage == "Not Acknowledged in Past Hour") {
							update.Error = false
							update.ErrorMessage = nil
						}
					}
					// Detect errors
					if update.DownloadCompleted {
						maxTime := now.Add(time.Minute * -30)
						if update.DownloadCompletedAt.Before(maxTime) && !update.FlashCompleted {
							update.Error = true
							errorMessage := "Check Event Delayed"
							update.ErrorMessage = &errorMessage
						} else {
							if update.Error && update.ErrorMessage != nil && *update.ErrorMessage == "Check Event Delayed" {
								update.Error = false
								update.ErrorMessage = nil
							}
						}
						// Check for reported software version vs last update version
						if device.CurrentReleaseID == nil || *device.CurrentReleaseID != update.TargetReleaseID {
							update.Error = true
							errorMessage := "Different Software Version"
							update.ErrorMessage = &errorMessage
						} else {
							// Recover from previous reported error
							if update.Error && update.ErrorMessage != nil && *update.ErrorMessage == "Different Software Version" {
								update.Error = false
								update.ErrorMessage = nil
							}
						}
					} else {
						if lastEvent != nil {
							maxTime := now.Add(time.Minute * -15)
							errorMessage := "Stalled Download"
							if lastEvent.CreatedAt.Before(maxTime) {
								update.Error = true
								update.ErrorMessage = &errorMessage
							} else {
								// Recover from stalled error
								if update.Error && update.ErrorMessage != nil && errorMessage == *update.ErrorMessage {
									update.Error = false
									update.ErrorMessage = nil
								}
							}
						}
					}
				} else {
					// Deactivate older updates, if they have not been completed to prefer more recent updates
					update.Active = false
					if !update.DownloadCompleted && !update.Cancelled && update.Active {
						update.Error = true
						errorMessage := "A new update was scheduled"
						update.ErrorMessage = &errorMessage
					}
				}
				err = updateSvc.CreateUpdateSession(&update)
				logrus.WithError(err).Error("error saving session")
			}
		}

		return
	},
}

func init() {
	rootCmd.AddCommand(processUpdateErrorsCmd)
}
