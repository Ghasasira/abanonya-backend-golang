package models

import "gorm.io/gorm"

type Like struct {
	gorm.Model
	LikerID uint `gorm:"not null;index"`
	LikedID uint `gorm:"not null;index"`

	// Relationships
	Liker User `gorm:"foreignKey:LikerID"`
	Liked User `gorm:"foreignKey:LikedID"`
}
