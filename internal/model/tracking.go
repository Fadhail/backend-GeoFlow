package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TrackingData represents GPS tracking data
type TrackingData struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID    string             `bson:"user_id" json:"user_id"`
	Latitude  float64            `bson:"latitude" json:"latitude"`
	Longitude float64            `bson:"longitude" json:"longitude"`
	Timestamp time.Time          `bson:"timestamp" json:"timestamp"`
	Location  bson.M             `bson:"location" json:"location"`
}

// TrackingRequest is the incoming request structure
type TrackingRequest struct {
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp string  `json:"timestamp"`
}

// GeoJSONPoint creates a GeoJSON Point format
func GeoJSONPoint(longitude, latitude float64) bson.M {
	return bson.M{
		"type":        "Point",
		"coordinates": bson.A{longitude, latitude},
	}
}
