package handlers

import (
	"net/http"
	"path/filepath"
	"portfolio/internal/models"
	"portfolio/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
)

func GetProfile(c *gin.Context) {
	var profile models.Profile
	result := repository.DB.First(&profile)
	if result.Error != nil {
		c.JSON(http.StatusOK, gin.H{"data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": profile})
}

func UpsertProfile(c *gin.Context) {
	var input struct {
		Name        string `json:"name"`
		Title       string `json:"title"`
		Bio         string `json:"bio"`
		Email       string `json:"email"`
		Phone       string `json:"phone"`
		Location    string `json:"location"`
		Github      string `json:"github"`
		LinkedIn    string `json:"linkedin"`
		Website     string `json:"website"`
		Skills      string `json:"skills"`
		YearsExp    int    `json:"years_exp"`
		TechStack   string `json:"tech_stack"`
		Experiences string `json:"experiences"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var profile models.Profile
	result := repository.DB.First(&profile)

	if result.Error != nil {
		// Create new
		profile = models.Profile{
			Name:     input.Name,
			Title:    input.Title,
			Bio:      input.Bio,
			Email:    input.Email,
			Phone:    input.Phone,
			Location: input.Location,
			Github:   input.Github,
			LinkedIn: input.LinkedIn,
			Website:  input.Website,
			Skills:      input.Skills,
			YearsExp:    input.YearsExp,
			TechStack:   input.TechStack,
			Experiences: input.Experiences,
		}
		repository.DB.Create(&profile)
	} else {
		// Update existing
		repository.DB.Model(&profile).Updates(models.Profile{
			Name:     input.Name,
			Title:    input.Title,
			Bio:      input.Bio,
			Email:    input.Email,
			Phone:    input.Phone,
			Location: input.Location,
			Github:   input.Github,
			LinkedIn: input.LinkedIn,
			Website:  input.Website,
			Skills:      input.Skills,
			YearsExp:    input.YearsExp,
			TechStack:   input.TechStack,
			Experiences: input.Experiences,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": profile, "message": "Profile updated"})
}

func UploadAvatar(c *gin.Context) {
	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	ext := filepath.Ext(file.Filename)
	filename := "avatar_" + time.Now().Format("20060102150405") + ext
	path := "uploads/avatars/" + filename

	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	var profile models.Profile
	repository.DB.First(&profile)
	repository.DB.Model(&profile).Update("avatar_url", "/uploads/avatars/"+filename)

	c.JSON(http.StatusOK, gin.H{"avatar_url": "/uploads/avatars/" + filename})
}

func UploadCV(c *gin.Context) {
	file, err := c.FormFile("cv")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	ext := filepath.Ext(file.Filename)
	filename := "cv_" + time.Now().Format("20060102150405") + ext
	path := "uploads/cvs/" + filename

	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	var profile models.Profile
	repository.DB.First(&profile)
	repository.DB.Model(&profile).Update("cv_file", "/uploads/cvs/"+filename)

	c.JSON(http.StatusOK, gin.H{"cv_file": "/uploads/cvs/" + filename})
}

func DownloadCV(c *gin.Context) {
	var profile models.Profile
	if err := repository.DB.First(&profile).Error; err != nil || profile.CVFile == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "CV not found"})
		return
	}

	// Strip leading slash from path
	filePath := "." + profile.CVFile
	c.Header("Content-Disposition", "attachment; filename=CV.pdf")
	c.File(filePath)
}
