package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"university-system/handler"
	"university-system/infra"
	"university-system/models"
	"university-system/repository"
	"university-system/routes"
	"university-system/service"
)

func main() {
	cfg, err := infra.LoadConfig()
	if err != nil {
		log.Fatalf("configuration failed: %v", err)
	}
	db := infra.Connect(cfg)
	if err := db.AutoMigrate(
		&models.User{}, &models.Student{}, &models.Faculty{},
		&models.Department{}, &models.Program{}, &models.Course{},
		&models.Enrollment{}, &models.Lecturer{}, &models.AcademicYear{},
		&models.Semester{}, &models.Attendance{}, &models.FeeInvoice{},
		&models.Payment{}, &models.Book{}, &models.Announcement{},
	); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	seedAdmin(db, cfg)

	repository := &repository.Repository{DB: db}
	auth := &service.AuthService{Repo: repository, Cfg: cfg}
	university := &service.UniversityService{DB: db}
	api := &handler.API{Auth: auth, University: university, DB: db}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	routes.RegisterRoutes(r, cfg, api)

	log.Printf("University Management API listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

func seedAdmin(db *gorm.DB, cfg infra.Config) {
	email := os.Getenv("BOOTSTRAP_ADMIN_EMAIL")
	password := os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")
	if email == "" || password == "" {
		return
	}
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("cannot hash bootstrap password: %v", err)
		return
	}
	admin := models.User{
		Email: email, Password: string(hash), FirstName: "System",
		LastName: "Administrator", Role: "SUPER_ADMIN", Active: true,
	}
	if err := db.Create(&admin).Error; err != nil {
		log.Printf("cannot seed admin: %v", err)
	}
}
