package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Notifier handles webhook notifications.
type Notifier struct {
	slackURL   string
	discordURL string
	webhookURL string
	httpClient *http.Client
}

// Config holds notifier configuration.
type Config struct {
	Slack   string `yaml:"slack"`
	Discord string `yaml:"discord"`
	Webhook string `yaml:"webhook"`
}

// New creates a new notifier.
func New(cfg Config) *Notifier {
	return &Notifier{
		slackURL:   cfg.Slack,
		discordURL: cfg.Discord,
		webhookURL: cfg.Webhook,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// Notification represents a notification payload.
type Notification struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	URL       string `json:"url,omitempty"`
	Severity  string `json:"severity"`
	Timestamp int64  `json:"timestamp"`
}

// Send sends a notification to all configured channels.
func (n *Notifier) Send(note Notification) error {
	if n == nil {
		return nil
	}

	note.Timestamp = time.Now().Unix()

	if n.slackURL != "" {
		_ = n.sendSlack(note)
	}
	if n.discordURL != "" {
		_ = n.sendDiscord(note)
	}
	if n.webhookURL != "" {
		_ = n.sendWebhook(note)
	}

	return nil
}

func (n *Notifier) sendSlack(note Notification) error {
	payload := map[string]interface{}{
		"text": fmt.Sprintf("*%s* [%s]\n%s\n%s", note.Title, note.Severity, note.Message, note.URL),
	}

	data, _ := json.Marshal(payload)
	resp, err := n.httpClient.Post(n.slackURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (n *Notifier) sendDiscord(note Notification) error {
	payload := map[string]interface{}{
		"content": fmt.Sprintf("**%s** [%s]\n%s", note.Title, note.Severity, note.Message),
		"embeds": []map[string]interface{}{
			{
				"title":       note.Title,
				"description": note.Message,
				"color":       15158332, // Orange
				"fields": []map[string]interface{}{
					{"name": "URL", "value": note.URL, "inline": true},
					{"name": "Severity", "value": note.Severity, "inline": true},
				},
			},
		},
	}

	data, _ := json.Marshal(payload)
	resp, err := n.httpClient.Post(n.discordURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (n *Notifier) sendWebhook(note Notification) error {
	data, _ := json.Marshal(note)
	resp, err := n.httpClient.Post(n.webhookURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}
