package models

import "gorm.io/gorm"

type Pass struct {
	gorm.Model
	UserID       uint `gorm:"not null;index"`
	PassedUserID uint `gorm:"not null;index"`

	// Relationships
	User       User `gorm:"foreignKey:UserID"`
	PassedUser User `gorm:"foreignKey:PassedUserID"`
}
