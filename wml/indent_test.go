package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestInd_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.Indent
		expected string
	}{
		{
			name: "With all attributes",
			input: wml.Indent{
				Left_v:           wml.NewInt(720),
				LeftChars_v:      wml.NewInt(2),
				Right_v:          wml.NewInt(360),
				RightChars_v:     wml.NewInt(1),
				Hanging_v:        wml.NewUint64(360),
				HangingChars_v:   wml.NewInt(1),
				FirstLine_v:      wml.NewUint64(720),
				FirstLineChars_v: wml.NewInt(2),
			},
			expected: `<w:ind w:left="720" w:leftChars="2" w:right="360" w:rightChars="1" w:hanging="360" w:hangingChars="1" w:firstLine="720" w:firstLineChars="2"></w:ind>`,
		},
		{
			name:     "Without attributes",
			input:    wml.Indent{},
			expected: ``,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "w:ind"}}
			if err := tt.input.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			// Finalize encoding
			encoder.Flush()

			got := strings.TrimSpace(result.String())
			if got != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, got)
			}
		})
	}
}

func TestInd_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.Indent
	}{
		{
			name:     "With all attributes",
			inputXML: `<w:ind w:left="720" w:leftChars="2" w:right="360" w:rightChars="1" w:hanging="360" w:hangingChars="1" w:firstLine="720" w:firstLineChars="2"></w:ind>`,
			expected: wml.Indent{
				Left_v:           wml.NewInt(720),
				LeftChars_v:      wml.NewInt(2),
				Right_v:          wml.NewInt(360),
				RightChars_v:     wml.NewInt(1),
				Hanging_v:        wml.NewUint64(360),
				HangingChars_v:   wml.NewInt(1),
				FirstLine_v:      wml.NewUint64(720),
				FirstLineChars_v: wml.NewInt(2),
			},
		},
		{
			name:     "Without attributes",
			inputXML: `<w:ind></w:ind>`,
			expected: wml.Indent{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ind wml.Indent
			err := xml.Unmarshal([]byte(tt.inputXML), &ind)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}
			//

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, ind, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
