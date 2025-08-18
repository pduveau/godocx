package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestLatentStyle_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		latent   ctypes.LatentStyle
		expected string
	}{
		{
			name: "All attributes set",
			latent: ctypes.LatentStyle{
				DefLockedState:    stypes.NewOnOff(stypes.OnOffOn),
				DefUIPriority:     stypes.NewInt(99),
				DefSemiHidden:     stypes.NewOnOff(stypes.OnOffOn),
				DefUnhideWhenUsed: stypes.NewOnOff(stypes.OnOffOn),
				DefQFormat:        stypes.NewOnOff(stypes.OnOffOn),
				Count:             stypes.NewInt(3),
				LsdExceptions: []ctypes.LsdException{
					{
						Name:           "Heading1",
						Locked:         stypes.NewOnOff(stypes.OnOffOn),
						UIPriority:     stypes.NewInt(99),
						SemiHidden:     stypes.NewOnOff(stypes.OnOffOn),
						UnhideWhenUsed: stypes.NewOnOff(stypes.OnOffOn),
						QFormat:        stypes.NewOnOff(stypes.OnOffOn),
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
			latent: ctypes.LatentStyle{
				LsdExceptions: []ctypes.LsdException{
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
		expected ctypes.LatentStyle
	}{
		{
			name: "All attributes set",
			inputXML: `<w:latentStyles w:defLockedState="on" w:defUIPriority="99" w:defSemiHidden="on" w:defUnhideWhenUsed="on" w:defQFormat="on" w:count="3">
				<w:lsdException w:name="Heading1" w:locked="on" w:uiPriority="99" w:semiHidden="on" w:unhideWhenUsed="on" w:qFormat="on"></w:lsdException>
				<w:lsdException w:name="Heading2"></w:lsdException>
			</w:latentStyles>`,
			expected: ctypes.LatentStyle{
				DefLockedState:    stypes.NewOnOff(stypes.OnOffOn),
				DefUIPriority:     stypes.NewInt(99),
				DefSemiHidden:     stypes.NewOnOff(stypes.OnOffOn),
				DefUnhideWhenUsed: stypes.NewOnOff(stypes.OnOffOn),
				DefQFormat:        stypes.NewOnOff(stypes.OnOffOn),
				Count:             stypes.NewInt(3),
				LsdExceptions: []ctypes.LsdException{
					{
						Name:           "Heading1",
						Locked:         stypes.NewOnOff(stypes.OnOffOn),
						UIPriority:     stypes.NewInt(99),
						SemiHidden:     stypes.NewOnOff(stypes.OnOffOn),
						UnhideWhenUsed: stypes.NewOnOff(stypes.OnOffOn),
						QFormat:        stypes.NewOnOff(stypes.OnOffOn),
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
			expected: ctypes.LatentStyle{
				LsdExceptions: []ctypes.LsdException{
					{
						Name: "Heading1",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var latent ctypes.LatentStyle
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
