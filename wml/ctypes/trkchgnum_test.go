package ctypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestTrackChangeNum_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.TrackChangeNum
		expected string
	}{
		{
			name: "With all attributes",
			input: ctypes.TrackChangeNum{
				ID:       123,
				Author:   "John Doe",
				Date:     stypes.NewString("2023-06-18T12:34:56Z"),
				Original: stypes.NewString("42"),
			},
			expected: `<TrackChangeNum w:id="123" w:author="John Doe" w:date="2023-06-18T12:34:56Z" w:original="42"></TrackChangeNum>`,
		},
		{
			name: "Without optional attributes",
			input: ctypes.TrackChangeNum{
				ID:     124,
				Author: "Jane Doe",
			},
			expected: `<TrackChangeNum w:id="124" w:author="Jane Doe"></TrackChangeNum>`,
		},
		{
			name: "With only date attribute",
			input: ctypes.TrackChangeNum{
				ID:     125,
				Author: "Alice",
				Date:   stypes.NewString("2024-06-18T12:34:56Z"),
			},
			expected: `<TrackChangeNum w:id="125" w:author="Alice" w:date="2024-06-18T12:34:56Z"></TrackChangeNum>`,
		},
		{
			name: "With only original attribute",
			input: ctypes.TrackChangeNum{
				ID:       126,
				Author:   "Bob",
				Original: stypes.NewString("99"),
			},
			expected: `<TrackChangeNum w:id="126" w:author="Bob" w:original="99"></TrackChangeNum>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := xml.Marshal(tt.input)
			if err != nil {
				t.Fatalf("Error marshaling to XML: %v", err)
			}

			if string(output) != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, string(output))
			}
		})
	}
}

func TestTrackChangeNum_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.TrackChangeNum
	}{
		{
			name:     "With all attributes",
			inputXML: `<TrackChangeNum w:id="123" w:author="John Doe" w:date="2023-06-18T12:34:56Z" w:original="42"></TrackChangeNum>`,
			expected: ctypes.TrackChangeNum{
				ID:       123,
				Author:   "John Doe",
				Date:     stypes.NewString("2023-06-18T12:34:56Z"),
				Original: stypes.NewString("42"),
			},
		},
		{
			name:     "Without optional attributes",
			inputXML: `<TrackChangeNum w:id="124" w:author="Jane Doe"></TrackChangeNum>`,
			expected: ctypes.TrackChangeNum{
				ID:     124,
				Author: "Jane Doe",
			},
		},
		{
			name:     "With only date attribute",
			inputXML: `<TrackChangeNum w:id="125" w:author="Alice" w:date="2024-06-18T12:34:56Z"></TrackChangeNum>`,
			expected: ctypes.TrackChangeNum{
				ID:     125,
				Author: "Alice",
				Date:   stypes.NewString("2024-06-18T12:34:56Z"),
			},
		},
		{
			name:     "With only original attribute",
			inputXML: `<TrackChangeNum w:id="126" w:author="Bob" w:original="99"></TrackChangeNum>`,
			expected: ctypes.TrackChangeNum{
				ID:       126,
				Author:   "Bob",
				Original: stypes.NewString("99"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.TrackChangeNum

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
