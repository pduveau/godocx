package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestRunProperty_MarshalXML(t *testing.T) {
	// trueOptBool :=wml.NewOptBool(true)
	tests := []struct {
		name     string
		prop     wml.RunProperty
		expected string
	}{
		{
			name: "All attributes set",
			prop: wml.RunProperty{
				Bold_v:         &wml.OnOff{},
				BoldCS_v:       &wml.OnOff{},
				Italic_v:       &wml.OnOff{},
				ItalicCS_v:     &wml.OnOff{},
				Strike_v:       &wml.OnOff{},
				DoubleStrike_v: &wml.OnOff{},
				Outline_v:      &wml.OnOff{},
				Shadow_v:       &wml.OnOff{},
				Caps_v:         &wml.OnOff{},
				SmallCaps_v:    &wml.OnOff{},
				Emboss_v:       &wml.OnOff{},
				Imprint_v:      &wml.OnOff{},
				NoGrammar_v:    &wml.OnOff{},
				SnapToGrid_v:   &wml.OnOff{},
				Vanish_v:       &wml.OnOff{},
				WebHidden_v:    &wml.OnOff{},
				RightToLeft_v:  &wml.OnOff{},
				CSFormat_v:     &wml.OnOff{},
				SpecVanish_v:   &wml.OnOff{},
				OMath_v:        &wml.OnOff{},
				Kern_v:         wml.NewUint64Elem(20),
				Spacing_v:      wml.NewDecimalNum(100),
				Style_v:        wml.NewCTString("Heading1"),
				Position_v:     wml.NewDecimalNum(10),
			},
			expected: `<w:rPr><w:rStyle w:val="Heading1"></w:rStyle><w:b></w:b><w:bCs></w:bCs><w:i></w:i><w:iCs></w:iCs><w:caps></w:caps><w:smallCaps></w:smallCaps><w:strike></w:strike><w:dstrike></w:dstrike><w:outline></w:outline><w:shadow></w:shadow><w:emboss></w:emboss><w:imprint></w:imprint><w:noProof></w:noProof><w:snapToGrid></w:snapToGrid><w:vanish></w:vanish><w:webHidden></w:webHidden><w:spacing w:val="100"></w:spacing><w:kern w:val="20"></w:kern><w:position w:val="10"></w:position><w:rtl></w:rtl><w:cs></w:cs><w:specVanish></w:specVanish><w:oMath></w:oMath></w:rPr>`,
		},
		{
			name: "Only Bold set",
			prop: wml.RunProperty{
				Bold_v: &wml.OnOff{},
			},
			expected: `<w:rPr><w:b></w:b></w:rPr>`,
		},
		{
			name:     "No attributes set",
			prop:     wml.RunProperty{},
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
		expected wml.RunProperty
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
			expected: wml.RunProperty{
				Bold_v:         &wml.OnOff{},
				BoldCS_v:       &wml.OnOff{},
				Italic_v:       &wml.OnOff{},
				ItalicCS_v:     &wml.OnOff{},
				Strike_v:       &wml.OnOff{},
				DoubleStrike_v: &wml.OnOff{},
				Outline_v:      &wml.OnOff{},
				Shadow_v:       &wml.OnOff{},
				Caps_v:         &wml.OnOff{},
				SmallCaps_v:    &wml.OnOff{},
				Emboss_v:       &wml.OnOff{},
				Imprint_v:      &wml.OnOff{},
				NoGrammar_v:    &wml.OnOff{},
				SnapToGrid_v:   &wml.OnOff{},
				Vanish_v:       &wml.OnOff{},
				WebHidden_v:    &wml.OnOff{},
				RightToLeft_v:  &wml.OnOff{},
				CSFormat_v:     &wml.OnOff{},
				SpecVanish_v:   &wml.OnOff{},
				OMath_v:        &wml.OnOff{},
				Kern_v:         wml.NewUint64Elem(20),
				Spacing_v:      wml.NewDecimalNum(100),
				Style_v:        wml.NewCTString("Heading1"),
				Position_v:     wml.NewDecimalNum(10),
			},
		},
		{
			name:     "Only Bold set",
			inputXML: `<w:rPr><w:b/></w:rPr>`,
			expected: wml.RunProperty{
				Bold_v: &wml.OnOff{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.RunProperty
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
