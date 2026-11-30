package handler

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"bot_be/internal/provider"
	"bot_be/internal/service"
	"bot_be/internal/wshub"

	"github.com/gofiber/fiber/v2"
)

var recentMsgIDs sync.Map

func init() {
	// Periodic cleanup of cached message IDs older than 10 minutes to prevent memory leak
	go func() {
		for {
			time.Sleep(10 * time.Minute)
			now := time.Now()
			recentMsgIDs.Range(func(key, val interface{}) bool {
				if t, ok := val.(time.Time); ok && now.Sub(t) > 10*time.Minute {
					recentMsgIDs.Delete(key)
				}
				return true
			})
		}
	}()
}

type MessageHandler struct {
	Service *service.BotService
}

func NewMessageHandler(svc *service.BotService) *MessageHandler {
	return &MessageHandler{Service: svc}
}

// HandleWebhook is called by the Fiber router when WAHA sends a webhook
func (h *MessageHandler) HandleWebhook(c *fiber.Ctx) error {
	var body map[string]interface{}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	event, _ := body["event"].(string)

	if event == "session.status" {
		payload, _ := body["payload"].(map[string]interface{})
		status, _ := payload["status"].(string)
		
		if status == "SCAN_QR_CODE" {
			// WAHA returns QR code in base64 sometimes, or we can fetch it
			// For simplicity we will set status, frontend will hit /api/wa/qr
			// We can fetch QR image from /api/screenshot later if needed
		} else if status == "WORKING" {
			log.Println("WAHA Session connected!")
		}
		return c.SendStatus(fiber.StatusOK)
	}

	// Strictly accept only "message" event (drop "message.any" to prevent double triggering)
	if event == "message" {
		payload, ok := body["payload"].(map[string]interface{})
		if !ok {
			return c.SendStatus(fiber.StatusOK)
		}

		text, _ := payload["body"].(string)
		from, _ := payload["from"].(string)
		id, _ := payload["id"].(string)

		// Message deduplication: Drop identical message IDs received within 10 minutes
		if id != "" {
			if _, loaded := recentMsgIDs.LoadOrStore(id, time.Now()); loaded {
				// Duplicate message ID received, safely ignore to prevent double processing
				return c.SendStatus(fiber.StatusOK)
			}
		}

		// Check if 'from' is an internal LID (e.g. 144998163022079@lid) and convert to real phone JID
		if strings.HasSuffix(from, "@lid") {
			if _data, ok := payload["_data"].(map[string]interface{}); ok {
				if key, ok := _data["key"].(map[string]interface{}); ok {
					if alt, ok := key["remoteJidAlt"].(string); ok && alt != "" {
						from = alt
						payload["from"] = alt
					}
				}
			}
		}
		
		isFromMe, _ := payload["fromMe"].(bool)

		to, _ := payload["to"].(string)
		if to == "" {
			to, _ = payload["chatId"].(string)
		}

		senderId := from
		roomId := from
		senderRole := "user"

		if isFromMe {
			senderId = "Admin"
			senderRole = "admin"
			if to != "" {
				roomId = to
			}
		}

		if text != "" {
			sender := from
			if isFromMe {
				sender = "Admin"
			}
			
			// Process with BotService
			err := h.Service.HandleIncomingMessage(sender, text)
			if err != nil {
				log.Printf("Error saat handle pesan dari %s: %v\n", sender, err)
			}

			// Broadcast to WebSockets
			wsPayload := map[string]interface{}{
				"event": "receive_message",
				"data": map[string]interface{}{
					"id":        id,
					"content":   text,
					"senderId":  senderId,
					"roomId":    roomId,
					"isGroup":   false,
					"isPublic":  false,
					"sender": map[string]interface{}{
						"username": sender,
						"role":     senderRole,
					},
					"createdAt": time.Now().Format(time.RFC3339),
				},
			}
			
			wshub.BroadcastMessage(wsPayload)

			// Forward to n8n Webhook if configured and message is not from self
			n8nUrl := os.Getenv("N8N_WEBHOOK_URL")
			if n8nUrl != "" && !isFromMe {
				if pubURL := GetPublicBackendURL(); pubURL != "" {
					body["backend_url"] = pubURL
				}
				go forwardToN8n(n8nUrl, body)
			}
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

// GetPublicBackendURL resolves the current backend public URL dynamically.
// It checks BACKEND_PUBLIC_URL env first, then auto-queries the local ngrok client API.
func GetPublicBackendURL() string {
	if envURL := os.Getenv("BACKEND_PUBLIC_URL"); envURL != "" {
		return strings.TrimRight(envURL, "/")
	}

	// Auto-detect from local ngrok API (running on host machine)
	req, err := http.NewRequest("GET", "http://host.docker.internal:4040/api/tunnels", nil)
	if err == nil {
		req.Host = "localhost:4040"
		client := &http.Client{Timeout: 1 * time.Second}
		resp, err := client.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			var ngrokResp struct {
				Tunnels []struct {
					PublicURL string `json:"public_url"`
					Proto     string `json:"proto"`
				} `json:"tunnels"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&ngrokResp); err == nil {
				for _, t := range ngrokResp.Tunnels {
					if t.Proto == "https" && t.PublicURL != "" {
						return strings.TrimRight(t.PublicURL, "/")
					}
				}
				if len(ngrokResp.Tunnels) > 0 && ngrokResp.Tunnels[0].PublicURL != "" {
					return strings.TrimRight(ngrokResp.Tunnels[0].PublicURL, "/")
				}
			}
		}
	}

	return ""
}

func forwardToN8n(targetURL string, body map[string]interface{}) {
	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return
	}
	req, err := http.NewRequest("POST", targetURL, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err == nil && resp != nil {
		defer resp.Body.Close()
		// Smart Fallback: If test webhook expired (404), auto-fallback to production webhook, or vice versa
		if resp.StatusCode == 404 {
			var altURL string
			if strings.Contains(targetURL, "/webhook-test/") {
				altURL = strings.Replace(targetURL, "/webhook-test/", "/webhook/", 1)
			} else if strings.Contains(targetURL, "/webhook/") {
				altURL = strings.Replace(targetURL, "/webhook/", "/webhook-test/", 1)
			}
			if altURL != "" {
				if reqAlt, errAlt := http.NewRequest("POST", altURL, bytes.NewBuffer(jsonBytes)); errAlt == nil {
					reqAlt.Header.Set("Content-Type", "application/json")
					if respAlt, errDo := client.Do(reqAlt); errDo == nil && respAlt != nil {
						respAlt.Body.Close()
					}
				}
			}
		}
	}
}

// FetchQR helper function to be called by /api/wa/qr
func FetchQR() string {
	// If session doesn't exist, stopped, or failed, auto start session
	status, _ := provider.GetSessionStatus()
	if status == "STOPPED" || status == "" || status == "FAILED" {
		_ = provider.LogoutSession()
		_ = provider.StartSession()
		time.Sleep(1 * time.Second)
	}

	resp, err := provider.DoWahaRequest("GET", "/api/default/auth/qr", nil)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil || len(body) == 0 {
			return ""
		}

		// Check if JSON response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err == nil {
			if data, ok := result["data"].(string); ok && data != "" {
				if strings.HasPrefix(data, "data:image") {
					return data
				}
				return "data:image/png;base64," + data
			}
			if raw, ok := result["raw"].(string); ok && raw != "" {
				return raw
			}
		}

		// If raw binary PNG from WAHA, base64 encode it
		encoded := base64.StdEncoding.EncodeToString(body)
		return "data:image/png;base64," + encoded
	}
	return ""
}

