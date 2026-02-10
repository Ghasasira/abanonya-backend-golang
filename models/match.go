package models

import (
	"time"

	"gorm.io/gorm"
)

type DateMatch struct {
	gorm.Model
	UserOneID uint      `gorm:"not null;index"`
	UserTwoID uint      `gorm:"not null;index"`
	MatchedAt time.Time `gorm:"not null"`

	// Relationships
	UserOne           User               `gorm:"foreignKey:UserOneID"`
	UserTwo           User               `gorm:"foreignKey:UserTwoID"`
	MatchConversation *MatchConversation `gorm:"foreignKey:MatchID"`
}

// GetOtherUser returns the other user in the match
func (m *DateMatch) GetOtherUser(userID uint) *User {
	if m.UserOneID == userID {
		return &m.UserTwo
	}
	return &m.UserOne
}

// HasUser checks if user is part of the match
func (m *DateMatch) HasUser(userID uint) bool {
	return m.UserOneID == userID || m.UserTwoID == userID
}
