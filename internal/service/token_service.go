package service

import (
	"crypto/rand"
	"encoding/hex"

	"bus-tracker/internal/repository"
)

// generate random token
func GenerateToken(deviceID string) (string, error) {
	bytes := make([]byte, 8)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	token := hex.EncodeToString(bytes)

	err = repository.SaveToken(token, deviceID)
	if err != nil {
		return "", err
	}

	return token, nil

}

func GetDeviceFromToken(token string) (string, error) {
	return repository.GetDeviceIDByToken(token)
}
