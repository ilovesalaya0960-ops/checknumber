package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"mobile-subscription-api/config"
	"mobile-subscription-api/models"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// HealthCheck provides a health check endpoint
func HealthCheck(c *fiber.Ctx) error {
	// Check database connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := config.Database.Client().Ping(ctx, nil)
	if err != nil {
		return c.Status(503).JSON(fiber.Map{
			"status":  "unhealthy",
			"message": "Database connection failed",
			"error":   err.Error(),
		})
	}

	// Check collections
	collections, err := config.Database.ListCollectionNames(ctx, bson.D{})
	if err != nil {
		return c.Status(503).JSON(fiber.Map{
			"status":  "unhealthy",
			"message": "Failed to list collections",
			"error":   err.Error(),
		})
	}

	// Count subscriptions
	count, err := config.Database.Collection("subscriptions").CountDocuments(ctx, bson.D{})
	if err != nil {
		return c.Status(503).JSON(fiber.Map{
			"status":  "unhealthy",
			"message": "Failed to count subscriptions",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status":      "healthy",
		"timestamp":   time.Now(),
		"database":    "connected",
		"collections": collections,
		"total_subscriptions": count,
		"version":     "1.0.0",
	})
}

// CreateBackup creates a backup of the database
func CreateBackup(c *fiber.Ctx) error {
	// Create backup directory if it doesn't exist
	backupDir := "./backups"
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create backup directory",
		})
	}

	// Generate backup filename with timestamp
	timestamp := time.Now().Format("20060102_150405")
	backupFile := filepath.Join(backupDir, fmt.Sprintf("backup_%s.json", timestamp))

	// Get all subscriptions
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cursor, err := config.Database.Collection("subscriptions").Find(ctx, bson.D{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch subscriptions for backup",
		})
	}
	defer cursor.Close(ctx)

	var subscriptions []models.Subscription
	if err = cursor.All(ctx, &subscriptions); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to decode subscriptions",
		})
	}

	// Create backup data structure
	backupData := fiber.Map{
		"created_at":     time.Now(),
		"version":        "1.0.0",
		"total_records":  len(subscriptions),
		"subscriptions":  subscriptions,
	}

	// Write to file
	file, err := os.Create(backupFile)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create backup file",
		})
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(backupData); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to write backup data",
		})
	}

	return c.JSON(fiber.Map{
		"message":       "Backup created successfully",
		"backup_file":   backupFile,
		"records_count": len(subscriptions),
		"created_at":    time.Now(),
	})
}

// RestoreBackup restores the database from a backup file
func RestoreBackup(c *fiber.Ctx) error {
	// Get the backup filename from request
	var request struct {
		BackupFile string `json:"backup_file"`
		Overwrite  bool   `json:"overwrite"` // Whether to overwrite existing data
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request format",
		})
	}

	if request.BackupFile == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "backup_file is required",
		})
	}

	// Check if backup file exists
	backupPath := filepath.Join("./backups", request.BackupFile)
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{
			"error": "Backup file not found",
		})
	}

	// Read backup file
	file, err := os.Open(backupPath)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to open backup file",
		})
	}
	defer file.Close()

	var backupData struct {
		CreatedAt     time.Time             `json:"created_at"`
		Version       string                `json:"version"`
		TotalRecords  int                   `json:"total_records"`
		Subscriptions []models.Subscription `json:"subscriptions"`
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&backupData); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to decode backup file",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	collection := config.Database.Collection("subscriptions")

	// If overwrite is true, drop existing collection
	if request.Overwrite {
		if err := collection.Drop(ctx); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Failed to drop existing collection",
			})
		}
	}

	// Insert backup data
	if len(backupData.Subscriptions) > 0 {
		documents := make([]interface{}, len(backupData.Subscriptions))
		for i, sub := range backupData.Subscriptions {
			documents[i] = sub
		}

		opts := options.InsertMany().SetOrdered(false)
		result, err := collection.InsertMany(ctx, documents, opts)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Failed to insert backup data",
			})
		}

		return c.JSON(fiber.Map{
			"message":         "Restore completed successfully",
			"restored_count":  len(result.InsertedIDs),
			"backup_created":  backupData.CreatedAt,
			"backup_version":  backupData.Version,
			"overwrite_mode":  request.Overwrite,
		})
	}

	return c.JSON(fiber.Map{
		"message": "No data to restore",
	})
}

// ListBackups lists all available backup files
func ListBackups(c *fiber.Ctx) error {
	backupDir := "./backups"

	// Check if backup directory exists
	if _, err := os.Stat(backupDir); os.IsNotExist(err) {
		return c.JSON(fiber.Map{
			"backups": []interface{}{},
			"message": "No backup directory found",
		})
	}

	files, err := os.ReadDir(backupDir)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to read backup directory",
		})
	}

	var backups []fiber.Map
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			info, err := file.Info()
			if err != nil {
				continue
			}

			backups = append(backups, fiber.Map{
				"filename":   file.Name(),
				"size":       info.Size(),
				"created_at": info.ModTime(),
			})
		}
	}

	return c.JSON(fiber.Map{
		"backups": backups,
		"total":   len(backups),
	})
}