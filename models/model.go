package models

import (
	"time"
)

// Model is the AbstractModel
type Model struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	CreatedAt time.Time `json:"created_at" gorm:"Column:created_at"`
	UpdatedAt time.Time `json:"updated_at" gorm:"Column:updated_at"`
}
