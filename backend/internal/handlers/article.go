package handlers

import (
	"net/http"
	"portfolio/internal/models"
	"portfolio/internal/repository"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
)

func slugify(s string) string {
	s = strings.ToLower(s)
	re := regexp.MustCompile(`[^a-z0-9\s-]`)
	s = re.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return '-'
		}
		return r
	}, s)
	re2 := regexp.MustCompile(`-+`)
	s = re2.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func GetArticles(c *gin.Context) {
	var articles []models.Article
	query := repository.DB.Order("created_at desc")

	// Public only sees published
	if _, exists := c.Get("user_id"); !exists {
		query = query.Where("published = ?", true)
	}

	if tag := c.Query("tag"); tag != "" {
		query = query.Where("tags LIKE ?", "%"+tag+"%")
	}

	query.Find(&articles)
	c.JSON(http.StatusOK, gin.H{"data": articles})
}

func GetArticle(c *gin.Context) {
	slug := c.Param("slug")
	var article models.Article

	query := repository.DB.Where("slug = ?", slug)
	if _, exists := c.Get("user_id"); !exists {
		query = query.Where("published = ?", true)
	}

	if err := query.First(&article).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// Increment view count
	repository.DB.Model(&article).UpdateColumn("view_count", article.ViewCount+1)
	c.JSON(http.StatusOK, gin.H{"data": article})
}

func CreateArticle(c *gin.Context) {
	var input struct {
		Title      string `json:"title" binding:"required"`
		Excerpt    string `json:"excerpt"`
		Content    string `json:"content"`
		CoverImage string `json:"cover_image"`
		Tags       string `json:"tags"`
		Published  bool   `json:"published"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	slug := slugify(input.Title)
	// Ensure unique slug
	var count int64
	repository.DB.Model(&models.Article{}).Where("slug LIKE ?", slug+"%").Count(&count)
	if count > 0 {
		slug = slug + "-" + time.Now().Format("20060102")
	}

	article := models.Article{
		Title:      input.Title,
		Slug:       slug,
		Excerpt:    input.Excerpt,
		Content:    input.Content,
		CoverImage: input.CoverImage,
		Tags:       input.Tags,
		Published:  input.Published,
	}

	if input.Published {
		now := time.Now()
		article.PublishedAt = &now
	}

	if err := repository.DB.Create(&article).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create article"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": article})
}

func UpdateArticle(c *gin.Context) {
	id := c.Param("id")
	var article models.Article
	if err := repository.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// If publishing for first time, set published_at
	if published, ok := input["published"].(bool); ok && published && article.PublishedAt == nil {
		now := time.Now()
		input["published_at"] = now
	}

	repository.DB.Model(&article).Updates(input)
	c.JSON(http.StatusOK, gin.H{"data": article})
}

func DeleteArticle(c *gin.Context) {
	id := c.Param("id")
	var article models.Article
	if err := repository.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}
	repository.DB.Delete(&article)
	c.JSON(http.StatusOK, gin.H{"message": "Article deleted"})
}

func GetStats(c *gin.Context) {
	var portfolioCount, featuredPortfolioCount, articleCount, publishedCount, draftCount, totalViews int64
	repository.DB.Model(&models.Portfolio{}).Count(&portfolioCount)
	repository.DB.Model(&models.Portfolio{}).Where("featured = ?", true).Count(&featuredPortfolioCount)
	repository.DB.Model(&models.Article{}).Count(&articleCount)
	repository.DB.Model(&models.Article{}).Where("published = ?", true).Count(&publishedCount)
	repository.DB.Model(&models.Article{}).Where("published = ?", false).Count(&draftCount)
	repository.DB.Model(&models.Article{}).Select("COALESCE(SUM(view_count), 0)").Row().Scan(&totalViews)

	var profile models.Profile
	profileCompletion := 0
	if err := repository.DB.First(&profile).Error; err == nil {
		filledFields := 0
		fields := []string{
			profile.Name,
			profile.Title,
			profile.Bio,
			profile.Email,
			profile.Phone,
			profile.Location,
			profile.Github,
			profile.LinkedIn,
			profile.Website,
			profile.AvatarURL,
			profile.CVFile,
			profile.Skills,
			profile.TechStack,
			profile.Experiences,
		}

		for _, field := range fields {
			if field != "" {
				filledFields++
			}
		}

		profileCompletion = int(float64(filledFields) / float64(len(fields)) * 100)
	}

	c.JSON(http.StatusOK, gin.H{
		"portfolios":             portfolioCount,
		"featured_portfolios":    featuredPortfolioCount,
		"articles":               articleCount,
		"published_articles":     publishedCount,
		"draft_articles":         draftCount,
		"article_views":          totalViews,
		"profile_completion":     profileCompletion,
	})
}
