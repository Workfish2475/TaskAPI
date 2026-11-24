package models

import "time"

type Task struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	Title        string `gorm:"not null" json:"title"`
	Description  string `json:"description"`
	LastModified string `json:"last_modified"`
	Priority     int    `json:"priority"`
	Color        string `json:"color"`
	Completed    bool   `json:"completed"`

	ListID uint `json:"list_id"`
	List   List `json:"list"`

	Tags []Tag `gorm:"many2many:task_tags" json:"tags"`

	StartDate *time.Time `json:"start_date"`
	DueDate   *time.Time `json:"due_date"`
}
