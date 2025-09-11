package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func SetSectCols_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		shading  wml.Cols
		expected string
	}{
		{
			name: "Cols with space",
			shading: wml.Cols{
				Space: wml.NewInt(2),
			},
			expected: `<w:cols w:space="2"></w:cols>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			enc := xml.NewEncoder(&b)
			start := xml.StartElement{Name: xml.Name{Local: "w:shd"}}
			err := tt.shading.MarshalXML(enc, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			enc.Flush()

			result := b.String()
			if result != tt.expected {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expected, result)
			}
		})
	}
}

func TestSectCols_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name        string
		inputXML    string
		expectedShd wml.Cols
	}{
		{
			name:     "BCold with space",
			inputXML: `<w:cols w:space="2"></w:cols>`,
			expectedShd: wml.Cols{
				Space: wml.NewInt(2),
			},
		},
		{
			name:        "Invalid XML",
			inputXML:    `<w:cols invalidattr="invalid"></w:cols>`,
			expectedShd: wml.Cols{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.Cols
			err := xml.Unmarshal([]byte(tt.inputXML), &result)

			if err != nil {
				t.Fatalf("Error during unmarshaling: %v", err)
			}

			if result.Space != tt.expectedShd.Space {
				if tt.expectedShd.Space == nil {
					t.Errorf("Expected Space unset but got %d", *result.Space)
				} else {
					if result.Space == nil {
						t.Errorf("Expected Space %d but got unset", *tt.expectedShd.Space)
					} else {
						if *result.Space != *tt.expectedShd.Space {
							t.Errorf("Expected Val %d but got %d", *tt.expectedShd.Space, *result.Space)
						}
					}
				}
			}
		})
	}
}
