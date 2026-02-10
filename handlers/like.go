// internal/handlers/like.go
package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ghasasira/abanonya_back/models"
	"github.com/ghasasira/abanonya_back/utils"
)

type LikeHandler struct {
	DB *gorm.DB
}

func NewLikeHandler(db *gorm.DB) *LikeHandler {
	return &LikeHandler{DB: db}
}

func (h *LikeHandler) Like(c *gin.Context) {
	userID := c.GetUint("user_id")
	likedUserIDStr := c.Param("id")

	likedUserID, err := strconv.ParseUint(likedUserIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if userID == uint(likedUserID) {
		utils.Error(c, http.StatusBadRequest, "You cannot like yourself")
		return
	}

	// Check if already liked
	var existingLike models.Like
	if err := h.DB.Where("liker_id = ? AND liked_id = ?", userID, likedUserID).First(&existingLike).Error; err == nil {
		utils.Error(c, http.StatusBadRequest, "You have already liked this user")
		return
	}

	// Check if user exists
	var likedUser models.User
	if err := h.DB.First(&likedUser, likedUserID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	// Create the like
	like := models.Like{
		LikerID: userID,
		LikedID: uint(likedUserID),
	}

	if err := h.DB.Create(&like).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to like user")
		return
	}

	// Check for mutual like (match)
	isMatch := false
	var match *models.DateMatch

	var mutualLike models.Like
	if err := h.DB.Where("liker_id = ? AND liked_id = ?", likedUserID, userID).First(&mutualLike).Error; err == nil {
		// Create a match
		userOneID := min(userID, uint(likedUserID))
		userTwoID := max(userID, uint(likedUserID))

		match = &models.DateMatch{
			UserOneID: userOneID,
			UserTwoID: userTwoID,
			MatchedAt: like.CreatedAt,
		}

		if err := h.DB.Create(match).Error; err != nil {
			utils.Error(c, http.StatusInternalServerError, "Failed to create match")
			return
		}

		isMatch = true

		// Load match users
		h.DB.Preload("UserOne").Preload("UserTwo").First(match, match.ID)
	}

	response := gin.H{
		"message":  "User liked successfully",
		"is_match": isMatch,
	}

	if isMatch && match != nil {
		response["match"] = match
	}

	utils.Success(c, "", response)
}

func (h *LikeHandler) Unlike(c *gin.Context) {
	userID := c.GetUint("user_id")
	likedUserIDStr := c.Param("id")

	likedUserID, err := strconv.ParseUint(likedUserIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var like models.Like
	if err := h.DB.Where("liker_id = ? AND liked_id = ?", userID, likedUserID).First(&like).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "You have not liked this user")
		return
	}

	// If there's a match, delete it
	var match models.DateMatch
	if err := h.DB.Where("(user_one_id = ? AND user_two_id = ?) OR (user_one_id = ? AND user_two_id = ?)",
		userID, likedUserID, likedUserID, userID).First(&match).Error; err == nil {
		h.DB.Delete(&match)
	}

	h.DB.Delete(&like)

	utils.Success(c, "Like removed successfully")
}

func (h *LikeHandler) Pass(c *gin.Context) {
	userID := c.GetUint("user_id")
	passedUserIDStr := c.Param("id")

	passedUserID, err := strconv.ParseUint(passedUserIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if userID == uint(passedUserID) {
		utils.Error(c, http.StatusBadRequest, "You cannot pass yourself")
		return
	}

	// Check if already passed
	var existingPass models.Pass
	if err := h.DB.Where("user_id = ? AND passed_user_id = ?", userID, passedUserID).First(&existingPass).Error; err == nil {
		utils.Error(c, http.StatusBadRequest, "You have already passed this user")
		return
	}

	// Check if user exists
	var passedUser models.User
	if err := h.DB.First(&passedUser, passedUserID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	// Create pass
	pass := models.Pass{
		UserID:       userID,
		PassedUserID: uint(passedUserID),
	}

	if err := h.DB.Create(&pass).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to pass user")
		return
	}

	utils.Success(c, "User passed successfully")
}

func (h *LikeHandler) MyLikes(c *gin.Context) {
	userID := c.GetUint("user_id")

	var likes []models.Like
	if err := h.DB.Where("liker_id = ?", userID).
		Preload("Liked.ProfilePhotos").
		Order("created_at DESC").
		Find(&likes).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch likes")
		return
	}

	likedUsers := make([]models.User, len(likes))
	for i, like := range likes {
		likedUsers[i] = like.Liked
	}

	utils.Success(c, "", gin.H{"likes": likedUsers})
}

func (h *LikeHandler) WhoLikesMe(c *gin.Context) {
	userID := c.GetUint("user_id")

	var likes []models.Like
	if err := h.DB.Where("liked_id = ?", userID).
		Preload("Liker.ProfilePhotos").
		Order("created_at DESC").
		Find(&likes).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch likers")
		return
	}

	likers := make([]models.User, len(likes))
	for i, like := range likes {
		likers[i] = like.Liker
	}

	utils.Success(c, "", gin.H{"likers": likers})
}

func min(a, b uint) uint {
	if a < b {
		return a
	}
	return b
}

func max(a, b uint) uint {
	if a > b {
		return a
	}
	return b
}
