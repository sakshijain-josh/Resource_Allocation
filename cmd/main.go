package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/joshsoftware/resource-allocator/config"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using system environment variables")
	}

	// Get server configuration
	port := getEnv("SERVER_PORT", "8080")
	ginMode := getEnv("GIN_MODE", "debug")

	// Set Gin mode
	gin.SetMode(ginMode)

	// Connect to database
	if err := config.ConnectDatabase(); err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Run migrations
	db := config.GetDB()
	if err := config.MigrateDatabase(db); err != nil {
		log.Fatalf("❌ Failed to run migrations: %v", err)
	}

	// Seed database (optional)
	if err := config.SeedDatabase(db); err != nil {
		log.Printf("⚠️  Failed to seed database: %v", err)
	}

	// Initialize Gin router
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":   "ok",
			"message":  "Smart Resource Allocator API is running",
			"database": "connected",
		})
	})

	// API v1 routes (will be implemented in phases)
	v1 := router.Group("/api/v1")
	{
		// Authentication routes (Phase 2)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 2"})
			})
			auth.POST("/login", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 2"})
			})
			auth.POST("/logout", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 2"})
			})
		}

		// Resource routes (Phase 3)
		resources := v1.Group("/resources")
		{
			resources.GET("", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 3"})
			})
			resources.GET("/:id", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 3"})
			})
			resources.GET("/:id/availability", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 5"})
			})
		}

		// Booking routes (Phase 4)
		bookings := v1.Group("/bookings")
		{
			bookings.GET("", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 4"})
			})
			bookings.POST("", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 4"})
			})
			bookings.GET("/:id", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 4"})
			})
		}

		// Admin routes (Phase 6)
		admin := v1.Group("/admin")
		{
			admin.GET("/dashboard", func(c *gin.Context) {
				c.JSON(501, gin.H{"message": "Not implemented yet - Phase 10"})
			})
		}
	}

	// Start server
	address := fmt.Sprintf(":%s", port)
	log.Printf("🚀 Starting server on %s in %s mode", address, ginMode)
	log.Printf("📊 Health check: http://localhost%s/health", address)
	log.Printf("📚 API Base: http://localhost%s/api/v1", address)

	if err := router.Run(address); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
