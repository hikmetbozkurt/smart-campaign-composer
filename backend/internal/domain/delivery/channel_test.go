package delivery

import (
	"errors"
	"slices"
	"testing"
)

func TestParseChannels(t *testing.T) {
	valid := map[string]struct{ selection, expected []Channel }{
		"one":         {[]Channel{ChannelEmail}, []Channel{ChannelEmail}},
		"other order": {[]Channel{ChannelEmail, ChannelSMS}, []Channel{ChannelSMS, ChannelEmail}},
	}
	for name, testCase := range valid {
		if channels, err := ParseChannels(testCase.selection); err != nil || !slices.Equal(channels, testCase.expected) {
			t.Errorf("%s: ParseChannels = %v, %v", name, channels, err)
		}
	}
	for _, selection := range [][]Channel{nil, {"fax"}, {ChannelSMS, "fax"}, {ChannelSMS, ChannelSMS}} {
		if _, err := ParseChannels(selection); !errors.Is(err, ErrChannelsInvalid) {
			t.Errorf("ParseChannels(%v) error = %v, want ErrChannelsInvalid", selection, err)
		}
	}
}
