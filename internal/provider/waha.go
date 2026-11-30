package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
)

// WAHA API URL comes from env or defaults to http://waha:3000
func GetWahaURL() string {
	url := os.Getenv("WAHA_API_URL")
	if url == "" {
		return "http://localhost:3000"
	}
	return url
}

// GetWahaAPIKey gets the API key from env
func GetWahaAPIKey() string {
	return os.Getenv("WAHA_API_KEY")
}

func DoWahaRequest(method, endpoint string, payload []byte) (*http.Response, error) {
	var req *http.Request
	var err error
	if payload != nil {
		req, err = http.NewRequest(method, GetWahaURL()+endpoint, bytes.NewBuffer(payload))
	} else {
		req, err = http.NewRequest(method, GetWahaURL()+endpoint, nil)
	}
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Api-Key", GetWahaAPIKey()) // WAHA API Key auth
	
	client := &http.Client{}
	return client.Do(req)
}

// StartSession initiates the 'default' session in WAHA
func StartSession() error {
	webhookUrl := "http://backend:8080/api/wa/webhook"
	webhooks := []map[string]interface{}{
		{
			"url": webhookUrl,
			"events": []string{
				"message",
				"session.status",
			},
		},
	}

	payload := map[string]interface{}{
		"name": "default",
		"config": map[string]interface{}{
			"noweb": map[string]interface{}{
				"store": map[string]interface{}{
					"enabled":  true,
					"fullSync": true,
				},
			},
			"webhooks": webhooks,
		},
	}
	jsonPayload, _ := json.Marshal(payload)
	
	resp, err := DoWahaRequest("POST", "/api/sessions/start", jsonPayload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// GetSessionStatus returns the status of the 'default' session
func GetSessionStatus() (string, error) {
	resp, err := DoWahaRequest("GET", "/api/sessions?all=true", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	body, _ := ioutil.ReadAll(resp.Body)
	var sessions []map[string]interface{}
	if err := json.Unmarshal(body, &sessions); err != nil {
		return "", err
	}
	
	for _, s := range sessions {
		if s["name"] == "default" {
			if status, ok := s["status"].(string); ok {
				return status, nil
			}
		}
	}
	return "STOPPED", nil
}

// LogoutSession stops and logs out the session
func LogoutSession() error {
	payload := map[string]string{"name": "default"}
	jsonPayload, _ := json.Marshal(payload)
	
	resp, err := DoWahaRequest("POST", "/api/sessions/logout", jsonPayload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// Latest QR code is kept here to serve the frontend
var WAQRString string

// SendTextMessage mengirim pesan teks ke ID chat WhatsApp tujuan (nomor HP atau grup)
func SendTextMessage(chatId string, text string) error {
	if strings.HasSuffix(chatId, "@s.whatsapp.net") {
		chatId = strings.Replace(chatId, "@s.whatsapp.net", "@c.us", 1)
	}

	payload := map[string]interface{}{
		"session": "default",
		"chatId":  chatId,
		"text":    text,
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := DoWahaRequest("POST", "/api/sendText", jsonPayload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("gagal mengirim pesan melalui WAHA, status code: %d", resp.StatusCode)
	}

	return nil
}

