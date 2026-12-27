package content

import (
	"slices"
	"testing"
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
