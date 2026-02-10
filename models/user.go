package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name               string `gorm:"not null"`
	Email              string `gorm:"unique;not null"`
	Password           string `gorm:"not null"`
	Gender             string `gorm:"type:varchar(50)"`
	Location           string `gorm:"type:varchar(255)"`
	Age                int
	Work               string   `gorm:"type:varchar(255)"`
	Education          string   `gorm:"type:varchar(255)"`
	ReasonOnApp        string   `gorm:"type:text"`
	Biography          string   `gorm:"type:text"`
	Languages          []string `gorm:"type:json"`
	Height             float32
	DrinkingHabits     string   `gorm:"type:varchar(100)"`
	Pets               string   `gorm:"type:varchar(100)"`
	RelationshipStatus string   `gorm:"type:varchar(100)"`
	StarSign           string   `gorm:"type:varchar(50)"`
	Interests          []string `gorm:"type:json"`
	ProfilePhoto       string   `gorm:"type:varchar(500)"`
	LastSeen           time.Time
	IsOnline           bool           `gorm:"default:false"`
	DeletedAt          gorm.DeletedAt `gorm:"index"`

	// Relationships
	ProfilePhotos []ProfilePhoto `gorm:"foreignKey:UserID"`
	Likes         []Like         `gorm:"foreignKey:LikerID"`
	LikedBy       []Like         `gorm:"foreignKey:LikedID"`
	Passes        []Pass         `gorm:"foreignKey:UserID"`
	Matches       []DateMatch    `gorm:"foreignKey:UserOneID"`
	Messages      []Message      `gorm:"foreignKey:SenderID"`
}

// HasLiked checks if user has liked another user
func (u *User) HasLiked(userID uint, db *gorm.DB) bool {
	var count int64
	db.Model(&Like{}).Where("liker_id = ? AND liked_id = ?", u.ID, userID).Count(&count)
	return count > 0
}

// HasBeenLikedBy checks if user has been liked by another user
func (u *User) HasBeenLikedBy(userID uint, db *gorm.DB) bool {
	var count int64
	db.Model(&Like{}).Where("liker_id = ? AND liked_id = ?", userID, u.ID).Count(&count)
	return count > 0
}

// HasPassed checks if user has passed another user
func (u *User) HasPassed(userID uint, db *gorm.DB) bool {
	var count int64
	db.Model(&Pass{}).Where("user_id = ? AND passed_user_id = ?", u.ID, userID).Count(&count)
	return count > 0
}

// IsMatchedWith checks if user is matched with another user
func (u *User) IsMatchedWith(userID uint, db *gorm.DB) bool {
	var count int64
	db.Model(&DateMatch{}).
		Where("(user_one_id = ? AND user_two_id = ?) OR (user_one_id = ? AND user_two_id = ?)",
			u.ID, userID, userID, u.ID).
		Count(&count)
	return count > 0
}

// GetMatchWith returns the match with another user
func (u *User) GetMatchWith(userID uint, db *gorm.DB) *DateMatch {
	var match DateMatch
	db.Where("(user_one_id = ? AND user_two_id = ?) OR (user_one_id = ? AND user_two_id = ?)",
		u.ID, userID, userID, u.ID).
		First(&match)
	return &match
}

// UpdateOnlineStatus updates user's online status
func (u *User) UpdateOnlineStatus(isOnline bool, db *gorm.DB) error {
	u.IsOnline = isOnline
	u.LastSeen = time.Now()
	return db.Save(u).Error
}
