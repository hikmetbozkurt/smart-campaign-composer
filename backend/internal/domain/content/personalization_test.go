package content

import (
	"slices"
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

func TestMeasureVariables(t *testing.T) {
	recipients := []Recipient{
		{FirstName: "Işıl", LastName: "Karaosmanoğlu", City: "İzmir"},
		{FirstName: "Nurettin Alparslan", LastName: "Koç", City: "Diyarbakır"},
	}
	expected := []VariableLength{{"{{first_name}}", 18}, {"{{last_name}}", 13}, {"{{city}}", 10}}
	if measured := MeasureVariables(recipients); !slices.Equal(measured, expected) {
		t.Errorf("MeasureVariables = %v, want %v", measured, expected)
	}
}

func TestGroupByLengthCountsPeopleOfTheSameLengths(t *testing.T) {
	groups := GroupByLength([]Recipient{
		{FirstName: "Işıl", LastName: "Koç", City: "İzmir", Channels: bothChannels},
		{FirstName: "Can", LastName: "Koç", City: "İzmir", Channels: []delivery.Channel{delivery.ChannelEmail}},
		{FirstName: "Ayşe", LastName: "Can", City: "Bursa", Channels: []delivery.Channel{delivery.ChannelSMS}},
	})
	expected := []LengthGroup{{4, 3, 5, 2, 1}, {3, 3, 5, 0, 1}}
	if !slices.Equal(groups, expected) {
		t.Errorf("GroupByLength = %+v, want %+v", groups, expected)
	}
}
