package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestParaBorder_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.ParaBorder
		expected string
	}{
		{
			name: "All fields set",
			input: ctypes.ParaBorder{
				Top:     &ctypes.Border{Val: "single", Color: stypes.NewString("auto")},
				Left:    &ctypes.Border{Val: "dashed", Color: stypes.NewString("FF0000")},
				Right:   &ctypes.Border{Val: "double", Color: stypes.NewString("00FF00")},
				Bottom:  &ctypes.Border{Val: "dotted", Color: stypes.NewString("0000FF")},
				Between: &ctypes.Border{Val: "wave", Color: stypes.NewString("123456")},
				Bar:     &ctypes.Border{Val: "thick", Color: stypes.NewString("654321")},
			},
			expected: `<w:pBdr><w:top w:val="single" w:color="auto"></w:top><w:left w:val="dashed" w:color="FF0000"></w:left><w:right w:val="double" w:color="00FF00"></w:right><w:bottom w:val="dotted" w:color="0000FF"></w:bottom><w:between w:val="wave" w:color="123456"></w:between><w:bar w:val="thick" w:color="654321"></w:bar></w:pBdr>`,
		},
		{
			name: "Some fields set",
			input: ctypes.ParaBorder{
				Top:    &ctypes.Border{Val: "single", Color: stypes.NewString("auto")},
				Bottom: &ctypes.Border{Val: "dotted", Color: stypes.NewString("0000FF")},
			},
			expected: `<w:pBdr><w:top w:val="single" w:color="auto"></w:top><w:bottom w:val="dotted" w:color="0000FF"></w:bottom></w:pBdr>`,
		},
		{
			name:     "No fields set",
			input:    ctypes.ParaBorder{},
			expected: `<w:pBdr></w:pBdr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "w:pBdr"}}
			if err := tt.input.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()

			got := strings.TrimSpace(result.String())
			if got != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, got)
			}
		})
	}
}

func TestParaBorder_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.ParaBorder
	}{
		{
			name: "All fields set",
			inputXML: `<w:pBdr>
						<w:top w:val="single" w:color="auto"></w:top>
						<w:left w:val="dashed" w:color="FF0000"></w:left>
						<w:right w:val="double" w:color="00FF00"></w:right>
						<w:bottom w:val="dotted" w:color="0000FF"></w:bottom>
						<w:between w:val="wave" w:color="123456"></w:between>
						<w:bar w:val="thick" w:color="654321"></w:bar>
					  </w:pBdr>`,
			expected: ctypes.ParaBorder{
				Top:     &ctypes.Border{Val: "single", Color: stypes.NewString("auto")},
				Left:    &ctypes.Border{Val: "dashed", Color: stypes.NewString("FF0000")},
				Right:   &ctypes.Border{Val: "double", Color: stypes.NewString("00FF00")},
				Bottom:  &ctypes.Border{Val: "dotted", Color: stypes.NewString("0000FF")},
				Between: &ctypes.Border{Val: "wave", Color: stypes.NewString("123456")},
				Bar:     &ctypes.Border{Val: "thick", Color: stypes.NewString("654321")},
			},
		},
		{
			name: "Some fields set",
			inputXML: `<w:pBdr>
						<w:top w:val="single" w:color="auto"></w:top>
						<w:bottom w:val="dotted" w:color="0000FF"></w:bottom>
					  </w:pBdr>`,
			expected: ctypes.ParaBorder{
				Top:    &ctypes.Border{Val: "single", Color: stypes.NewString("auto")},
				Bottom: &ctypes.Border{Val: "dotted", Color: stypes.NewString("0000FF")},
			},
		},
		{
			name: "No fields set",
			inputXML: `<w:pBdr>
					  </w:pBdr>`,
			expected: ctypes.ParaBorder{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.ParaBorder
			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			// Compare unmarshaled result with expected
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
