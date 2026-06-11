package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`
	Role     string `gorm:"default:'admin'" json:"role"`
}

type Profile struct {
	gorm.Model
	Name        string `json:"name"`
	Title       string `json:"title"`
	Bio         string `json:"bio"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Location    string `json:"location"`
	Github      string `json:"github"`
	LinkedIn    string `json:"linkedin"`
	Website     string `json:"website"`
	AvatarURL   string `json:"avatar_url"`
	CVFile      string `json:"cv_file"`
	Skills      string `json:"skills"` // JSON string array
	YearsExp    int    `json:"years_exp"`
	TechStack   string `json:"tech_stack"`  // JSON string array
	Experiences string `json:"experiences"` // JSON string of experience objects
}

type Portfolio struct {
	gorm.Model
	Title       string `json:"title"`
	Description string `json:"description"`
	TechStack   string `json:"tech_stack"` // JSON string array
	ImageURL    string `json:"image_url"`
	ProjectURL  string `json:"project_url"`
	GithubURL   string `json:"github_url"`
	Category    string `json:"category"`
	Featured    bool   `json:"featured"`
	Order       int    `json:"order"`
}

type Article struct {
	gorm.Model
	Title       string     `json:"title"`
	Slug        string     `gorm:"uniqueIndex" json:"slug"`
	Excerpt     string     `json:"excerpt"`
	Content     string     `json:"content"`
	CoverImage  string     `json:"cover_image"`
	Tags        string     `json:"tags"` // JSON string array
	Published   bool       `json:"published"`
	PublishedAt *time.Time `json:"published_at"`
	ViewCount   int        `json:"view_count"`
}
