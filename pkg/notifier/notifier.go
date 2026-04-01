// Package notifier handles sending alerts via webhooks.
package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/chensu1234/endpoint-checker/pkg/checker"
)

// Notifier sends alerts when endpoints go down or recover.
type Notifier struct {
	slackWebhook string
	webhookURL   string
	client       *http.Client
}

// New creates a new Notifier.
func New(slackWebhook, webhookURL string) *Notifier {
	return &Notifier{
		slackWebhook: slackWebhook,
		webhookURL:   webhookURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Notify sends alerts for failed or recovered endpoints.
func (n *Notifier) Notify(results []checker.Result) {
	for _, r := range results {
		if r.OK {
			continue // Skip healthy endpoints
		}
		n.sendAlert(r)
	}
}

// NotifyAll sends a summary of all results regardless of status.
func (n *Notifier) NotifyAll(results []checker.Result) {
	for _, r := range results {
		n.sendAlert(r)
	}
}

// sendAlert dispatches a single alert via configured webhooks.
func (n *Notifier) sendAlert(r checker.Result) {
	payload := map[string]interface{}{
		"text": fmt.Sprintf("🚨 Endpoint Alert: *%s*\nURL: `%s`\nMethod: %s\nStatus: %d\nReason: %s\nResponse Time: %dms\nTime: %s",
			r.EndpointName,
			r.URL,
			r.Method,
			r.StatusCode,
			r.FailureReason,
			r.ResponseTime.Milliseconds(),
			r.Timestamp.Format(time.RFC3339),
		),
		"attachments": []map[string]interface{}{
			{
				"color": "#ff0000",
				"fields": []map[string]interface{}{
					{"title": "Endpoint", "value": r.EndpointName, "short": true},
					{"title": "URL", "value": r.URL, "short": false},
					{"title": "Method", "value": r.Method, "short": true},
					{"title": "Status Code", "value": fmt.Sprintf("%d", r.StatusCode), "short": true},
					{"title": "Response Time", "value": fmt.Sprintf("%dms", r.ResponseTime.Milliseconds()), "short": true},
					{"title": "Failure Reason", "value": r.FailureReason, "short": true},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)

	if n.slackWebhook != "" {
		go n.postJSON(n.slackWebhook, body) // non-blocking
	}

	if n.webhookURL != "" {
		go n.postJSON(n.webhookURL, body) // non-blocking
	}
}

// postJSON sends a JSON POST request.
func (n *Notifier) postJSON(url string, body []byte) {
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	n.client.Do(req)
}

// RecoveryNotify sends a recovery notification for an endpoint that came back up.
func (n *Notifier) RecoveryNotify(r checker.Result) {
	payload := map[string]interface{}{
		"text": fmt.Sprintf("✅ Endpoint Recovered: *%s*\nURL: `%s`\nStatus: %d\nResponse Time: %dms\nTime: %s",
			r.EndpointName,
			r.URL,
			r.StatusCode,
			r.ResponseTime.Milliseconds(),
			r.Timestamp.Format(time.RFC3339),
		),
	}

	body, _ := json.Marshal(payload)

	if n.slackWebhook != "" {
		go n.postJSON(n.slackWebhook, body)
	}

	if n.webhookURL != "" {
		go n.postJSON(n.webhookURL, body)
	}
}
