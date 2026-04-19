package repository

import (
	"context"

	"bus-tracker/internal/db"
)

func SaveToken(token string, deviceID string) error {
	_, err := db.DB.Exec(
		context.Background(),
		`INSERT INTO tracking_tokens (token, device_id) VALUES ($1, $2)`,
		token,
		deviceID,
	)
	return err
}

func GetDeviceIDByToken(token string) (string, error) {
	var deviceID string

	err := db.DB.QueryRow(
		context.Background(),
		`SELECT device_id FROM tracking_tokens WHERE token=$1`,
		token,
	).Scan(&deviceID)

	if err != nil {
		return "", err
	}

	return deviceID, nil

}
