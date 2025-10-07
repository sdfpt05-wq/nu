package models

// ReleaseType relase type
// - Major
// - Minor
type ReleaseType string

const (
	// MajorRelease release type
	MajorRelease ReleaseType = "Major"
	// MinorRelease release type
	MinorRelease ReleaseType = "Minor"
	// PatchRelease release type
	PatchRelease ReleaseType = "Patch"
)

// FirmwareRelease model
type FirmwareRelease struct {
	Model
	FilePath      string           `json:"file_path" gorm:"Column:file_path"`
	ReleaseType   ReleaseType      `json:"type" gorm:"Column:release_type"`
	Version       string           `json:"version" gorm:"Column:version"`
	Error         string           `json:"error" gorm:"Column:error"`
	Active        bool             `json:"active" gorm:"Column:active"`
	Size          uint             `json:"size"`
	Valid         bool             `json:"valid" gorm:"Column:valid"`
	IsTest        bool             `json:"is_test" gorm:"Column:is_test"`
	TestRelease   *FirmwareRelease `json:"test_release" gorm:"foreignKey:TestReleaseID"`
	TestReleaseID *uint            `json:"-" gorm:"Column:test_release_id"`
	TestDevice    *Device          `json:"-" gorm:"foreignkey:TestDeviceID"`
	TestDeviceID  *uint            `json:"test_device_id" gorm:"Column:test_device_id"`
	TestPassed    bool             `json:"test_passed" gorm:"Column:test_passed"`
	FileHash      string           `json:"file_hash" gorm:"-"`
}
