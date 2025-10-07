package cmd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/database"

	// _db "azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var populateSimICCIDCmd = &cobra.Command{
	Use:   "populate_sim_iccid",
	Short: "Populate sim table with ICCID from latest net events for devices (LD:, TRK:, PD:, SN:)",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Initialize database and repositories
		dbClient := database.NewDBConnection()
		deviceRepo := devices.NewRepository(dbClient)

		log.StandardLogger().WithField("service", "populate_sim_iccid").Info("Starting optimized ICCID population process")

		// Get command flags
		dryRun, err := cmd.Flags().GetBool("dry-run")
		if err != nil {
			log.WithError(err).Error("Error getting dry-run flag")
			return err
		}

		deviceIDFlag, err := cmd.Flags().GetString("device")
		if err != nil {
			log.WithError(err).Error("Error getting device flag")
			return err
		}

		verbose, err := cmd.Flags().GetBool("verbose")
		if err != nil {
			log.WithError(err).Error("Error getting verbose flag")
			return err
		}

		batchSize, err := cmd.Flags().GetInt("batch-size")
		if err != nil {
			log.WithError(err).Error("Error getting batch-size flag")
			return err
		}

		daysBack, err := cmd.Flags().GetInt("days-back")
		if err != nil {
			log.WithError(err).Error("Error getting days-back flag")
			return err
		}

		skipDuplicates, err := cmd.Flags().GetBool("skip-duplicates")
		if err != nil {
			log.WithError(err).Error("Error getting skip-duplicates flag")
			return err
		}

		deviceTypes, err := cmd.Flags().GetStringSlice("device-types")
		if err != nil {
			log.WithError(err).Error("Error getting device-types flag")
			return err
		}

		// Step 1: Get target devices (all specified device types)
		targetDevices, err := getTargetDevices(deviceRepo, deviceIDFlag, deviceTypes)
		if err != nil {
			return err
		}

		if len(targetDevices) == 0 {
			log.Info("No devices found with specified device type prefixes. Exiting.")
			return nil
		}

		log.Infof("Found %d device(s) to process (types: %v)", len(targetDevices), deviceTypes)

		// Step 2: Get existing sim records for these devices (batch query)
		existingSims, err := getExistingSimRecords(dbClient, targetDevices, verbose)
		if err != nil {
			return err
		}

		log.Infof("Found %d existing sim records", len(existingSims))

		// Step 3: Get latest net messages for these devices (optimized query)
		deviceNetMessages, err := getLatestNetMessagesForDevices(dbClient, targetDevices, daysBack, verbose)
		if err != nil {
			return err
		}

		log.Infof("Found net messages for %d devices", len(deviceNetMessages))

		// Step 4: Process devices in batches with proper error handling
		return processBatchesWithErrorHandling(dbClient, deviceNetMessages, targetDevices, existingSims, batchSize, dryRun, verbose, skipDuplicates)
	},
}

// getExistingSimRecords efficiently gets all existing sim records for target devices
func getExistingSimRecords(dbClient db.DBInterface, targetDevices map[uint]models.Device, verbose bool) (map[uint]models.Sim, error) {
	deviceIDs := make([]uint, 0, len(targetDevices))
	for deviceID := range targetDevices {
		deviceIDs = append(deviceIDs, deviceID)
	}

	if len(deviceIDs) == 0 {
		return make(map[uint]models.Sim), nil
	}

	var existingSims []models.Sim
	err := dbClient.Where("device_id IN (?)", deviceIDs).Find(&existingSims).Error()
	if err != nil {
		log.WithError(err).Error("Error querying existing sim records")
		return nil, err
	}

	// Convert to map for easy lookup
	simMap := make(map[uint]models.Sim)
	for _, sim := range existingSims {
		simMap[sim.DeviceID] = sim
	}

	if verbose {
		log.Infof("Found existing sim records for %d out of %d devices", len(simMap), len(deviceIDs))
	}

	return simMap, nil
}

// cleanICCID cleans and validates ICCID format
func cleanICCID(rawICCID string) (string, error) {
	if rawICCID == "" {
		return "", fmt.Errorf("empty ICCID")
	}

	// Remove common prefixes and clean up
	cleaned := strings.TrimSpace(rawICCID)
	cleaned = strings.TrimPrefix(cleaned, "+ICCID: ")
	cleaned = strings.TrimPrefix(cleaned, "ICCID: ")
	cleaned = strings.TrimPrefix(cleaned, "+")
	cleaned = strings.TrimSpace(cleaned)

	// Basic ICCID validation (should be 19-20 digits)
	iccidRegex := regexp.MustCompile(`^[0-9]{19,20}$`)
	if !iccidRegex.MatchString(cleaned) {
		return "", fmt.Errorf("invalid ICCID format: %s", cleaned)
	}

	return cleaned, nil
}

