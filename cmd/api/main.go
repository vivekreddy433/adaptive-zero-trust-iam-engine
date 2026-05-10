package main

import (
	"github.com/gin-contrib/cors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/audit"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/auth"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/db"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/risk"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/users"
)

func main() {
	_ = godotenv.Load()

	db.ConnectDB()
	db.RunMigrations()

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:63342"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "adaptive-zero-trust-iam-engine",
		})
	})

	router.POST("/signup", users.Signup)
	router.POST("/admin/signup", users.AdminSignup)
	router.POST("/login", users.Login)

	router.GET("/profile", auth.AuthMiddleware(), users.Profile)
	router.GET("/admin/dashboard", auth.AuthMiddleware(), auth.RequireRole("ADMIN"), users.AdminDashboard)

	router.POST("/access/decision", auth.AuthMiddleware(), risk.AccessDecisionHandler)
	router.GET("/audit/logs", auth.AuthMiddleware(), auth.RequireRole("ADMIN"), audit.GetAuditLogs)

	log.Println("Server running on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
