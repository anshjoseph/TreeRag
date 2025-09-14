package repository

import "time"

type Node struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DocID     uint      `gorm:"index" json:"docid"` // Foreign key to Document
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}
