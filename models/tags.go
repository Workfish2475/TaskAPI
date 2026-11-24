package models

type Tag struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"not null;uniqueIndex" json:"name"`
	Color string `json:"color"` // Hex color code, e.g., "#FF0000"
}
