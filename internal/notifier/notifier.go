package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/chensu1234/endpoint-checker/internal/checker"
	"github.com/chensu1234/endpoint-checker/internal/config"
)

// Notifier handles sending notifications to configured channels
type Notifier struct {
	webhookURL string
	webhookOn  bool
	client     *http.Client
}

// NewNotifier creates a new notifier with the given configuration
func NewNotifier(cfg config.NotificationConfig) *Notifier {
	return &Notifier{
		webhookURL: cfg.Webhook.URL,
		webhookOn:  cfg.Webhook.Enabled,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// Notify sends notifications for a batch of check results
// Only notifies on failures or status changes
func (n *Notifier) Notify(results []checker.Result) {
	for _, r := range results {
		if r.Status != "up" {
			n.sendWebhook(r)
		}
	}
}

// sendWebhook delivers a failure notification via webhook
func (n *Notifier) sendWebhook(r checker.Result) {
	if !n.webhookOn || n.webhookURL == "" {
		return
	}

	// Format the webhook payload as JSON
	payload := WebhookPayload{
		AlertType:  "endpoint_down",
		Endpoint:   r.Endpoint,
		URL:        r.URL,
		Status:     r.Status,
		StatusCode: r.StatusCode,
		Message:    r.ErrorMessage,
		LatencyMs:  r.LatencyMs,
		Timestamp:  r.Timestamp.Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("❌ Failed to marshal webhook payload: %v\n", err)
		return
	}

	// Create the HTTP request
	req, err := http.NewRequest("POST", n.webhookURL, bytes.NewBuffer(body))
	if err != nil {
		fmt.Printf("❌ Failed to create webhook request: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the webhook with retries
	var lastErr error
	for i := 0; i < 3; i++ {
		resp, err := n.client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(i+1) * time.Second) // Exponential backoff
			continue
		}
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fmt.Printf("🔔 Webhook sent successfully for %s\n", r.Endpoint)
			return
		}
		lastErr = fmt.Errorf("webhook returned status %d", resp.StatusCode)
		time.Sleep(time.Duration(i+1) * time.Second)
	}

	fmt.Printf("❌ Failed to send webhook for %s after 3 retries: %v\n", r.Endpoint, lastErr)
}

// WebhookPayload defines the JSON structure sent to webhook endpoints
type WebhookPayload struct {
	AlertType  string `json:"alert_type"`
	Endpoint   string `json:"endpoint"`
	URL        string `json:"url"`
	Status     string `json:"status"`
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	LatencyMs  int64  `json:"latency_ms"`
	Timestamp  string `json:"timestamp"`
}

// LogFailure prints a human-readable failure message to stdout
func (n *Notifier) LogFailure(r checker.Result) {
	symbol := "🔴"
	switch r.Status {
	case "timeout":
		symbol = "⏱️"
	case "error":
		symbol = "❌"
	case "down":
		symbol = "🔴"
	}

	fmt.Printf("%s [%s] %s — %s (latency: %dms)\n",
		symbol,
		r.Timestamp.Format("15:04:05"),
		r.Endpoint,
		r.ErrorMessage,
		r.LatencyMs,
	)
}
