package models

// Organization model
type Organization struct {
	Model
	Name    string `json:"name" gorm:"Column:name"`
	URI     string `json:"uri" gorm:"Column:uri"`
	Active  bool   `json:"active" gorm:"Column:active"`
	Persist bool   `json:"persist" gorm:"Column:persist"`
}
