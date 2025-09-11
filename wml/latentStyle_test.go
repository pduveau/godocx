package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestLatentStyle_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		latent   wml.LatentStyle
		expected string
	}{
		{
			name: "All attributes set",
			latent: wml.LatentStyle{
				DefLockedState:    wml.NewOnOff(wml.OnOffOn),
				DefUIPriority:     wml.NewInt(99),
				DefSemiHidden:     wml.NewOnOff(wml.OnOffOn),
				DefUnhideWhenUsed: wml.NewOnOff(wml.OnOffOn),
				DefQFormat:        wml.NewOnOff(wml.OnOffOn),
				Count:             wml.NewInt(3),
				LsdExceptions: []wml.LsdException{
					{
						Name:           "Heading1",
						Locked:         wml.NewOnOff(wml.OnOffOn),
						UIPriority:     wml.NewInt(99),
						SemiHidden:     wml.NewOnOff(wml.OnOffOn),
						UnhideWhenUsed: wml.NewOnOff(wml.OnOffOn),
						QFormat:        wml.NewOnOff(wml.OnOffOn),
					},
					{
						Name: "Heading2",
					},
				},
			},
			expected: `<w:latentStyles w:defLockedState="on" w:defUIPriority="99" w:defSemiHidden="on" w:defUnhideWhenUsed="on" w:defQFormat="on" w:count="3"><w:lsdException w:name="Heading1" w:locked="on" w:semiHidden="on" w:uiPriority="99" w:unhideWhenUsed="on" w:qFormat="on"></w:lsdException><w:lsdException w:name="Heading2"></w:lsdException></w:latentStyles>`,
		},
		{
			name: "Only required attributes set",
			latent: wml.LatentStyle{
				LsdExceptions: []wml.LsdException{
					{
						Name: "Heading1",
					},
				},
			},
			expected: `<w:latentStyles><w:lsdException w:name="Heading1"></w:lsdException></w:latentStyles>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			e := xml.NewEncoder(&result)
			err := tt.latent.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:latentStyles"}})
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
func TestLatentStyle_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.LatentStyle
	}{
		{
			name: "All attributes set",
			inputXML: `<w:latentStyles w:defLockedState="on" w:defUIPriority="99" w:defSemiHidden="on" w:defUnhideWhenUsed="on" w:defQFormat="on" w:count="3">
				<w:lsdException w:name="Heading1" w:locked="on" w:uiPriority="99" w:semiHidden="on" w:unhideWhenUsed="on" w:qFormat="on"></w:lsdException>
				<w:lsdException w:name="Heading2"></w:lsdException>
			</w:latentStyles>`,
			expected: wml.LatentStyle{
				DefLockedState:    wml.NewOnOff(wml.OnOffOn),
				DefUIPriority:     wml.NewInt(99),
				DefSemiHidden:     wml.NewOnOff(wml.OnOffOn),
				DefUnhideWhenUsed: wml.NewOnOff(wml.OnOffOn),
				DefQFormat:        wml.NewOnOff(wml.OnOffOn),
				Count:             wml.NewInt(3),
				LsdExceptions: []wml.LsdException{
					{
						Name:           "Heading1",
						Locked:         wml.NewOnOff(wml.OnOffOn),
						UIPriority:     wml.NewInt(99),
						SemiHidden:     wml.NewOnOff(wml.OnOffOn),
						UnhideWhenUsed: wml.NewOnOff(wml.OnOffOn),
						QFormat:        wml.NewOnOff(wml.OnOffOn),
					},
					{
						Name: "Heading2",
					},
				},
			},
		},
		{
			name: "Only required attributes set",
			inputXML: `<w:latentStyles>
				<w:lsdException w:name="Heading1"></w:lsdException>
			</w:latentStyles>`,
			expected: wml.LatentStyle{
				LsdExceptions: []wml.LsdException{
					{
						Name: "Heading1",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var latent wml.LatentStyle
			err := xml.Unmarshal([]byte(tt.inputXML), &latent)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, latent, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
