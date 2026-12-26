// Package delivery holds the rules of sending messages.
package delivery

// Channel is a way to reach a person. Values match the database and the API.
type Channel string

const (
	ChannelSMS   Channel = "sms"
	ChannelEmail Channel = "email"
)
