package cmd

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/api/proxy"
	"azure.com/novek/nu_device_manager/api/updates"
	"azure.com/novek/nu_device_manager/http/device"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"

	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/api/organization"
	db "azure.com/novek/nu_device_manager/database"
	"azure.com/novek/nu_device_manager/tracing"

	// "azure.com/novek/nu_device_manager/utils"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

const (
	eventExpireHoursCount = 48 // 2 days
	messagesEndpoint      = "/-/%s/messages"
	filesUploadEndpoint   = "/v1/uploads/%s"

	NovekUIDHeader       = "X-Novek-ID"
	NovekMaxLengthHeader = "X-Novek-Max-Length"
	NovekBytesHeader     = "X-Novek-Bytes"

	// New constants for better maintainability
	DefaultTimeoutSeconds = 120
	DefaultDaysBack       = 1
	DefaultEventType      = "dispense"
	DateLayout            = "2006-01-02T15:04:05"
)

// DeviceMessageCount represents the count of messages for a specific device
type DeviceMessageCount struct {
	DeviceID     int64  `json:"device_id"`
	DeviceName   string `json:"device_name,omitempty"`
	MessageCount int    `json:"message_count"`
}

var deviceEventsPublisherCMD = &cobra.Command{
	Use:   "republish",
	Short: "Device events publisher",
	RunE: func(cmd *cobra.Command, args []string) error {
		// start dependencies
		timeout, err := config.GetAsInt64(HTTPTimeout)
		if err != nil {
			timeout = DefaultTimeoutSeconds
			log.Printf("no http client timeout variable provided, using default %s", strconv.FormatInt(timeout, 10))
		}
		httpClient := http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		}
		httpRequest := cHttp.Request{}
		// client
		client := device.NewClient(httpClient, &httpRequest)
		dbClient := db.NewDBConnection()
		deviceRepo := devices.NewRepository(dbClient)
		orgRepo := organization.NewRepository(dbClient)
		orgService := organization.NewService(orgRepo)
		deviceService := devices.NewService(deviceRepo, orgRepo)
		fwdRepo := firmwaredownload.NewRepository(dbClient)
		fwrRepo := firmwarerelease.NewRepository(dbClient)
		updatesRepo := updates.NewRepository(dbClient)
		proxyRepo := proxy.NewRepository(dbClient)

		// services
		updateService := updates.NewService(updatesRepo, deviceRepo, orgRepo, fwrRepo, fwdRepo)
		fwdService := firmwaredownload.NewService(fwdRepo, deviceRepo, fwrRepo, updateService)
		tracer := tracing.GetTracerInstance()

		proxyService := proxy.NewService(proxyRepo, client, deviceRepo, false, deviceService, orgRepo, orgService, fwrRepo, updatesRepo, fwdService, tracer)
		log.StandardLogger().WithField("service", "device_events_publisher").Info("Starting device events publisher")

		from := time.Now().AddDate(0, 0, -DefaultDaysBack).Format(DateLayout) // Default value: 1 day ago
		to := time.Now().Format(DateLayout)
		eventType := DefaultEventType // Default value: dispense

		var nowMin, nowMax time.Time

		// Parse flags
		fromFlag, err := cmd.Flags().GetString("from")
		if err != nil {
			log.WithError(err).Error("Error getting from flag")
			return err
		}

		toFlag, err := cmd.Flags().GetString("to")
		if err != nil {
			log.WithError(err).Error("Error getting to flag")
			return err
		}

		event, err := cmd.Flags().GetString("event")
		if err != nil {
			log.WithError(err).Error("Error getting event flag")
			return err
		}

		deviceID, err := cmd.Flags().GetString("device")
		if err != nil {
			log.WithError(err).Error("Error getting device flag")
			return err
		}

		printMessages, err := cmd.Flags().GetBool("print-messages")
		if err != nil {
			log.WithError(err).Error("Error getting print-messages flag")
			return err
		}

		// dry-run flag
		dryRun, err := cmd.Flags().GetBool("dry-run")
		if err != nil {
			log.WithError(err).Error("Error getting dry-run flag")
			return err
		}

		var deviceIDInt int
		if deviceID != "" {
			deviceIDInt, err = strconv.Atoi(deviceID)
			if err != nil {
				log.WithError(err).Error("Error converting device id to int")
				return err
			}
		}

		if event != "" {
			eventType = event
		}

		if fromFlag != "" {
			from = fromFlag
		}

		if toFlag != "" {
			to = toFlag
		}

		nowMin, err = time.Parse(DateLayout, from)
		if err != nil {
			log.WithError(err).Error("Error parsing from flag")
			return err
		}

		nowMax, err = time.Parse(DateLayout, to)
		if err != nil {
			log.WithError(err).Error("Error parsing to flag")
			return err
		}

		// Validate date range
		if nowMin.After(nowMax) {
			return fmt.Errorf("from date (%s) cannot be after to date (%s)", from, to)
		}

		// Handle dry-run mode
		if dryRun {
			return handleDryRun(deviceRepo, deviceIDInt, deviceID, nowMin, nowMax, eventType)
		}

		// republishing logic
		if deviceID == "" {
			messages, err := deviceRepo.FindDeviceMessages(nowMin, nowMax)
			if err != nil {
				return fmt.Errorf("error finding messages: %w", err)
			}
			proxyService.RepublishMessages(messages, eventType, printMessages)
			return nil
		}

		messages, err := deviceRepo.FindDeviceMessagesByDeviceID(int64(deviceIDInt), nowMin, nowMax)
		if err != nil {
			return fmt.Errorf("error finding messages by device id: %w", err)
		}
		proxyService.RepublishMessages(messages, eventType, printMessages)

		return nil
	},
}

