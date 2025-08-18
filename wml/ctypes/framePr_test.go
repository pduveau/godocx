package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestFrameProp_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.FrameProp
		expected string
	}{
		{
			name: "With all attributes",
			input: ctypes.FrameProp{
				Width:      stypes.NewInt64(500),
				Height:     stypes.NewInt64(300),
				DropCap:    stypes.NewDropCap(stypes.DropCapMargin),
				Lines:      stypes.NewInt(3),
				VSpace:     stypes.NewInt64(50),
				HSpace:     stypes.NewInt64(20),
				Wrap:       stypes.NewWrap(stypes.WrapAround),
				HAnchor:    stypes.NewAnchor(stypes.AnchorMargin),
				VAnchor:    stypes.NewAnchor(stypes.AnchorPage),
				AbsHPos:    stypes.NewInt(100),
				AbsVPos:    stypes.NewInt(200),
				XAlign:     stypes.NewXAlign(stypes.XAlignLeft),
				YAlign:     stypes.NewYAlign(stypes.YAlignCenter),
				HRule:      stypes.NewHeightRule(stypes.HeightRuleExact),
				AnchorLock: stypes.NewOnOff(stypes.OnOffTrue),
			},
			expected: `<w:framePr w:w="500" w:h="300" w:dropCap="margin" w:lines="3" w:hSpace="20" w:vSpace="50" w:wrap="around" w:hAnchor="margin" w:vAnchor="page" w:x="100" w:y="200" w:xAlign="left" w:yAlign="center" w:hRule="exact" w:anchorLock="true"></w:framePr>`,
		},
		{
			name: "Without optional attributes",
			input: ctypes.FrameProp{
				Width:  stypes.NewInt64(500),
				Height: stypes.NewInt64(300),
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
		expected ctypes.FrameProp
	}{
		{
			name: "With all attributes",
			inputXML: `<w:framePr w:w="500" w:h="300" w:dropCap="margin" w:lines="3" w:vSpace="50" w:hSpace="20" ` +
				`w:wrap="around" w:hAnchor="margin" w:vAnchor="page" w:x="100" w:y="200" w:xAlign="left" w:yAlign="center" ` +
				`w:hRule="exact" w:anchorLock="true"></w:framePr>`,
			expected: ctypes.FrameProp{
				Width:      stypes.NewInt64(500),
				Height:     stypes.NewInt64(300),
				DropCap:    stypes.NewDropCap(stypes.DropCapMargin),
				Lines:      stypes.NewInt(3),
				VSpace:     stypes.NewInt64(50),
				HSpace:     stypes.NewInt64(20),
				Wrap:       stypes.NewWrap(stypes.WrapAround),
				HAnchor:    stypes.NewAnchor(stypes.AnchorMargin),
				VAnchor:    stypes.NewAnchor(stypes.AnchorPage),
				AbsHPos:    stypes.NewInt(100),
				AbsVPos:    stypes.NewInt(200),
				XAlign:     stypes.NewXAlign(stypes.XAlignLeft),
				YAlign:     stypes.NewYAlign(stypes.YAlignCenter),
				HRule:      stypes.NewHeightRule(stypes.HeightRuleExact),
				AnchorLock: stypes.NewOnOff(stypes.OnOffTrue),
			},
		},
		{
			name:     "Without optional attributes",
			inputXML: `<w:framePr w:w="500" w:h="300"></w:framePr>`,
			expected: ctypes.FrameProp{
				Width:  stypes.NewInt64(500),
				Height: stypes.NewInt64(300),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.FrameProp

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
