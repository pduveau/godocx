package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestFloatPos_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.FloatPos
		expected string
	}{
		{
			name: "With all attributes",
			input: wml.FloatPos{
				LeftFromText:   wml.NewUint64(10),
				RightFromText:  wml.NewUint64(20),
				TopFromText:    wml.NewUint64(30),
				BottomFromText: wml.NewUint64(40),
				HAnchor:        wml.NewAnchor(wml.AnchorPage),
				VAnchor:        wml.NewAnchor(wml.AnchorText),
				XAlign:         wml.NewXAlign(wml.XAlignCenter),
				YAlign:         wml.NewYAlign(wml.YAlignInside),
				AbsXDist:       wml.NewInt(100),
				AbsYDist:       wml.NewInt(200),
			},
			expected: `<w:tblpPr w:leftFromText="10" w:rightFromText="20" w:topFromText="30" w:bottomFromText="40" w:hAnchor="page" w:vAnchor="text" w:tblpXSpec="center" w:tblpYSpec="inside" w:tblpX="100" w:tblpY="200"></w:tblpPr>`,
		},
		{
			name: "Without optional attributes",
			input: wml.FloatPos{
				LeftFromText: wml.NewUint64(5),
				HAnchor:      wml.NewAnchor(wml.AnchorMargin),
				XAlign:       wml.NewXAlign(wml.XAlignLeft),
				AbsXDist:     wml.NewInt(50),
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
		expected wml.FloatPos
	}{
		{
			name: "With all attributes",
			inputXML: `<w:tblpPr w:leftFromText="10" w:rightFromText="20" w:topFromText="30" w:bottomFromText="40" ` +
				`w:hAnchor="margin" w:vAnchor="page" w:tblpXSpec="center" w:tblpYSpec="inside" w:tblpX="100" w:tblpY="200"></w:tblpPr>`,
			expected: wml.FloatPos{
				LeftFromText:   wml.NewUint64(10),
				RightFromText:  wml.NewUint64(20),
				TopFromText:    wml.NewUint64(30),
				BottomFromText: wml.NewUint64(40),
				HAnchor:        wml.NewAnchor(wml.AnchorMargin),
				VAnchor:        wml.NewAnchor(wml.AnchorPage),
				XAlign:         wml.NewXAlign(wml.XAlignCenter),
				YAlign:         wml.NewYAlign(wml.YAlignInside),
				AbsXDist:       wml.NewInt(100),
				AbsYDist:       wml.NewInt(200),
			},
		},
		{
			name:     "Without optional attributes",
			inputXML: `<w:tblpPr w:leftFromText="5" w:hAnchor="margin" w:tblpXSpec="left" w:tblpX="50"></w:tblpPr>`,
			expected: wml.FloatPos{
				LeftFromText: wml.NewUint64(5),
				HAnchor:      wml.NewAnchor(wml.AnchorMargin),
				XAlign:       wml.NewXAlign(wml.XAlignLeft),
				AbsXDist:     wml.NewInt(50),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.FloatPos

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