// handleDryRun processes the dry-run functionality
func handleDryRun(deviceRepo *devices.Repository, deviceIDInt int, deviceID string, nowMin, nowMax time.Time, eventType string) error {
	log.Info("Running in dry-run mode - no messages will be republished")

	if deviceID == "" {
		// Show message counts for all devices
		return showAllDeviceMessageCounts(deviceRepo, nowMin, nowMax, eventType)
	} else {
		// Show message count for specific device
		return showSpecificDeviceMessageCount(deviceRepo, int64(deviceIDInt), nowMin, nowMax, eventType)
	}
}

// showAllDeviceMessageCounts displays message counts grouped by device
func showAllDeviceMessageCounts(deviceRepo *devices.Repository, nowMin, nowMax time.Time, eventType string) error {
	deviceCounts, err := deviceRepo.GetDeviceMessageCounts(nowMin, nowMax)
	if err != nil {
		return fmt.Errorf("error getting device message counts: %w", err)
	}

	if len(deviceCounts) == 0 {
		fmt.Printf("No messages found in the specified time range (%s to %s)\n",
			nowMin.Format(DateLayout), nowMax.Format(DateLayout))
		return nil
	}

	totalMessages := 0
	fmt.Printf("\n=== Dry Run Results ===\n")
	fmt.Printf("Time Range: %s to %s\n", nowMin.Format(DateLayout), nowMax.Format(DateLayout))
	fmt.Printf("Event Type: %s\n\n", eventType)
	fmt.Printf("%-12s %-20s %-15s\n", "Device ID", "Device Name", "Message Count")
	fmt.Printf("%-12s %-20s %-15s\n", "---------", "-----------", "-------------")

	for _, count := range deviceCounts {
		fmt.Printf("%-12d %-20s %-15d\n", count.DeviceID, count.DeviceName, count.MessageCount)
		totalMessages += count.MessageCount
	}

	fmt.Printf("\n%-32s %-15s\n", "Total Devices:", len(deviceCounts))
	fmt.Printf("%-32s %-15d\n", "Total Messages to Republish:", totalMessages)
	fmt.Printf("\nUse --dry-run=false to proceed with republishing.\n")

	return nil
}

// showSpecificDeviceMessageCount displays message count for a specific device
func showSpecificDeviceMessageCount(deviceRepo *devices.Repository, deviceID int64, nowMin, nowMax time.Time, eventType string) error {
	messages, err := deviceRepo.FindDeviceMessagesByDeviceID(deviceID, nowMin, nowMax)
	if err != nil {
		return fmt.Errorf("error finding messages by device id: %w", err)
	}

	// Get device name for better display
	deviceName, err := deviceRepo.GetDeviceName(deviceID)
	if err != nil {
		// Log error but continue with fallback name
		log.WithError(err).Warnf("Could not get device name for device ID %d", deviceID)
		deviceName = fmt.Sprintf("Device-%d", deviceID) // Fallback
	}

	fmt.Printf("\n=== Dry Run Results ===\n")
	fmt.Printf("Time Range: %s to %s\n", nowMin.Format(DateLayout), nowMax.Format(DateLayout))
	fmt.Printf("Event Type: %s\n", eventType)
	fmt.Printf("Device ID: %d\n", deviceID)
	fmt.Printf("Device Name: %s\n", deviceName)
	fmt.Printf("Messages to Republish: %d\n", len(messages))

	if len(messages) == 0 {
		fmt.Printf("\nNo messages found for device %d in the specified time range.\n", deviceID)
	} else {
		fmt.Printf("\nUse --dry-run=false to proceed with republishing %d messages.\n", len(messages))
	}

	return nil
}

func init() {
	deviceEventsPublisherCMD.Flags().String("from", "", "--from 2014-11-12T11:45:26 Specify the starting date and time for retrieving failed messages for Republishing (format: 'YYYY-MM-DDTHH:MM:SS')\n")
	deviceEventsPublisherCMD.Flags().String("to", "", "--to 2014-11-12T11:45:26 Specify the ending date and time for retrieving  failed messages for Republishing (format: 'YYYY-MM-DDTHH:MM:SS')\n")
	deviceEventsPublisherCMD.Flags().String("event", "", "Select  the type of event you want to publish default is dispense")
	deviceEventsPublisherCMD.Flags().String("device", "", "Specify the device id for which you want to publish the event")
	deviceEventsPublisherCMD.Flags().Bool("print-messages", false, "Print the message content being republished")
	deviceEventsPublisherCMD.Flags().Bool("dry-run", true, "Show message counts without actually republishing (default: true)")
	rootCmd.AddCommand(deviceEventsPublisherCMD)
}
