// internal/handlers/explore.go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ghasasira/abanonya_back/models"
	"github.com/ghasasira/abanonya_back/utils"
)

type ExploreHandler struct {
	DB *gorm.DB
}

func NewExploreHandler(db *gorm.DB) *ExploreHandler {
	return &ExploreHandler{DB: db}
}

func (h *ExploreHandler) Explore(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req ExploreFilterRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	limit := 20
	if req.Limit != nil {
		limit = *req.Limit
	}

	// Get current user
	var currentUser models.User
	if err := h.DB.First(&currentUser, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	// Get excluded user IDs
	var excludedIDs []uint

	// Get passed users
	var passedUserIDs []uint
	h.DB.Model(&models.Pass{}).Where("user_id = ?", userID).Pluck("passed_user_id", &passedUserIDs)

	// Get liked users
	var likedUserIDs []uint
	h.DB.Model(&models.Like{}).Where("liker_id = ?", userID).Pluck("liked_id", &likedUserIDs)

	// Get matched users
	var matchedUserIDs []uint
	h.DB.Raw(`
		SELECT CASE 
			WHEN user_one_id = ? THEN user_two_id 
			ELSE user_one_id 
		END as user_id
		FROM matches 
		WHERE user_one_id = ? OR user_two_id = ?
	`, userID, userID, userID).Pluck("user_id", &matchedUserIDs)

	// Combine all excluded IDs
	excludedIDs = append(excludedIDs, passedUserIDs...)
	excludedIDs = append(excludedIDs, likedUserIDs...)
	excludedIDs = append(excludedIDs, matchedUserIDs...)
	excludedIDs = append(excludedIDs, userID)

	// Build query
	query := h.DB.Model(&models.User{}).
		Preload("ProfilePhotos").
		Where("id NOT IN ?", excludedIDs)

	// Apply filters
	if req.MinAge != nil {
		query = query.Where("age >= ?", *req.MinAge)
	}
	if req.MaxAge != nil {
		query = query.Where("age <= ?", *req.MaxAge)
	}
	if req.Gender != nil {
		query = query.Where("gender = ?", *req.Gender)
	}
	if req.Location != nil && *req.Location != "" {
		query = query.Where("location ILIKE ?", "%"+*req.Location+"%")
	}
	if req.MinHeight != nil {
		query = query.Where("height >= ?", *req.MinHeight)
	}
	if req.MaxHeight != nil {
		query = query.Where("height <= ?", *req.MaxHeight)
	}
	if len(req.DrinkingHabits) > 0 {
		query = query.Where("drinking_habits IN ?", req.DrinkingHabits)
	}
	if len(req.Pets) > 0 {
		query = query.Where("pets IN ?", req.Pets)
	}
	if len(req.RelationshipStatus) > 0 {
		query = query.Where("relationship_status IN ?", req.RelationshipStatus)
	}
	if len(req.ReasonOnApp) > 0 {
		query = query.Where("reason_on_app IN ?", req.ReasonOnApp)
	}

	// Get all potential matches
	var potentialMatches []models.User
	if err := query.Find(&potentialMatches).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to fetch users")
		return
	}

	// Calculate compatibility scores
	type ScoredUser struct {
		User  models.User
		Score float64
	}

	scoredMatches := make([]ScoredUser, 0, len(potentialMatches))
	for _, user := range potentialMatches {
		score := calculateCompatibilityScore(currentUser, user)
		scoredMatches = append(scoredMatches, ScoredUser{
			User:  user,
			Score: score,
		})
	}

	// Sort by score (descending) and take limit
	// Simple bubble sort for demonstration
	for i := 0; i < len(scoredMatches); i++ {
		for j := i + 1; j < len(scoredMatches); j++ {
			if scoredMatches[j].Score > scoredMatches[i].Score {
				scoredMatches[i], scoredMatches[j] = scoredMatches[j], scoredMatches[i]
			}
		}
	}

	// Take top matches
	topLimit := limit
	if topLimit > len(scoredMatches) {
		topLimit = len(scoredMatches)
	}

	topMatches := make([]models.User, topLimit)
	for i := 0; i < topLimit; i++ {
		topMatches[i] = scoredMatches[i].User
	}

	utils.Success(c, "", gin.H{"users": topMatches})
}

func GetCommonInterests(user1Interests, user2Interests []string) []string {
	common := []string{}
	interestMap := make(map[string]bool)

	// Hash the first user's interests
	for _, interest := range user1Interests {
		interestMap[interest] = true
	}

	// Check second user's interests against the map
	for _, interest := range user2Interests {
		if interestMap[interest] {
			common = append(common, interest)
		}
	}

	return common
}

// Helper to check for common elements
func countCommonElements(slice1, slice2 []string) int {
	m := make(map[string]bool)
	count := 0
	for _, item := range slice1 {
		m[item] = true
	}
	for _, item := range slice2 {
		if m[item] {
			count++
		}
	}
	return count
}

func calculateCompatibilityScore(user1, user2 models.User) float64 {
	score := 0.0

	// Age proximity (max 20 points)
	ageDifference := float64(abs(int(user1.Age) - int(user2.Age)))
	ageScore := 20.0 - (ageDifference * 2)
	if ageScore > 0 {
		score += ageScore
	}

	// Location match (20 points)
	if user1.Location == user2.Location {
		score += 20
	}

	// Shared interests
	user1Interests := user1.Interests
	user2Interests := user2.Interests
	// Inside your matching handler
	common := GetCommonInterests(user1Interests, user2Interests)

	if len(common) > 0 {
		// Logic for users with common interests
		// e.g., boost their visibility in the 'Explore' feed
	}

	// Shared languages
	user1Languages := user1.Languages
	user2Languages := user2.Languages

	commonCount := countCommonElements(user1Languages, user2Languages)
	if commonCount > 0 {
		// Award 15 points if they share at least one language
		score += 15

		// Optional: Bonus +5 for every additional shared language
		if commonCount > 1 {
			score += float64((commonCount - 1) * 5)
		}
	}

	// Reason on app match (15 points)
	if user1.ReasonOnApp == user2.ReasonOnApp {
		score += 15
	}

	return score
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
