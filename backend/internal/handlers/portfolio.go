package handlers

import (
	"net/http"
	"path/filepath"
	"portfolio/internal/models"
	"portfolio/internal/repository"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetPortfolios(c *gin.Context) {
	var portfolios []models.Portfolio
	query := repository.DB.Order("\"order\" asc, created_at desc")

	if featured := c.Query("featured"); featured == "true" {
		query = query.Where("featured = ?", true)
	}
	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}

	query.Find(&portfolios)
	c.JSON(http.StatusOK, gin.H{"data": portfolios})
}

func GetPortfolio(c *gin.Context) {
	id := c.Param("id")
	var portfolio models.Portfolio
	if err := repository.DB.First(&portfolio, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Portfolio not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": portfolio})
}

func CreatePortfolio(c *gin.Context) {
	var input struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		TechStack   string `json:"tech_stack"`
		ProjectURL  string `json:"project_url"`
		GithubURL   string `json:"github_url"`
		Category    string `json:"category"`
		Featured    bool   `json:"featured"`
		Order       int    `json:"order"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	portfolio := models.Portfolio{
		Title:       input.Title,
		Description: input.Description,
		TechStack:   input.TechStack,
		ProjectURL:  input.ProjectURL,
		GithubURL:   input.GithubURL,
		Category:    input.Category,
		Featured:    input.Featured,
		Order:       input.Order,
	}

	if err := repository.DB.Create(&portfolio).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create portfolio"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": portfolio})
}

func UpdatePortfolio(c *gin.Context) {
	id := c.Param("id")
	var portfolio models.Portfolio
	if err := repository.DB.First(&portfolio, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Portfolio not found"})
		return
	}

	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	repository.DB.Model(&portfolio).Updates(input)
	c.JSON(http.StatusOK, gin.H{"data": portfolio})
}

func DeletePortfolio(c *gin.Context) {
	id := c.Param("id")
	var portfolio models.Portfolio
	if err := repository.DB.First(&portfolio, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Portfolio not found"})
		return
	}
	repository.DB.Delete(&portfolio)
	c.JSON(http.StatusOK, gin.H{"message": "Portfolio deleted"})
}

func UploadPortfolioImage(c *gin.Context) {
	id := c.Param("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	ext := filepath.Ext(file.Filename)
	filename := "portfolio_" + strconv.Itoa(idInt) + "_" + time.Now().Format("20060102150405") + ext
	path := "uploads/portfolios/" + filename

	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	repository.DB.Model(&models.Portfolio{}).Where("id = ?", id).Update("image_url", "/uploads/portfolios/"+filename)
	c.JSON(http.StatusOK, gin.H{"image_url": "/uploads/portfolios/" + filename})
}
