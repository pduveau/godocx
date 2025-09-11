package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestSpacing_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.Spacing
		expected string
	}{
		{
			name: "All fields set",
			input: wml.Spacing{
				Before:            wml.NewUint64(120),
				After:             wml.NewUint64(240),
				BeforeLines:       wml.NewInt(10),
				BeforeAutospacing: wml.NewOnOff(wml.OnOffOn),
				AfterAutospacing:  wml.NewOnOff(wml.OnOffOff),
				Line:              wml.NewInt(360),
				LineRule:          wml.NewLineSpacingRule(wml.LineSpacingRuleExact),
			},
			expected: `<w:spacing w:before="120" w:after="240" w:beforeLines="10" w:beforeAutospacing="on" w:afterAutospacing="off" w:line="360" w:lineRule="exact"></w:spacing>`,
		},
		{
			name: "Some fields set",
			input: wml.Spacing{
				Before:   wml.NewUint64(120),
				After:    wml.NewUint64(240),
				Line:     wml.NewInt(360),
				LineRule: wml.NewLineSpacingRule(wml.LineSpacingRuleAuto),
			},
			expected: `<w:spacing w:before="120" w:after="240" w:line="360" w:lineRule="auto"></w:spacing>`,
		},
		{
			name:     "No fields set",
			input:    wml.Spacing{},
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
