package models

import (
	"log"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&User{},
		&ProfilePhoto{},
		&Like{},
		&Pass{},
		&DateMatch{},
		&MatchConversation{},
		&Message{},
	)

	if err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	// Add foreign key constraints
	db.Exec(`
		ALTER TABLE profile_photos 
		ADD CONSTRAINT fk_profile_photos_user_id 
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
		
		ALTER TABLE likes 
		ADD CONSTRAINT fk_likes_liker_id 
		FOREIGN KEY (liker_id) REFERENCES users(id) ON DELETE CASCADE,
		ADD CONSTRAINT fk_likes_liked_id 
		FOREIGN KEY (liked_id) REFERENCES users(id) ON DELETE CASCADE;
		
		ALTER TABLE passes 
		ADD CONSTRAINT fk_passes_user_id 
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		ADD CONSTRAINT fk_passes_passed_user_id 
		FOREIGN KEY (passed_user_id) REFERENCES users(id) ON DELETE CASCADE;
		
		ALTER TABLE matches 
		ADD CONSTRAINT fk_matches_user_one_id 
		FOREIGN KEY (user_one_id) REFERENCES users(id) ON DELETE CASCADE,
		ADD CONSTRAINT fk_matches_user_two_id 
		FOREIGN KEY (user_two_id) REFERENCES users(id) ON DELETE CASCADE;
		
		ALTER TABLE conversations 
		ADD CONSTRAINT fk_conversations_match_id 
		FOREIGN KEY (match_id) REFERENCES matches(id) ON DELETE CASCADE;
		
		ALTER TABLE messages 
		ADD CONSTRAINT fk_messages_conversation_id 
		FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
		ADD CONSTRAINT fk_messages_sender_id 
		FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE;
	`)
}
