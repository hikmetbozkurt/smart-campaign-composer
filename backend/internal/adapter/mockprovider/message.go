// Package mockprovider imitates an SMS and email company, with its failures. It sends nothing to anybody.
package mockprovider

import (
	"strings"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// Message is what a client asks the provider to send.
type Message struct {
	Channel delivery.Channel `json:"channel"`
	To      string           `json:"to"`
	// Subject is nil for an SMS.
	Subject *string `json:"subject"`
	Body    string  `json:"body"`
}

// AcceptedMessage is a message that a real provider would deliver.
type AcceptedMessage struct {
	IdempotencyKey    string `json:"idempotencyKey"`
	ProviderMessageID string `json:"providerMessageId"`
	Message
	AcceptedAt time.Time `json:"acceptedAt"`
}

func (m Message) isValid() bool {
	if isBlank(m.To) || isBlank(m.Body) {
		return false
	}
	switch m.Channel {
	case delivery.ChannelSMS:
		return m.Subject == nil
	case delivery.ChannelEmail:
		return m.Subject != nil && !isBlank(*m.Subject)
	default:
		return false
	}
}

func isBlank(text string) bool { return strings.TrimSpace(text) == "" }
