package models

import "gorm.io/gorm"

type ProfilePhoto struct {
	gorm.Model
	UserID   uint   `gorm:"not null;index"`
	PhotoURL string `gorm:"type:varchar(500);not null"`
	Order    int    `gorm:"default:0"`

	// Relationship
	User User `gorm:"foreignKey:UserID"`
}
