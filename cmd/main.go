package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tracker/internal/db"
	"tracker/internal/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// MongoDB URI
	mongoURI := os.Getenv("MONGO_URI")

	// Initialize MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.Init(ctx, mongoURI); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "GeoFlow Tracker API",
	})

	// CORS Middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Content-Type,Authorization",
	}))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"time":   time.Now().UTC(),
		})
	})

	// API Routes
	api := app.Group("/api/v1")

	tracking := api.Group("/tracking")
	tracking.Post("/push", handler.PushTracking)
	tracking.Get("/history/:userId", handler.GetHistory)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		fmt.Println("\nShutting down server...")
		if err := app.Shutdown(); err != nil {
			log.Printf("Error during shutdown: %v", err)
		}

		if err := db.Close(context.Background()); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Start server
	port := ":8080"
	log.Printf("Starting server on %s", port)
	if err := app.Listen(port); err != nil && err.Error() != "shutdown" {
		log.Fatalf("Server error: %v", err)
	}
}
