package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestFrameProp_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.FrameProp
		expected string
	}{
		{
			name: "With all attributes",
			input: wml.FrameProp{
				Width:      wml.NewInt64(500),
				Height:     wml.NewInt64(300),
				DropCap:    wml.NewDropCap(wml.DropCapMargin),
				Lines:      wml.NewInt(3),
				VSpace:     wml.NewInt64(50),
				HSpace:     wml.NewInt64(20),
				Wrap:       wml.NewWrap(wml.WrapAround),
				HAnchor:    wml.NewAnchor(wml.AnchorMargin),
				VAnchor:    wml.NewAnchor(wml.AnchorPage),
				AbsHPos:    wml.NewInt(100),
				AbsVPos:    wml.NewInt(200),
				XAlign:     wml.NewXAlign(wml.XAlignLeft),
				YAlign:     wml.NewYAlign(wml.YAlignCenter),
				HRule:      wml.NewHeightRule(wml.HeightRuleExact),
				AnchorLock: wml.NewOnOff(wml.OnOffTrue),
			},
			expected: `<w:framePr w:w="500" w:h="300" w:dropCap="margin" w:lines="3" w:hSpace="20" w:vSpace="50" w:wrap="around" w:hAnchor="margin" w:vAnchor="page" w:x="100" w:y="200" w:xAlign="left" w:yAlign="center" w:hRule="exact" w:anchorLock="true"></w:framePr>`,
		},
		{
			name: "Without optional attributes",
			input: wml.FrameProp{
				Width:  wml.NewInt64(500),
				Height: wml.NewInt64(300),
			},
			expected: `<w:framePr w:w="500" w:h="300"></w:framePr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:framePr"}}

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

func TestFrameProp_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.FrameProp
	}{
		{
			name: "With all attributes",
			inputXML: `<w:framePr w:w="500" w:h="300" w:dropCap="margin" w:lines="3" w:vSpace="50" w:hSpace="20" ` +
				`w:wrap="around" w:hAnchor="margin" w:vAnchor="page" w:x="100" w:y="200" w:xAlign="left" w:yAlign="center" ` +
				`w:hRule="exact" w:anchorLock="true"></w:framePr>`,
			expected: wml.FrameProp{
				Width:      wml.NewInt64(500),
				Height:     wml.NewInt64(300),
				DropCap:    wml.NewDropCap(wml.DropCapMargin),
				Lines:      wml.NewInt(3),
				VSpace:     wml.NewInt64(50),
				HSpace:     wml.NewInt64(20),
				Wrap:       wml.NewWrap(wml.WrapAround),
				HAnchor:    wml.NewAnchor(wml.AnchorMargin),
				VAnchor:    wml.NewAnchor(wml.AnchorPage),
				AbsHPos:    wml.NewInt(100),
				AbsVPos:    wml.NewInt(200),
				XAlign:     wml.NewXAlign(wml.XAlignLeft),
				YAlign:     wml.NewYAlign(wml.YAlignCenter),
				HRule:      wml.NewHeightRule(wml.HeightRuleExact),
				AnchorLock: wml.NewOnOff(wml.OnOffTrue),
			},
		},
		{
			name:     "Without optional attributes",
			inputXML: `<w:framePr w:w="500" w:h="300"></w:framePr>`,
			expected: wml.FrameProp{
				Width:  wml.NewInt64(500),
				Height: wml.NewInt64(300),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.FrameProp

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
