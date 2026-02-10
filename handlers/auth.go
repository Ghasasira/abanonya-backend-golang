// internal/handlers/auth.go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/ghasasira/abanonya_back/auth"
	"github.com/ghasasira/abanonya_back/models"
	"github.com/ghasasira/abanonya_back/utils"
)

type AuthHandler struct {
	DB        *gorm.DB
	JWTSecret string
}

func NewAuthHandler(db *gorm.DB, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		DB:        db,
		JWTSecret: jwtSecret,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := h.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		utils.Error(c, http.StatusConflict, "Email already registered")
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Convert languages and interests to JSON
	languagesJSON := req.Languages
	if languagesJSON == nil {
		languagesJSON = []string{}
	}

	interestsJSON := req.Interests
	if interestsJSON == nil {
		interestsJSON = []string{}
	}

	// Create user
	user := models.User{
		Name:               req.Name,
		Email:              req.Email,
		Password:           string(hashedPassword),
		Gender:             req.Gender,
		Location:           req.Location,
		Age:                req.Age,
		Work:               req.Work,
		Education:          req.Education,
		ReasonOnApp:        req.ReasonOnApp,
		Biography:          req.Biography,
		Languages:          languagesJSON,
		Height:             req.Height,
		DrinkingHabits:     req.DrinkingHabits,
		Pets:               req.Pets,
		RelationshipStatus: req.RelationshipStatus,
		StarSign:           req.StarSign,
		Interests:          interestsJSON,
	}

	if err := h.DB.Create(&user).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Generate JWT token
	token, err := auth.GenerateToken(user.ID, h.JWTSecret)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	// Load profile photos
	h.DB.Model(&user).Association("ProfilePhotos").Find(&user.ProfilePhotos)

	utils.Success(c, "Registration successful", gin.H{
		"user":  user,
		"token": token,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// Find user
	var user models.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		utils.Error(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		utils.Error(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Update online status
	user.UpdateOnlineStatus(true, h.DB)

	// Generate token
	token, err := auth.GenerateToken(user.ID, h.JWTSecret)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	// Load profile photos
	h.DB.Model(&user).Association("ProfilePhotos").Find(&user.ProfilePhotos)

	utils.Success(c, "Login successful", gin.H{
		"user":  user,
		"token": token,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	user.UpdateOnlineStatus(false, h.DB)

	// In JWT, we can't invalidate tokens individually without a token blacklist
	// You might want to implement token blacklisting if needed

	utils.Success(c, "Logged out successfully")
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := h.DB.Preload("ProfilePhotos").First(&user, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	utils.Success(c, "", gin.H{"user": user})
}
