// internal/handlers/chat.go
package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ghasasira/abanonya_back/models"
	"github.com/ghasasira/abanonya_back/utils"
)

type ChatHandler struct {
	DB *gorm.DB
}

func NewChatHandler(db *gorm.DB) *ChatHandler {
	return &ChatHandler{DB: db}
}

func (h *ChatHandler) GetConversations(c *gin.Context) {
	userID := c.GetUint("user_id")

	var conversations []models.MatchConversation
	if err := h.DB.
		Joins("JOIN matches ON matches.id = conversations.match_id").
		Where("matches.user_one_id = ? OR matches.user_two_id = ?", userID, userID).
		Preload("Match.UserOne.ProfilePhotos").
		Preload("Match.UserTwo.ProfilePhotos").
		Order("conversations.last_message_at DESC").
		Find(&conversations).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch conversations")
		return
	}

	response := make([]gin.H, len(conversations))
	for i, conv := range conversations {
		// Get latest message
		var latestMessage models.Message
		h.DB.Where("conversation_id = ?", conv.ID).Order("created_at DESC").First(&latestMessage)

		// Get unread count
		unreadCount := conv.UnreadMessagesCount(userID, h.DB)

		// Get other user
		otherUser := conv.GetOtherUser(userID)

		response[i] = gin.H{
			"id":              conv.ID,
			"other_user":      otherUser,
			"last_message":    latestMessage,
			"unread_count":    unreadCount,
			"last_message_at": conv.LastMessageAt,
		}
	}

	utils.Success(c, "", gin.H{"conversations": response})
}

func (h *ChatHandler) GetConversation(c *gin.Context) {
	userID := c.GetUint("user_id")
	convIDStr := c.Param("id")

	convID, err := strconv.ParseUint(convIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	var conversation models.MatchConversation
	if err := h.DB.Preload("Match").
		First(&conversation, convID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Conversation not found")
		return
	}

	if !conversation.Match.HasUser(userID) {
		utils.Error(c, http.StatusForbidden, "Unauthorized")
		return
	}

	// Get messages
	var messages []models.Message
	if err := h.DB.Where("conversation_id = ?", conversation.ID).
		Preload("Sender").
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch messages")
		return
	}

	otherUser := conversation.GetOtherUser(userID)

	utils.Success(c, "", gin.H{
		"conversation": gin.H{
			"id":         conversation.ID,
			"other_user": otherUser,
			"messages":   messages,
		},
	})
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	userID := c.GetUint("user_id")
	convIDStr := c.Param("id")

	convID, err := strconv.ParseUint(convIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	var conversation models.MatchConversation
	if err := h.DB.Preload("Match").
		First(&conversation, convID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Conversation not found")
		return
	}

	if !conversation.Match.HasUser(userID) {
		utils.Error(c, http.StatusForbidden, "Unauthorized")
		return
	}

	// Create message
	message := models.Message{
		ConversationID: conversation.ID,
		SenderID:       userID,
		Message:        req.Message,
		IsRead:         false,
	}

	if err := h.DB.Create(&message).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to send message")
		return
	}

	// Update conversation's last message time
	h.DB.Model(&conversation).Update("last_message_at", message.CreatedAt)

	// Load sender
	h.DB.Preload("Sender").First(&message, message.ID)

	// Here you would broadcast via WebSocket
	// websocket.BroadcastMessage(message)

	utils.Success(c, "Message sent", gin.H{"message": message})
}

func (h *ChatHandler) MarkAsRead(c *gin.Context) {
	userID := c.GetUint("user_id")
	convIDStr := c.Param("id")

	convID, err := strconv.ParseUint(convIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	var conversation models.MatchConversation
	if err := h.DB.Preload("Match").
		First(&conversation, convID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Conversation not found")
		return
	}

	if !conversation.Match.HasUser(userID) {
		utils.Error(c, http.StatusForbidden, "Unauthorized")
		return
	}

	// Mark all unread messages from other user as read
	result := h.DB.Model(&models.Message{}).
		Where("conversation_id = ? AND sender_id != ? AND is_read = ?",
			conversation.ID, userID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": gorm.Expr("NOW()"),
		})

	if result.Error != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to mark messages as read")
		return
	}

	utils.Success(c, "Messages marked as read")
}

func (h *ChatHandler) GetConversationByMatch(c *gin.Context) {
	userID := c.GetUint("user_id")
	matchIDStr := c.Param("id")

	matchID, err := strconv.ParseUint(matchIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid match ID")
		return
	}

	var match models.DateMatch
	if err := h.DB.First(&match, matchID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Match not found")
		return
	}

	if !match.HasUser(userID) {
		utils.Error(c, http.StatusForbidden, "Unauthorized")
		return
	}

	var conversation models.MatchConversation
	if err := h.DB.Where("match_id = ?", match.ID).First(&conversation).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Conversation not found")
		return
	}

	// Reuse GetConversation logic
	c.Params = []gin.Param{{Key: "id", Value: strconv.FormatUint(uint64(conversation.ID), 10)}}
	h.GetConversation(c)
}
