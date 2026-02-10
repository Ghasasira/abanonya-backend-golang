package models

import (
	"time"

	"gorm.io/gorm"
)

type Message struct {
	gorm.Model
	ConversationID uint   `gorm:"not null;index"`
	SenderID       uint   `gorm:"not null;index"`
	Message        string `gorm:"type:text;not null"`
	IsRead         bool   `gorm:"default:false"`
	ReadAt         time.Time

	// Relationships
	MatchConversation MatchConversation `gorm:"foreignKey:ConversationID"`
	Sender            User              `gorm:"foreignKey:SenderID"`
}

// MarkAsRead marks the message as read
func (m *Message) MarkAsRead(db *gorm.DB) error {
	if !m.IsRead {
		m.IsRead = true
		m.ReadAt = time.Now()
		return db.Save(m).Error
	}
	return nil
}
