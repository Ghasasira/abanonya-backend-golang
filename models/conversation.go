package models

import (
	"time"

	"gorm.io/gorm"
)

type MatchConversation struct {
	gorm.Model
	MatchID       uint `gorm:"not null;uniqueIndex"`
	LastMessageAt time.Time

	// Relationships
	Match    DateMatch `gorm:"foreignKey:MatchID"`
	Messages []Message `gorm:"foreignKey:ConversationID"`
}

// UnreadMessagesCount returns count of unread messages for a user
func (c *MatchConversation) UnreadMessagesCount(userID uint, db *gorm.DB) int64 {
	var count int64
	db.Model(&Message{}).
		Where("conversation_id = ? AND sender_id != ? AND is_read = ?",
			c.ID, userID, false).
		Count(&count)
	return count
}

// GetOtherUser returns the other user in the conversation
func (c *MatchConversation) GetOtherUser(userID uint) *User {
	return c.Match.GetOtherUser(userID)
}
