package models

import "gorm.io/gorm"

// AfterCreate hook for Match to create Conversation
func (m *DateMatch) AfterCreate(tx *gorm.DB) (err error) {
	conversation := MatchConversation{
		MatchID: m.ID,
	}
	return tx.Create(&conversation).Error
}

// AfterCreate hook for Message to update Conversation's LastMessageAt
func (m *Message) AfterCreate(tx *gorm.DB) (err error) {
	return tx.Model(&MatchConversation{}).
		Where("id = ?", m.ConversationID).
		Update("last_message_at", m.CreatedAt).
		Error
}
