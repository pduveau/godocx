package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestFloatPos_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.FloatPos
		expected string
	}{
		{
			name: "With all attributes",
			input: ctypes.FloatPos{
				LeftFromText:   stypes.NewUint64(10),
				RightFromText:  stypes.NewUint64(20),
				TopFromText:    stypes.NewUint64(30),
				BottomFromText: stypes.NewUint64(40),
				HAnchor:        stypes.NewAnchor(stypes.AnchorPage),
				VAnchor:        stypes.NewAnchor(stypes.AnchorText),
				XAlign:         stypes.NewXAlign(stypes.XAlignCenter),
				YAlign:         stypes.NewYAlign(stypes.YAlignInside),
				AbsXDist:       stypes.NewInt(100),
				AbsYDist:       stypes.NewInt(200),
			},
			expected: `<w:tblpPr w:leftFromText="10" w:rightFromText="20" w:topFromText="30" w:bottomFromText="40" w:hAnchor="page" w:vAnchor="text" w:tblpXSpec="center" w:tblpYSpec="inside" w:tblpX="100" w:tblpY="200"></w:tblpPr>`,
		},
		{
			name: "Without optional attributes",
			input: ctypes.FloatPos{
				LeftFromText: stypes.NewUint64(5),
				HAnchor:      stypes.NewAnchor(stypes.AnchorMargin),
				XAlign:       stypes.NewXAlign(stypes.XAlignLeft),
				AbsXDist:     stypes.NewInt(50),
			},
			expected: `<w:tblpPr w:leftFromText="5" w:hAnchor="margin" w:tblpXSpec="left" w:tblpX="50"></w:tblpPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "FloatPos"}}
			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()
			output := strings.TrimSpace(result.String())

			if output != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, output)
			}
		})
	}
}

func TestFloatPos_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.FloatPos
	}{
		{
			name: "With all attributes",
			inputXML: `<w:tblpPr w:leftFromText="10" w:rightFromText="20" w:topFromText="30" w:bottomFromText="40" ` +
				`w:hAnchor="margin" w:vAnchor="page" w:tblpXSpec="center" w:tblpYSpec="inside" w:tblpX="100" w:tblpY="200"></w:tblpPr>`,
			expected: ctypes.FloatPos{
				LeftFromText:   stypes.NewUint64(10),
				RightFromText:  stypes.NewUint64(20),
				TopFromText:    stypes.NewUint64(30),
				BottomFromText: stypes.NewUint64(40),
				HAnchor:        stypes.NewAnchor(stypes.AnchorMargin),
				VAnchor:        stypes.NewAnchor(stypes.AnchorPage),
				XAlign:         stypes.NewXAlign(stypes.XAlignCenter),
				YAlign:         stypes.NewYAlign(stypes.YAlignInside),
				AbsXDist:       stypes.NewInt(100),
				AbsYDist:       stypes.NewInt(200),
			},
		},
		{
			name:     "Without optional attributes",
			inputXML: `<w:tblpPr w:leftFromText="5" w:hAnchor="margin" w:tblpXSpec="left" w:tblpX="50"></w:tblpPr>`,
			expected: ctypes.FloatPos{
				LeftFromText: stypes.NewUint64(5),
				HAnchor:      stypes.NewAnchor(stypes.AnchorMargin),
				XAlign:       stypes.NewXAlign(stypes.XAlignLeft),
				AbsXDist:     stypes.NewInt(50),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.FloatPos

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
