package handler

import (
	"context"
	"net/http"
	"time"

	"tracker/internal/db"
	"tracker/internal/model"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// PushTracking handles POST /api/v1/tracking/push
func PushTracking(c *fiber.Ctx) error {
	var req model.TrackingRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate UserID
	if req.UserID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "user_id is required",
		})
	}

	// Parse timestamp, fallback to current UTC time
	var timestamp time.Time
	if req.Timestamp != "" {
		parsedTime, err := time.Parse(time.RFC3339, req.Timestamp)
		if err != nil {
			// Fallback to current UTC time
			timestamp = time.Now().UTC()
		} else {
			timestamp = parsedTime.UTC()
		}
	} else {
		timestamp = time.Now().UTC()
	}

	// Create TrackingData with GeoJSON
	trackingData := model.TrackingData{
		UserID:    req.UserID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Timestamp: timestamp,
		Location:  model.GeoJSONPoint(req.Longitude, req.Latitude),
	}

	// Insert to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := db.GetCollection("tracking_data")
	result, err := collection.InsertOne(ctx, trackingData)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save tracking data",
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Tracking data saved successfully",
		"id":      result.InsertedID,
	})
}

// GetHistory handles GET /api/v1/tracking/history/:userId
func GetHistory(c *fiber.Ctx) error {
	userID := c.Params("userId")

	if userID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "userId parameter is required",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := db.GetCollection("tracking_data")

	// Query with sorting
	opts := options.Find().SetSort(bson.M{"timestamp": 1})
	cursor, err := collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch history",
		})
	}
	defer cursor.Close(ctx)

	var trackingHistory []model.TrackingData
	if err := cursor.All(ctx, &trackingHistory); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to decode history",
		})
	}

	// Return empty array if no records
	if trackingHistory == nil {
		trackingHistory = []model.TrackingData{}
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"user_id": userID,
		"data":    trackingHistory,
	})
}
