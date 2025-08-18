package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
)

func TestRunProperty_MarshalXML(t *testing.T) {
	// trueOptBool := types.NewOptBool(true)
	tests := []struct {
		name     string
		prop     ctypes.RunProperty
		expected string
	}{
		{
			name: "All attributes set",
			prop: ctypes.RunProperty{
				Bold:         &ctypes.OnOff{},
				BoldCS:       &ctypes.OnOff{},
				Italic:       &ctypes.OnOff{},
				ItalicCS:     &ctypes.OnOff{},
				Strike:       &ctypes.OnOff{},
				DoubleStrike: &ctypes.OnOff{},
				Outline:      &ctypes.OnOff{},
				Shadow:       &ctypes.OnOff{},
				Caps:         &ctypes.OnOff{},
				SmallCaps:    &ctypes.OnOff{},
				Emboss:       &ctypes.OnOff{},
				Imprint:      &ctypes.OnOff{},
				NoGrammar:    &ctypes.OnOff{},
				SnapToGrid:   &ctypes.OnOff{},
				Vanish:       &ctypes.OnOff{},
				WebHidden:    &ctypes.OnOff{},
				RightToLeft:  &ctypes.OnOff{},
				CSFormat:     &ctypes.OnOff{},
				SpecVanish:   &ctypes.OnOff{},
				OMath:        &ctypes.OnOff{},
				Kern:         ctypes.NewUint64Elem(20),
				Spacing:      ctypes.NewDecimalNum(100),
				Style:        ctypes.NewCTString("Heading1"),
				Position:     ctypes.NewDecimalNum(10),
			},
			expected: `<w:rPr><w:rStyle w:val="Heading1"></w:rStyle><w:b></w:b><w:bCs></w:bCs><w:i></w:i><w:iCs></w:iCs><w:caps></w:caps><w:smallCaps></w:smallCaps><w:strike></w:strike><w:dstrike></w:dstrike><w:outline></w:outline><w:shadow></w:shadow><w:emboss></w:emboss><w:imprint></w:imprint><w:noProof></w:noProof><w:snapToGrid></w:snapToGrid><w:vanish></w:vanish><w:webHidden></w:webHidden><w:spacing w:val="100"></w:spacing><w:kern w:val="20"></w:kern><w:position w:val="10"></w:position><w:rtl></w:rtl><w:cs></w:cs><w:specVanish></w:specVanish><w:oMath></w:oMath></w:rPr>`,
		},
		{
			name: "Only Bold set",
			prop: ctypes.RunProperty{
				Bold: &ctypes.OnOff{},
			},
			expected: `<w:rPr><w:b></w:b></w:rPr>`,
		},
		{
			name:     "No attributes set",
			prop:     ctypes.RunProperty{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			e := xml.NewEncoder(&result)
			err := tt.prop.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:rPr"}})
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

func TestRunProperty_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.RunProperty
	}{
		{
			name: "All attributes set",
			inputXML: `<w:rPr>
				<w:rStyle w:val="Heading1"></w:rStyle>
				<w:b></w:b>
				<w:bCs></w:bCs>
				<w:i></w:i>
				<w:iCs></w:iCs>
				<w:caps></w:caps>
				<w:smallCaps></w:smallCaps>
				<w:strike></w:strike>
				<w:dstrike></w:dstrike>
				<w:outline></w:outline>
				<w:shadow></w:shadow>
				<w:emboss></w:emboss>
				<w:imprint></w:imprint>
				<w:noProof></w:noProof>
				<w:snapToGrid></w:snapToGrid>
				<w:vanish></w:vanish>
				<w:webHidden></w:webHidden>
				<w:spacing w:val="100"></w:spacing>
				<w:kern w:val="20"></w:kern>
				<w:position w:val="10"></w:position>
				<w:rtl></w:rtl>
				<w:cs></w:cs>
				<w:specVanish></w:specVanish>
				<w:oMath></w:oMath>
			</w:rPr>`,
			expected: ctypes.RunProperty{
				Bold:         &ctypes.OnOff{},
				BoldCS:       &ctypes.OnOff{},
				Italic:       &ctypes.OnOff{},
				ItalicCS:     &ctypes.OnOff{},
				Strike:       &ctypes.OnOff{},
				DoubleStrike: &ctypes.OnOff{},
				Outline:      &ctypes.OnOff{},
				Shadow:       &ctypes.OnOff{},
				Caps:         &ctypes.OnOff{},
				SmallCaps:    &ctypes.OnOff{},
				Emboss:       &ctypes.OnOff{},
				Imprint:      &ctypes.OnOff{},
				NoGrammar:    &ctypes.OnOff{},
				SnapToGrid:   &ctypes.OnOff{},
				Vanish:       &ctypes.OnOff{},
				WebHidden:    &ctypes.OnOff{},
				RightToLeft:  &ctypes.OnOff{},
				CSFormat:     &ctypes.OnOff{},
				SpecVanish:   &ctypes.OnOff{},
				OMath:        &ctypes.OnOff{},
				Kern:         ctypes.NewUint64Elem(20),
				Spacing:      ctypes.NewDecimalNum(100),
				Style:        ctypes.NewCTString("Heading1"),
				Position:     ctypes.NewDecimalNum(10),
			},
		},
		{
			name:     "Only Bold set",
			inputXML: `<w:rPr><w:b/></w:rPr>`,
			expected: ctypes.RunProperty{
				Bold: &ctypes.OnOff{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.RunProperty
			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
