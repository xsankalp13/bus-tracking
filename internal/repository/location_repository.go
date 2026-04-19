package repository

import (
	"context"

	"bus-tracker/internal/cache"
	"bus-tracker/internal/db"
	"bus-tracker/internal/models"
	"encoding/json"
	"time"
)

func UpsertLocation(req models.LocationRequest) error {
	// Save to DB
	_, err := db.DB.Exec(
		context.Background(),
		`
		INSERT INTO bus_locations_latest (device_id, latitude, longitude, timestamp)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (device_id)
		DO UPDATE SET
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			timestamp = EXCLUDED.timestamp
		`,
		req.DeviceID,
		req.Latitude,
		req.Longitude,
		req.Timestamp,
	)

	if err != nil {
		return err
	}

	// Save to Redis
	loc := models.Location{
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Timestamp: req.Timestamp,
	}

	data, _ := json.Marshal(loc)

	cache.RDB.Set(context.Background(),
		"bus:"+req.DeviceID,
		data,
		15*time.Second,
	)

	return nil

}

func GetLocation(deviceID string) (*models.Location, error) {

	// 1. Try Redis
	val, err := cache.RDB.Get(context.Background(), "bus:"+deviceID).Result()
	if err == nil {
		var loc models.Location
		json.Unmarshal([]byte(val), &loc)
		return &loc, nil
	}

	// 2. Fallback to DB
	var loc models.Location

	err = db.DB.QueryRow(
		context.Background(),
		`SELECT latitude, longitude, timestamp FROM bus_locations_latest WHERE device_id=$1`,
		deviceID,
	).Scan(&loc.Latitude, &loc.Longitude, &loc.Timestamp)

	if err != nil {
		return nil, err
	}

	return &loc, nil

}
