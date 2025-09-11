package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestSectionProp_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.SectionProp
		expected string
	}{
		{
			name: "All attributes",
			input: ctypes.SectionProp{
				HeaderReference: []ctypes.HeaderReference{{Type: "default", ID: "rId1"}},
				FooterReference: []ctypes.FooterReference{{Type: "default", ID: "rId2"}},
				PageSize: &ctypes.PageSize{
					Width:  stypes.NewUint64(12240),
					Height: stypes.NewUint64(15840),
				},
				Type:       ctypes.NewGenSingleStrVal(stypes.SectionMarkNextPage),
				PageMargin: &ctypes.PageMargin{Top: stypes.NewInt(1440), Bottom: stypes.NewInt(1440), Left: stypes.NewInt(1440), Right: stypes.NewInt(1440)},
				PageNum:    &ctypes.PageNumbering{Format: stypes.NumFmtDecimal},
				FormProt:   ctypes.NewGenSingleStrVal(stypes.OnOffTrue),
				TitlePg:    ctypes.NewGenSingleStrVal(stypes.OnOffTrue),
				TextDir:    ctypes.NewGenSingleStrVal(stypes.TextDirectionLeftToRightTopToBottom),
				DocGrid:    &ctypes.DocGrid{Type: "default", LinePitch: stypes.NewInt(360)},
			},
			expected: `<w:sectPr><w:headerReference w:type="default" r:id="rId1"></w:headerReference><w:footerReference w:type="default" r:id="rId2"></w:footerReference><w:type w:val="nextPage"></w:type><w:pgSz w:w="12240" w:h="15840"></w:pgSz><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"></w:pgMar><w:pgNumType w:fmt="decimal"></w:pgNumType><w:formProt w:val="true"></w:formProt><w:titlePg w:val="true"></w:titlePg><w:textDirection w:val="lrTb"></w:textDirection><w:docGrid w:type="default" w:linePitch="360"></w:docGrid></w:sectPr>`,
		},
		{
			name:     "No attributes",
			input:    ctypes.SectionProp{},
			expected: `<w:sectPr></w:sectPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:sectPr"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if err = encoder.Flush(); err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			output := result.String()
			if output != tt.expected {
				t.Errorf("XML mismatch\nExpected:\n%s\nActual:\n%s", tt.expected, output)
			}
		})
	}
}

func TestSectionProp_MarshalXML_EmptyFields(t *testing.T) {
	// Test case to ensure empty fields are not serialized
	input := ctypes.SectionProp{}

	var result strings.Builder
	encoder := xml.NewEncoder(&result)
	start := xml.StartElement{Name: xml.Name{Local: "w:sectPr"}}

	err := input.MarshalXML(encoder, start)
	if err != nil {
		t.Fatalf("Error marshaling XML: %v", err)
	}

	if err = encoder.Flush(); err != nil {
		t.Fatalf("Error marshaling XML: %v", err)
	}

	expected := `<w:sectPr></w:sectPr>`
	output := result.String()
	if output != expected {
		t.Errorf("XML mismatch\nExpected:\n%s\nActual:\n%s", expected, output)
	}
}

func TestSectionProp_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.SectionProp
	}{
		{
			name: "All attributes",
			inputXML: `<w:sectPr>
				<w:headerReference w:type="default" w:id="rId1"></w:headerReference>
				<w:footerReference w:type="default" w:id="rId2"></w:footerReference>
				<w:pgSz w:w="12240" w:h="15840"></w:pgSz>
				<w:type w:val="nextPage"></w:type>
				<w:pgMar w:top="1440" w:bottom="1440" w:left="1440" w:right="1440"></w:pgMar>
				<w:pgNumType w:fmt="decimal"></w:pgNumType>
				<w:formProt w:val="true"></w:formProt>
				<w:titlePg w:val="true"></w:titlePg>
				<w:textDirection w:val="lrTb"></w:textDirection>
				<w:docGrid w:type="default" w:linePitch="360"></w:docGrid>
			</w:sectPr>`,
			expected: ctypes.SectionProp{
				HeaderReference: []ctypes.HeaderReference{{Type: "default", ID: "rId1"}},
				FooterReference: []ctypes.FooterReference{{Type: "default", ID: "rId2"}},
				PageSize: &ctypes.PageSize{
					Width:  stypes.NewUint64(12240),
					Height: stypes.NewUint64(15840),
				},
				Type:       ctypes.NewGenSingleStrVal(stypes.SectionMarkNextPage),
				PageMargin: &ctypes.PageMargin{Top: stypes.NewInt(1440), Bottom: stypes.NewInt(1440), Left: stypes.NewInt(1440), Right: stypes.NewInt(1440)},
				PageNum:    &ctypes.PageNumbering{Format: stypes.NumFmtDecimal},
				FormProt:   ctypes.NewGenSingleStrVal(stypes.OnOffTrue),
				TitlePg:    ctypes.NewGenSingleStrVal(stypes.OnOffTrue),
				TextDir:    ctypes.NewGenSingleStrVal(stypes.TextDirectionLeftToRightTopToBottom),
				DocGrid:    &ctypes.DocGrid{Type: "default", LinePitch: stypes.NewInt(360)},
			},
		},
		{
			name:     "No attributes",
			inputXML: `<w:sectPr></w:sectPr>`,
			expected: ctypes.SectionProp{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.SectionProp

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error during unmarshaling: %v", err)
			}
			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
