package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
)

func TestGridChange_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.GridChange
		expected string
	}{
		{
			name:     "With ID",
			input:    ctypes.GridChange{ID: 1},
			expected: `<w:tblGridChange w:id="1"></w:tblGridChange>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:tblGridChange"}}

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

func TestGridChange_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   ctypes.GridChange
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "With ID",
			inputXML: `<w:tblGridChange w:id="1"></w:tblGridChange>`,
			expected: ctypes.GridChange{ID: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decoder := xml.NewDecoder(strings.NewReader(tt.inputXML))
			var result ctypes.GridChange

			err := decoder.Decode(&result)

			if tt.expectFail {
				if err == nil {
					t.Error("Expected unmarshaling to fail but it did not")
				}
				return
			}

			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
