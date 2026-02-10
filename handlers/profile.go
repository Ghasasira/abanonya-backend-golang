// internal/handlers/profile.go
package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ghasasira/abanonya_back/models"
	"github.com/ghasasira/abanonya_back/utils"
)

type ProfileHandler struct {
	DB     *gorm.DB
	AppURL string
}

func NewProfileHandler(db *gorm.DB, appURL string) *ProfileHandler {
	return &ProfileHandler{
		DB:     db,
		AppURL: appURL,
	}
}

func (h *ProfileHandler) ShowProfile(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user models.User
	if err := h.DB.Preload("ProfilePhotos").First(&user, uint(userID)).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	utils.Success(c, "", gin.H{"user": user})
}

func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// Update fields if provided
	updateMap := make(map[string]interface{})

	if req.Name != nil {
		updateMap["name"] = *req.Name
	}
	if req.Gender != nil {
		updateMap["gender"] = *req.Gender
	}
	if req.Location != nil {
		updateMap["location"] = *req.Location
	}
	if req.Age != nil {
		updateMap["age"] = *req.Age
	}
	if req.Work != nil {
		updateMap["work"] = *req.Work
	}
	if req.Education != nil {
		updateMap["education"] = *req.Education
	}
	if req.ReasonOnApp != nil {
		updateMap["reason_on_app"] = *req.ReasonOnApp
	}
	if req.Biography != nil {
		updateMap["biography"] = *req.Biography
	}
	if req.Languages != nil {
		updateMap["languages"] = req.Languages
	}
	if req.Height != nil {
		updateMap["height"] = *req.Height
	}
	if req.DrinkingHabits != nil {
		updateMap["drinking_habits"] = *req.DrinkingHabits
	}
	if req.Pets != nil {
		updateMap["pets"] = *req.Pets
	}
	if req.RelationshipStatus != nil {
		updateMap["relationship_status"] = *req.RelationshipStatus
	}
	if req.StarSign != nil {
		updateMap["star_sign"] = *req.StarSign
	}
	if req.Interests != nil {
		updateMap["interests"] = req.Interests
	}

	if len(updateMap) > 0 {
		if err := h.DB.Model(&user).Updates(updateMap).Error; err != nil {
			utils.Error(c, http.StatusInternalServerError, "Failed to update profile")
			return
		}
	}

	// Reload with photos
	h.DB.Preload("ProfilePhotos").First(&user, userID)

	utils.Success(c, "Profile updated successfully", gin.H{"user": user})
}

func (h *ProfileHandler) UploadPhoto(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req UploadPhotoRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	file, err := c.FormFile("photo")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Photo file is required")
		return
	}

	// Validate file size (5MB max)
	if file.Size > 5<<20 {
		utils.Error(c, http.StatusBadRequest, "File size exceeds 5MB limit")
		return
	}

	// Validate file type
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
	}
	if !allowedExts[ext] {
		utils.Error(c, http.StatusBadRequest, "Invalid file type. Only jpg, jpeg, png, gif allowed")
		return
	}

	// Create upload directory
	uploadDir := "uploads/profile-photos"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to create upload directory")
		return
	}

	// Generate unique filename
	filename := strconv.FormatUint(uint64(userID), 10) + "_" + strconv.FormatInt(int64(file.Size), 10) + ext
	filepath := uploadDir + "/" + filename

	// Save file
	if err := c.SaveUploadedFile(file, filepath); err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to save file")
		return
	}

	// Get the highest order number
	var maxOrder int
	h.DB.Model(&models.ProfilePhoto{}).Where("user_id = ?", userID).Select("COALESCE(MAX(\"order\"), -1)").Scan(&maxOrder)

	order := maxOrder + 1
	if req.Order != nil {
		order = *req.Order
	}

	// Create photo record
	photo := models.ProfilePhoto{
		UserID:   userID,
		PhotoURL: h.AppURL + "/" + filepath,
		Order:    order,
	}

	if err := h.DB.Create(&photo).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to save photo record")
		return
	}

	utils.Success(c, "Photo uploaded successfully", gin.H{"photo": photo})
}

func (h *ProfileHandler) DeletePhoto(c *gin.Context) {
	userID := c.GetUint("user_id")
	photoIDStr := c.Param("id")

	photoID, err := strconv.ParseUint(photoIDStr, 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid photo ID")
		return
	}

	var photo models.ProfilePhoto
	if err := h.DB.First(&photo, uint(photoID)).Error; err != nil {
		utils.Error(c, http.StatusNotFound, "Photo not found")
		return
	}

	if photo.UserID != userID {
		utils.Error(c, http.StatusForbidden, "Unauthorized")
		return
	}

	// Delete file
	filepath := photo.PhotoURL[len(h.AppURL)+1:]
	if err := os.Remove(filepath); err != nil && !os.IsNotExist(err) {
		utils.Error(c, http.StatusInternalServerError, "Failed to delete file")
		return
	}

	// Delete record
	if err := h.DB.Delete(&photo).Error; err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to delete photo record")
		return
	}

	utils.Success(c, "Photo deleted successfully")
}

func (h *ProfileHandler) ReorderPhotos(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req ReorderPhotosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// Update orders in transaction
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		for _, photoOrder := range req.Photos {
			var photo models.ProfilePhoto
			if err := tx.First(&photo, photoOrder.ID).Error; err != nil {
				return err
			}

			if photo.UserID != userID {
				return gorm.ErrInvalidData
			}

			if err := tx.Model(&photo).Update("order", photoOrder.Order).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Failed to reorder photos")
		return
	}

	// Get updated photos
	var photos []models.ProfilePhoto
	h.DB.Where("user_id = ?", userID).Order("\"order\"").Find(&photos)

	utils.Success(c, "Photos reordered successfully", gin.H{"photos": photos})
}
