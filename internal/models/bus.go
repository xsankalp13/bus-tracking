package models

import "time"

type Bus struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	DeviceID  string    `json:"device_id"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateBusRequest struct {
	Name     string `json:"name"`
	DeviceID string `json:"device_id"`
}