// extractICCIDFromMessage extracts and cleans the ICCID field from a net message
func extractICCIDFromMessage(messageContent string) (string, error) {
	type netMessage struct {
		ICCID string `json:"iccid"`
	}

	messageData := &netMessage{}
	err := json.Unmarshal([]byte(messageContent), messageData)
	if err != nil {
		return "", err
	}

	return cleanICCID(messageData.ICCID)
}

// processBatchesWithErrorHandling processes devices with proper error handling and conflict resolution
func processBatchesWithErrorHandling(dbClient db.DBInterface, deviceNetMessages map[uint]DeviceNetMessage, targetDevices map[uint]models.Device, existingSims map[uint]models.Sim, batchSize int, dryRun, verbose, skipDuplicates bool) error {
	processedCount := 0
	successCount := 0
	skipCount := 0
	duplicateSkipCount := 0

	// Create batches of device IDs
	deviceIDs := make([]uint, 0, len(targetDevices))
	for deviceID := range targetDevices {
		deviceIDs = append(deviceIDs, deviceID)
	}

	// Track ICCIDs we've seen to avoid duplicates within this run
	processedICCIDs := make(map[string]uint) // ICCID -> DeviceID

	for i := 0; i < len(deviceIDs); i += batchSize {
		end := i + batchSize
		if end > len(deviceIDs) {
			end = len(deviceIDs)
		}

		batchDeviceIDs := deviceIDs[i:end]
		log.Infof("Processing batch %d-%d of %d devices", i+1, end, len(deviceIDs))

		batchSuccess, batchSkip, batchDuplicateSkip := processBatchWithConflictResolution(
			dbClient, batchDeviceIDs, deviceNetMessages, targetDevices,
			existingSims, processedICCIDs, dryRun, verbose, skipDuplicates)

		processedCount += len(batchDeviceIDs)
		successCount += batchSuccess
		skipCount += batchSkip
		duplicateSkipCount += batchDuplicateSkip
	}

	// Log summary
	log.Infof("ICCID population completed:")
	log.Infof("Total devices processed: %d", processedCount)
	log.Infof("Successfully processed: %d", successCount)
	log.Infof("Skipped (no net message or ICCID): %d", skipCount)
	log.Infof("Skipped (duplicate ICCID): %d", duplicateSkipCount)
	log.Infof("Failed: %d", processedCount-successCount-skipCount-duplicateSkipCount)

	return nil
}

// processBatchWithConflictResolution processes a single batch with proper conflict resolution
func processBatchWithConflictResolution(dbClient db.DBInterface, batchDeviceIDs []uint, deviceNetMessages map[uint]DeviceNetMessage, targetDevices map[uint]models.Device, existingSims map[uint]models.Sim, processedICCIDs map[string]uint, dryRun, verbose, skipDuplicates bool) (successCount, skipCount, duplicateSkipCount int) {
	for _, deviceID := range batchDeviceIDs {
		device := targetDevices[deviceID]

		if verbose {
			log.Infof("Processing device ID: %d, UID: %s, Serial: %s",
				device.ID, device.UID, *device.Serial)
		}

		// Check if we have a net message for this device
		netMessage, hasNetMessage := deviceNetMessages[deviceID]
		if !hasNetMessage {
			if verbose {
				log.Warnf("No net message found for device ID: %d", deviceID)
			}
			skipCount++
			continue
		}

		// Extract and clean ICCID from the message
		iccid, err := extractICCIDFromMessage(netMessage.Message)
		if err != nil {
			log.WithError(err).Warnf("Failed to extract/clean ICCID from message for device ID: %d", deviceID)
			skipCount++
			continue
		}

		if iccid == "" {
			if verbose {
				log.Warnf("Empty ICCID found for device ID: %d", deviceID)
			}
			skipCount++
			continue
		}

		// Check for duplicate ICCID within this processing run
		if existingDeviceID, exists := processedICCIDs[iccid]; exists {
			log.Warnf("Duplicate ICCID %s found: device %d vs device %d (skipping device %d)",
				iccid, existingDeviceID, deviceID, deviceID)
			duplicateSkipCount++
			continue
		}

		if verbose {
			log.Infof("Extracted ICCID: %s for device ID: %d (message from %s)",
				iccid, deviceID, netMessage.CreatedAt.Format("2006-01-02 15:04:05"))
		}

		if dryRun {
			log.Infof("[DRY RUN] Would update/create sim record for device ID: %d with ICCID: %s",
				deviceID, iccid)
			processedICCIDs[iccid] = deviceID
			successCount++
			continue
		}

		// Create or update sim record with proper conflict handling
		success, err := createOrUpdateSimRecordSafely(dbClient, deviceID, iccid, existingSims, verbose, skipDuplicates)
		if err != nil {
			log.WithError(err).Errorf("Failed to create/update sim record for device ID: %d", deviceID)
			continue
		}

		if success {
			processedICCIDs[iccid] = deviceID
			successCount++
		} else {
			duplicateSkipCount++
		}
	}

	return successCount, skipCount, duplicateSkipCount
}

