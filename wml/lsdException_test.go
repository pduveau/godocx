package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestLsdException_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		lsd      wml.LsdException
		expected string
	}{
		{
			name: "All attributes set",
			lsd: wml.LsdException{
				Name:           "Heading1",
				Locked:         wml.NewOnOff(wml.OnOffOn),
				UIPriority:     wml.NewInt(99),
				SemiHidden:     wml.NewOnOff(wml.OnOffOn),
				UnhideWhenUsed: wml.NewOnOff(wml.OnOffOn),
				QFormat:        wml.NewOnOff(wml.OnOffOn),
			},
			expected: `<w:lsdException w:name="Heading1" w:locked="on" w:semiHidden="on" w:uiPriority="99" w:unhideWhenUsed="on" w:qFormat="on"></w:lsdException>`,
		},
		{
			name: "Only name set",
			lsd: wml.LsdException{
				Name: "Heading2",
			},
			expected: `<w:lsdException w:name="Heading2"></w:lsdException>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			e := xml.NewEncoder(&result)
			err := tt.lsd.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "LsdException"}})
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

func TestLsdException_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.LsdException
	}{
		{
			name:     "All attributes set",
			inputXML: `<w:lsdException w:name="Heading1" w:locked="on" w:uiPriority="99" w:semiHidden="on" w:unhideWhenUsed="on" w:qFormat="on"></w:lsdException>`,
			expected: wml.LsdException{
				Name:           "Heading1",
				Locked:         wml.NewOnOff(wml.OnOffOn),
				UIPriority:     wml.NewInt(99),
				SemiHidden:     wml.NewOnOff(wml.OnOffOn),
				UnhideWhenUsed: wml.NewOnOff(wml.OnOffOn),
				QFormat:        wml.NewOnOff(wml.OnOffOn),
			},
		},
		{
			name:     "Only name set",
			inputXML: `<w:lsdException w:name="Heading2"></w:lsdException>`,
			expected: wml.LsdException{
				Name: "Heading2",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var lsd wml.LsdException
			err := xml.Unmarshal([]byte(tt.inputXML), &lsd)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, lsd, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
