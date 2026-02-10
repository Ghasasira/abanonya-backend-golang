// internal/handlers/match.go
package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ghasasira/abanonya_back/models"
	"github.com/ghasasira/abanonya_back/utils"
)

type MatchHandler struct {
	DB *gorm.DB
}

func NewMatchHandler(db *gorm.DB) *MatchHandler {
	return &MatchHandler{DB: db}
}

func (h *MatchHandler) GetMatches(c *gin.Context) {
	userID := c.GetUint("user_id")

	var matches []models.DateMatch
	if err := h.DB.Where("user_one_id = ? OR user_two_id = ?", userID, userID).
		Preload("UserOne.ProfilePhotos").
		Preload("UserTwo.ProfilePhotos").
		Order("matched_at DESC").
		Find(&matches).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch matches")
		return
	}

	response := make([]gin.H, len(matches))
	for i, match := range matches {
		otherUser := match.GetOtherUser(userID)
		response[i] = gin.H{
			"id":           match.ID,
			"matched_user": otherUser,
			"matched_at":   match.MatchedAt,
		}
	}

	utils.Success(c, "", gin.H{"matches": response})
}

func (h *MatchHandler) GetMatch(c *gin.Context) {
	userID := c.GetUint("user_id")
	matchIDStr := c.Param("id")

	matchID, err := strconv.ParseUint(matchIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid match ID")
		return
	}

	var match models.DateMatch
	if err := h.DB.Preload("UserOne.ProfilePhotos").
		Preload("UserTwo.ProfilePhotos").
		First(&match, matchID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Match not found")
		return
	}

	if !match.HasUser(userID) {
		utils.Error(c, http.StatusForbidden, "Unauthorized")
		return
	}

	otherUser := match.GetOtherUser(userID)

	utils.Success(c, "", gin.H{
		"match": gin.H{
			"id":           match.ID,
			"matched_user": otherUser,
			"matched_at":   match.MatchedAt,
		},
	})
}

func (h *MatchHandler) Unmatch(c *gin.Context) {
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

	if err := h.DB.Delete(&match).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to unmatch")
		return
	}

	utils.Success(c, "Unmatched successfully")
}
