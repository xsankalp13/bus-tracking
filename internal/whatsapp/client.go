package whatsapp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
)

func SendMessage(to string, message string) error {

	url := "https://graph.facebook.com/v19.0/" + os.Getenv("WHATSAPP_PHONE_ID") + "/messages"

	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":                to,
		"type":              "text",
		"text": map[string]string{
			"body": message,
		},
	}

	jsonData, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+os.Getenv("WHATSAPP_TOKEN"))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	_, err = client.Do(req)

	return err

}
