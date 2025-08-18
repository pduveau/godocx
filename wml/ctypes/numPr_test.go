package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestNumProp_MarshalXML(t *testing.T) {
	date := "2023-06-18T12:34:56Z"
	tests := []struct {
		name     string
		input    ctypes.NumProp
		expected string
	}{
		{
			name: "With all attributes",
			input: ctypes.NumProp{
				ILvl:  &ctypes.DecimalNum{Val: 1},
				NumID: &ctypes.DecimalNum{Val: 42},
				NumChange: &ctypes.TrackChangeNum{
					ID:       123,
					Author:   "John Doe",
					Date:     &date,
					Original: stypes.NewString("original"),
				},
				Ins: &ctypes.TrackChange{
					ID:     124,
					Author: "Jane Doe",
					Date:   &date,
				},
			},
			expected: `<w:numPr><w:ilvl w:val="1"></w:ilvl><w:numId w:val="42"></w:numId><w:numberingChange w:id="123" w:author="John Doe" w:date="2023-06-18T12:34:56Z" w:original="original"></w:numberingChange><w:ins w:id="124" w:author="Jane Doe" w:date="2023-06-18T12:34:56Z"></w:ins></w:numPr>`,
		},
		{
			name: "Without optional attributes",
			input: ctypes.NumProp{
				ILvl:  &ctypes.DecimalNum{Val: 1},
				NumID: &ctypes.DecimalNum{Val: 42},
			},
			expected: `<w:numPr><w:ilvl w:val="1"></w:ilvl><w:numId w:val="42"></w:numId></w:numPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			// Finalize encoding
			encoder.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestNumProp_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.NumProp
	}{
		{
			name: "All fields present",
			inputXML: `<w:numPr>
				<w:ilvl w:val="2"/>
				<w:numId w:val="5"/>
				<w:numberingChange w:id="1" w:author="author" w:date="2024-06-19T12:00:00Z"/>
				<w:ins w:id="2" w:author="author" w:date="2024-06-19T12:00:00Z"/>
			</w:numPr>`,
			expected: ctypes.NumProp{
				ILvl:  &ctypes.DecimalNum{Val: 2},
				NumID: &ctypes.DecimalNum{Val: 5},
				NumChange: &ctypes.TrackChangeNum{
					ID:     1,
					Author: "author",
					Date:   stypes.NewString("2024-06-19T12:00:00Z"),
				},
				Ins: &ctypes.TrackChange{
					ID:     2,
					Author: "author",
					Date:   stypes.NewString("2024-06-19T12:00:00Z"),
				},
			},
		},
		{
			name: "Some fields missing",
			inputXML: `<w:numPr>
				<w:ilvl w:val="1"/>
			</w:numPr>`,
			expected: ctypes.NumProp{
				ILvl: &ctypes.DecimalNum{Val: 1},
			},
		},
		{
			name:     "Empty struct",
			inputXML: `<w:numPr></w:numPr>`,
			expected: ctypes.NumProp{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.NumProp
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
