package config

import (
	"log"

	"github.com/joshsoftware/resource-allocator/internal/domain"
	"gorm.io/gorm"
)

// MigrateDatabase runs auto-migration for all models
func MigrateDatabase(db *gorm.DB) error {
	log.Println("🔄 Running database migrations...")

	// Run auto-migration for all models in correct order
	err := db.AutoMigrate(
		// Users and auth
		&domain.User{},
		&domain.BlacklistedToken{},

		// Resources (base + details)
		&domain.Resource{},
		&domain.MeetingRoomDetail{},
		&domain.DeviceDetail{},

		// Bookings
		&domain.Booking{},

		// Audit logs
		&domain.AuditLog{},
	)

	if err != nil {
		return err
	}

	log.Println("✅ Database migrations completed successfully")
	return nil
}

// SeedDatabase seeds initial data (optional)
func SeedDatabase(db *gorm.DB) error {
	log.Println("🌱 Seeding database...")

	// Check if users already exist
	var count int64
	db.Model(&domain.User{}).Count(&count)
	if count > 0 {
		log.Println("⏭️  Database already seeded, skipping...")
		return nil
	}

	// TODO: Add seed data here if needed
	// For now, we'll skip seeding - admins can create users via API

	log.Println("✅ Database seeding completed")
	return nil
}
