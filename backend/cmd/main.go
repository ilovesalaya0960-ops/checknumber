package main

import (
	"mobile-subscription-api/config"
	"mobile-subscription-api/routes"
	"mobile-subscription-api/services"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	// Try to load .env from parent directory first
	err := godotenv.Load("../.env")
	if err != nil {
		// Try to load .env from current directory
		err = godotenv.Load()
		if err != nil {
			log.Println("No .env file found")
		}
	}

	config.ConnectDB()

	app := fiber.New(fiber.Config{
		Prefork: false,
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "*",
	}))

	routes.SetupRoutes(app)

	services.StartNotificationScheduler()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}