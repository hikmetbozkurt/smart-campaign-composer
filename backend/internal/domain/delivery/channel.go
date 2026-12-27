// Package delivery holds the rules of sending messages.
package delivery

import (
	"errors"
	"slices"
)

// Channel is a way to reach a person. Values match the database and the API.
type Channel string

const (
	ChannelSMS   Channel = "sms"
	ChannelEmail Channel = "email"
)

// ErrChannelsInvalid means that a selection is empty, repeats a channel or has an unknown one.
var ErrChannelsInvalid = errors.New("channel selection is invalid")

// ErrPersonNotFound means that a consent belongs to nobody.
var ErrPersonNotFound = errors.New("person not found")

// ParseChannels checks a selection of channels and returns it in a fixed order.
func ParseChannels(selection []Channel) ([]Channel, error) {
	var channels []Channel
	for _, channel := range []Channel{ChannelSMS, ChannelEmail} {
		if slices.Contains(selection, channel) {
			channels = append(channels, channel)
		}
	}
	// A repeated or unknown channel makes the selection longer than the result.
	if len(channels) == 0 || len(channels) != len(selection) {
		return nil, ErrChannelsInvalid
	}
	return channels, nil
}
