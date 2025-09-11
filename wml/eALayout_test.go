package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestEALayout_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		layout   wml.EALayout
		expected string
	}{
		{
			name: "All attributes set",
			layout: wml.EALayout{
				ID:           wml.NewInt(1),
				Combine:      wml.NewOnOff(wml.OnOffOn),
				CombineBrkts: wml.NewCombineBrackets(wml.CombineBracketsRound),
				Vert:         wml.NewOnOff(wml.OnOffOff),
				VertCompress: wml.NewOnOff(wml.OnOffOn),
			},
			expected: `<w:eastAsianLayout w:id="1" w:combine="on" w:combineBrackets="round" w:vert="off" w:vertCompress="on"></w:eastAsianLayout>`,
		},
		{
			name: "Only ID set",
			layout: wml.EALayout{
				ID: wml.NewInt(2),
			},
			expected: `<w:eastAsianLayout w:id="2"></w:eastAsianLayout>`,
		},
		{
			name: "Only Combine set",
			layout: wml.EALayout{
				Combine: wml.NewOnOff(wml.OnOffOn),
			},
			expected: `<w:eastAsianLayout w:combine="on"></w:eastAsianLayout>`,
		},
		{
			name: "Only CombineBrkts set",
			layout: wml.EALayout{
				CombineBrkts: wml.NewCombineBrackets(wml.CombineBracketsSquare),
			},
			expected: `<w:eastAsianLayout w:combineBrackets="square"></w:eastAsianLayout>`,
		},
		{
			name: "Only Vert set",
			layout: wml.EALayout{
				Vert: wml.NewOnOff(wml.OnOffOff),
			},
			expected: `<w:eastAsianLayout w:vert="off"></w:eastAsianLayout>`,
		},
		{
			name: "Only VertCompress set",
			layout: wml.EALayout{
				VertCompress: wml.NewOnOff(wml.OnOffOn),
			},
			expected: `<w:eastAsianLayout w:vertCompress="on"></w:eastAsianLayout>`,
		},
		{
			name:     "No attributes set",
			layout:   wml.EALayout{},
			expected: `<w:eastAsianLayout></w:eastAsianLayout>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			e := xml.NewEncoder(&result)
			err := tt.layout.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:eastAsianLayout"}})
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}
			e.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestEALayout_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.EALayout
	}{
		{
			name:     "All attributes set",
			inputXML: `<w:eastAsianLayout w:id="1" w:combine="on" w:combineBrackets="round" w:vert="off" w:vertCompress="on"></w:eastAsianLayout>`,
			expected: wml.EALayout{
				ID:           wml.NewInt(1),
				Combine:      wml.NewOnOff(wml.OnOffOn),
				CombineBrkts: wml.NewCombineBrackets(wml.CombineBracketsRound),
				Vert:         wml.NewOnOff(wml.OnOffOff),
				VertCompress: wml.NewOnOff(wml.OnOffOn),
			},
		},
		{
			name:     "Only ID set",
			inputXML: `<w:eastAsianLayout w:id="2"></w:eastAsianLayout>`,
			expected: wml.EALayout{
				ID: wml.NewInt(2),
			},
		},
		{
			name:     "Only Combine set",
			inputXML: `<w:eastAsianLayout w:combine="on"></w:eastAsianLayout>`,
			expected: wml.EALayout{
				Combine: wml.NewOnOff(wml.OnOffOn),
			},
		},
		{
			name:     "Only CombineBrkts set",
			inputXML: `<w:eastAsianLayout w:combineBrackets="square"></w:eastAsianLayout>`,
			expected: wml.EALayout{
				CombineBrkts: wml.NewCombineBrackets(wml.CombineBracketsSquare),
			},
		},
		{
			name:     "Only Vert set",
			inputXML: `<w:eastAsianLayout w:vert="off"></w:eastAsianLayout>`,
			expected: wml.EALayout{
				Vert: wml.NewOnOff(wml.OnOffOff),
			},
		},
		{
			name:     "Only VertCompress set",
			inputXML: `<w:eastAsianLayout w:vertCompress="on"></w:eastAsianLayout>`,
			expected: wml.EALayout{
				VertCompress: wml.NewOnOff(wml.OnOffOn),
			},
		},
		{
			name:     "No attributes set",
			inputXML: `<w:eastAsianLayout></w:eastAsianLayout>`,
			expected: wml.EALayout{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var layout wml.EALayout
			err := xml.Unmarshal([]byte(tt.inputXML), &layout)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, layout, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
