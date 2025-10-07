package migrations

import (
	"gorm.io/gorm"
)

// Migration model
type Migration struct {
	Number   uint `gorm:"primary_key"`
	Name     string
	Forwards func(db *gorm.DB) (err error) `gorm:"-"`
}

// Migrations array
var Migrations []*Migration
