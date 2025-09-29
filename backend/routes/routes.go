package routes

import (
	"mobile-subscription-api/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// Health check endpoint
	api.Get("/health", controllers.HealthCheck)

	// Database management endpoints
	api.Post("/backup", controllers.CreateBackup)
	api.Post("/restore", controllers.RestoreBackup)
	api.Get("/backups", controllers.ListBackups)

	subscriptions := api.Group("/subscriptions")
	subscriptions.Post("/", controllers.CreateSubscription)
	subscriptions.Get("/", controllers.GetSubscriptions)
	subscriptions.Get("/expiring", controllers.GetExpiringSoon)
	subscriptions.Get("/export", controllers.ExportSubscriptions)
	subscriptions.Get("/:id", controllers.GetSubscription)
	subscriptions.Put("/:id", controllers.UpdateSubscription)
	subscriptions.Delete("/:id", controllers.DeleteSubscription)

	api.Get("/categories", controllers.GetCategories)
	api.Get("/carriers", controllers.GetCarriers)
}