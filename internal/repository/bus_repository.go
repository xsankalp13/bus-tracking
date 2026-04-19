package repository

import (
	"bus-tracker/internal/db"
	"bus-tracker/internal/models"
	"context"
)

func CreateBus(bus models.CreateBusRequest) error {
	query := `
	INSERT INTO buses (name, device_id)
	VALUES ($1, $2)
	`

	_, err := db.DB.Exec(context.Background(), query, bus.Name, bus.DeviceID)
	return err

}

func GetAllBuses() ([]models.Bus, error) {
	query := `
	SELECT id, name, device_id, created_at
	FROM buses
	ORDER BY id DESC
	`

	rows, err := db.DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var buses []models.Bus

	for rows.Next() {
		var b models.Bus

		err := rows.Scan(&b.ID, &b.Name, &b.DeviceID, &b.CreatedAt)
		if err != nil {
			return nil, err
		}

		buses = append(buses, b)
	}

	return buses, nil

}
