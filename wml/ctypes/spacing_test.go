package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestSpacing_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.Spacing
		expected string
	}{
		{
			name: "All fields set",
			input: ctypes.Spacing{
				Before:            stypes.NewUint64(120),
				After:             stypes.NewUint64(240),
				BeforeLines:       stypes.NewInt(10),
				BeforeAutospacing: stypes.NewOnOff(stypes.OnOffOn),
				AfterAutospacing:  stypes.NewOnOff(stypes.OnOffOff),
				Line:              stypes.NewInt(360),
				LineRule:          stypes.NewLineSpacingRule(stypes.LineSpacingRuleExact),
			},
			expected: `<w:spacing w:before="120" w:after="240" w:beforeLines="10" w:beforeAutospacing="on" w:afterAutospacing="off" w:line="360" w:lineRule="exact"></w:spacing>`,
		},
		{
			name: "Some fields set",
			input: ctypes.Spacing{
				Before:   stypes.NewUint64(120),
				After:    stypes.NewUint64(240),
				Line:     stypes.NewInt(360),
				LineRule: stypes.NewLineSpacingRule(stypes.LineSpacingRuleAuto),
			},
			expected: `<w:spacing w:before="120" w:after="240" w:line="360" w:lineRule="auto"></w:spacing>`,
		},
		{
			name:     "No fields set",
			input:    ctypes.Spacing{},
			expected: `<w:spacing></w:spacing>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "w:spacing"}}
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
