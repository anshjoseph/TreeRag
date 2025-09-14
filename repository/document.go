package repository

import (
	"time"
)

type Document struct {
	ID        uint      `gorm:"primaryKey" json:"name"`
	Title     string    `gorm:"unique;not null" json:"title"`
	Author    string    `json:"author"` // who wrote it
	Source    string    `json:"source"` // where it came from (URL, book, etc.)
	Tags      string    `json:"tags"`   // comma-separated tags
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// One-to-many relation
	Nodes []Node `gorm:"foreignKey:DocID"`
}
