package service

import (
	"errors"

	"bus-tracker/internal/models"
	"bus-tracker/internal/repository"
)

func UpdateLocation(req models.LocationRequest) error {
	if req.DeviceID == "" {
		return errors.New("device_id required")
	}

	return repository.UpsertLocation(req)

}

func FetchLocation(deviceID string) (*models.Location, error) {
	if deviceID == "" {
		return nil, errors.New("device_id required")
	}

	return repository.GetLocation(deviceID)

}