// createOrUpdateSimRecordSafely creates or updates a sim record with proper conflict handling
func createOrUpdateSimRecordSafely(dbClient db.DBInterface, deviceID uint, iccid string, existingSims map[uint]models.Sim, verbose bool, skipDuplicates bool) (bool, error) {
	// Check if we already know about this sim record
	if existingSim, exists := existingSims[deviceID]; exists {
		// Record exists, update it if ICCID is different
		if existingSim.ICCID != iccid {
			existingSim.ICCID = iccid
			existingSim.Active = true

			err := dbClient.Save(&existingSim).Error()
			if err != nil {
				// Handle unique constraint violation on ICCID
				if strings.Contains(err.Error(), "sims_iccid_key") {
					if skipDuplicates {
						log.Warnf("Skipping device %d: ICCID %s already exists in another record", deviceID, iccid)
						return false, nil
					}
					return false, fmt.Errorf("ICCID %s already exists in another sim record", iccid)
				}
				return false, err
			}

			if verbose {
				log.Infof("Updated sim record for device ID: %d with new ICCID: %s", deviceID, iccid)
			}
		} else {
			if verbose {
				log.Infof("Sim record for device ID: %d already has correct ICCID: %s", deviceID, iccid)
			}
		}
		return true, nil
	}

	// No existing record, create a new one
	newSim := models.Sim{
		DeviceID: deviceID,
		ICCID:    iccid,
		Active:   true,
	}

	err := dbClient.Create(&newSim).Error()
	if err != nil {
		// Handle constraint violations gracefully
		if strings.Contains(err.Error(), "sims_iccid_key") {
			if skipDuplicates {
				log.Warnf("Skipping device %d: ICCID %s already exists", deviceID, iccid)
				return false, nil
			}
			return false, fmt.Errorf("ICCID %s already exists in database", iccid)
		}
		if strings.Contains(err.Error(), "sims_pkey") {
			// This shouldn't happen with auto-increment, but handle it
			return false, fmt.Errorf("primary key conflict for device %d", deviceID)
		}
		return false, err
	}

	if verbose {
		log.Infof("Created new sim record for device ID: %d with ICCID: %s", deviceID, iccid)
	}
	return true, nil
}

// Keep existing helper functions...
func getTargetDevices(deviceRepo *devices.Repository, deviceIDFlag string, deviceTypes []string) (map[uint]models.Device, error) {
	deviceMap := make(map[uint]models.Device)

	// Default to all device types if none specified
	if len(deviceTypes) == 0 {
		deviceTypes = []string{"LD:", "TRK:", "PD:", "SN:"}
		log.Infof("No device types specified, defaulting to all types: %v", deviceTypes)
	}

	// Validate device types
	validTypes := map[string]bool{"LD:": true, "TRK:": true, "PD:": true, "SN:": true}
	for _, deviceType := range deviceTypes {
		if !validTypes[deviceType] {
			return nil, fmt.Errorf("invalid device type: %s. Valid types are: LD:, TRK:, PD:, SN:", deviceType)
		}
	}

	if deviceIDFlag != "" {
		// Process single device
		deviceIDInt, err := strconv.Atoi(deviceIDFlag)
		if err != nil {
			log.WithError(err).Error("Error converting device id to int")
			return nil, err
		}
		deviceIDUint := uint(deviceIDInt)
		device, err := deviceRepo.FindByID(&deviceIDUint)
		if err != nil {
			log.WithError(err).Error("Error finding device by ID")
			return nil, err
		}

		if device.Serial != nil && hasValidPrefix(*device.Serial, deviceTypes) {
			deviceMap[device.ID] = *device
			log.Infof("Processing single device %d with serial: %s", device.ID, *device.Serial)
		} else {
			log.Warnf("Device %d does not have a valid device type prefix (%v). Serial: %s",
				device.ID, deviceTypes, getSerialOrEmpty(device.Serial))
		}
	} else {
		// Process all devices with specified prefixes - use optimized query
		var targetDevicesSlice []models.Device

		// Build OR conditions for each device type
		var conditions []string
		var args []interface{}
		for _, deviceType := range deviceTypes {
			conditions = append(conditions, "serial LIKE ?")
			args = append(args, deviceType+"%")
		}

		whereClause := strings.Join(conditions, " OR ")
		err := deviceRepo.DB.Where(whereClause, args...).Find(&targetDevicesSlice).Error()
		if err != nil {
			log.WithError(err).Error("Error finding devices by type prefixes")
			return nil, err
		}

		log.Infof("Found %d devices with prefixes: %v", len(targetDevicesSlice), deviceTypes)

		// Log breakdown by device type
		typeCounts := make(map[string]int)
		for _, device := range targetDevicesSlice {
			deviceMap[device.ID] = device
			if device.Serial != nil {
				for _, deviceType := range deviceTypes {
					if strings.HasPrefix(*device.Serial, deviceType) {
						typeCounts[deviceType]++
						break
					}
				}
			}
		}

		for deviceType, count := range typeCounts {
			log.Infof("  %s devices: %d", deviceType, count)
		}
	}

	return deviceMap, nil
}

