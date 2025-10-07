package models

import (
	"time"
)

// @todo should create a filetype type
const (
	// MDBFileType mdb
	MDBFileType = "mdb"
	// DDCMPFileType ddcmp
	DDCMPFileType = "ddcmp"
	// DEXFileType dex
	DEXFileType = "dex"
	// ErrrorFileType error
	ErrorFileType = "error"
	// LogFileType log
	LogFileType = "log"
	// InfoFileType info
	InfoFileType = "info"
)

// DeviceFileUpload model
type DeviceFileUpload struct {
	Model
	Device                  *Device    `json:"-" gorm:"foreignkey:DeviceID"`
	DeviceID                uint       `json:"device_id" gorm:"Column:device_id"`
	Type                    string     `json:"type" gorm:"Column:type"`
	Size                    int        `json:"size" gorm:"Column:size"`
	FilePath                string     `json:"file_path" gorm:"Column:file_path"`
	DeviceUploadComplete    bool       `json:"device_upload_complete" gorm:"Column:device_upload_complete"`
	DeviceUploadCompletedAt *time.Time `json:"device_upload_completed_at" gorm:"Column:device_upload_completed_at"`
	DeviceUploadUID         string     `json:"device_upload_uid" gorm:"Column:device_upload_uid"`
	CloudUploadComplete     bool       `json:"cloud_upload_complete" gorm:"Column:cloud_upload_complete"`
	CloudUploadUID          *string    `json:"cloud_upload_uid" gorm:"Column:cloud_upload_uid"`
	CloudUploadCompletedAt  *time.Time `json:"cloud_upload_completed_at" gorm:"Column:cloud_upload_completed_at"`
	Error                   bool       `json:"error" gorm:"Column:error"`
	ErrorMessage            string     `json:"error_message" gorm:"Column:error_message"`
}
