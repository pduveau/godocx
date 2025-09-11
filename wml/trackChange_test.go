package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestTrackChange_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.TrackChange
		expected string
	}{
		{
			name: "With all attributes",
			input: wml.TrackChange{
				ID:     123,
				Author: "John Doe",
				Date:   wml.NewString("2023-06-18T12:34:56Z"),
			},
			expected: `<w:TrackChange w:id="123" w:author="John Doe" w:date="2023-06-18T12:34:56Z"></w:TrackChange>`,
		},
		{
			name: "Without date attribute",
			input: wml.TrackChange{
				ID:     124,
				Author: "Jane Doe",
			},
			expected: `<w:TrackChange w:id="124" w:author="Jane Doe"></w:TrackChange>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:TrackChange"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestTrackChange_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.TrackChange
	}{
		{
			name:     "With all attributes",
			inputXML: `<w:TrackChange w:id="123" w:author="John Doe" w:date="2023-06-18T12:34:56Z"></w:TrackChange>`,
			expected: wml.TrackChange{
				ID:     123,
				Author: "John Doe",
				Date:   wml.NewString("2023-06-18T12:34:56Z"),
			},
		},
		{
			name:     "Without date attribute",
			inputXML: `<w:TrackChange w:id="124" w:author="Jane Doe"></w:TrackChange>`,
			expected: wml.TrackChange{
				ID:     124,
				Author: "Jane Doe",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.TrackChange

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
