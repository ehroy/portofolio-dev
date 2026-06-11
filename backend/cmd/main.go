package main

import (
	"log"
	"os"
	"portfolio/internal/handlers"
	"portfolio/internal/middleware"
	"portfolio/internal/repository"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	repository.InitDB()

	// Create upload directories
	os.MkdirAll("uploads/avatars", 0755)
	os.MkdirAll("uploads/cvs", 0755)
	os.MkdirAll("uploads/portfolios", 0755)

	r := gin.Default()

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost", "http://localhost:5173", "http://localhost:4173", "http://localhost:3000", "http://127.0.0.1", "http://127.0.0.1:5173", "http://127.0.0.1:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Disposition"},
		AllowCredentials: true,
	}))

	// Serve uploaded files
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.POST("/register", handlers.Register)
			auth.GET("/me", middleware.AuthMiddleware(), handlers.GetMe)
			auth.PUT("/change-password", middleware.AuthMiddleware(), handlers.ChangePassword)
		}

		// Public profile
		api.GET("/profile", handlers.GetProfile)
		api.GET("/cv/download", handlers.DownloadCV)

		// Admin profile
		adminProfile := api.Group("/admin/profile", middleware.AuthMiddleware())
		{
			adminProfile.PUT("", handlers.UpsertProfile)
			adminProfile.POST("/avatar", handlers.UploadAvatar)
			adminProfile.POST("/cv", handlers.UploadCV)
		}

		// Public portfolio
		api.GET("/portfolios", handlers.GetPortfolios)
		api.GET("/portfolios/:id", handlers.GetPortfolio)

		// Admin portfolio
		adminPortfolio := api.Group("/admin/portfolios", middleware.AuthMiddleware())
		{
			adminPortfolio.POST("", handlers.CreatePortfolio)
			adminPortfolio.PUT("/:id", handlers.UpdatePortfolio)
			adminPortfolio.DELETE("/:id", handlers.DeletePortfolio)
			adminPortfolio.POST("/:id/image", handlers.UploadPortfolioImage)
		}

		// Public articles
		api.GET("/articles", handlers.GetArticles)
		api.GET("/articles/:slug", handlers.GetArticle)

		// Admin articles
		adminArticles := api.Group("/admin/articles", middleware.AuthMiddleware())
		{
			adminArticles.POST("", handlers.CreateArticle)
			adminArticles.PUT("/:id", handlers.UpdateArticle)
			adminArticles.DELETE("/:id", handlers.DeleteArticle)
		}

		// Stats (admin)
		api.GET("/admin/stats", middleware.AuthMiddleware(), handlers.GetStats)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on http://localhost:%s", port)
	r.Run(":" + port)
}