// hasValidPrefix checks if serial has any of the valid prefixes
func hasValidPrefix(serial string, deviceTypes []string) bool {
	for _, deviceType := range deviceTypes {
		if strings.HasPrefix(serial, deviceType) {
			return true
		}
	}
	return false
}

// getSerialOrEmpty safely gets serial or returns "N/A"
func getSerialOrEmpty(serial *string) string {
	if serial == nil {
		return "N/A"
	}
	return *serial
}

type DeviceNetMessage struct {
	DeviceID  uint      `json:"device_id"`
	UUID      string    `json:"uuid"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func getLatestNetMessagesForDevices(dbClient db.DBInterface, targetDevices map[uint]models.Device, daysBack int, verbose bool) (map[uint]DeviceNetMessage, error) {
	deviceIDs := make([]uint, 0, len(targetDevices))
	for deviceID := range targetDevices {
		deviceIDs = append(deviceIDs, deviceID)
	}

	if len(deviceIDs) == 0 {
		return make(map[uint]DeviceNetMessage), nil
	}

	cutoffDate := time.Now().AddDate(0, 0, -daysBack)

	if verbose {
		log.Infof("Searching for net messages since %s for %d devices", cutoffDate.Format("2006-01-02"), len(deviceIDs))
	}

	var netMessages []DeviceNetMessage

	query := `
		WITH latest_net_messages AS (
			SELECT 
				device_id,
				uuid,
				message,
				created_at,
				ROW_NUMBER() OVER (PARTITION BY device_id ORDER BY created_at DESC) as rn
			FROM device_messages 
			WHERE device_id = ANY($1)
			AND created_at >= $2
			AND (
				message::json->>'ev' = 'net' 
				OR message LIKE '%"ev":"net"%'
			)
		)
		SELECT device_id, uuid, message, created_at
		FROM latest_net_messages 
		WHERE rn = 1
	`

	err := dbClient.Raw(query, deviceIDs, cutoffDate).Scan(&netMessages).Error()
	if err != nil {
		log.WithError(err).Error("Error querying latest net messages")
		return nil, err
	}

	messageMap := make(map[uint]DeviceNetMessage)
	for _, msg := range netMessages {
		if isNetMessage(msg.Message) {
			messageMap[msg.DeviceID] = msg
		} else if verbose {
			log.Warnf("Filtered out invalid net message for device %d", msg.DeviceID)
		}
	}

	if verbose {
		log.Infof("Found valid net messages for %d out of %d devices", len(messageMap), len(deviceIDs))
	}

	return messageMap, nil
}

func isNetMessage(messageContent string) bool {
	type eventMessage struct {
		Event string `json:"ev"`
	}

	messageData := &eventMessage{}
	err := json.Unmarshal([]byte(messageContent), messageData)
	if err != nil {
		return false
	}

	return messageData.Event == "net"
}

func init() {
	populateSimICCIDCmd.Flags().Bool("dry-run", false, "Show what would be done without making changes")
	populateSimICCIDCmd.Flags().String("device", "", "Specify a specific device ID to process (optional)")
	populateSimICCIDCmd.Flags().Bool("verbose", false, "Enable verbose logging")
	populateSimICCIDCmd.Flags().Int("batch-size", 100, "Number of devices to process in each batch")
	populateSimICCIDCmd.Flags().Int("days-back", 30, "Number of days back to search for net messages")
	populateSimICCIDCmd.Flags().Bool("skip-duplicates", true, "Skip devices with duplicate ICCIDs instead of failing")
	populateSimICCIDCmd.Flags().StringSlice("device-types", []string{"LD:", "TRK:", "PD:", "SN:"}, "Device types to process (LD:, TRK:, PD:, SN:)")
	rootCmd.AddCommand(populateSimICCIDCmd)
}
