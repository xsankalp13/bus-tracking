package service

import (
	"bus-tracker/internal/models"
	"bus-tracker/internal/repository"
	"errors"
)

func CreateBus(req models.CreateBusRequest) error {
	if req.Name == "" || req.DeviceID == "" {
		return errors.New("name and device_id required")
	}

	return repository.CreateBus(req)

}

func GetAllBuses() ([]models.Bus, error) {
	return repository.GetAllBuses()
}
