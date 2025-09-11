package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

// TestShadingFromStr tests the ShadingFromStr function with a few example values.
func TestShadingFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.ShadingType
		hasError bool
	}{
		{"nil", wml.ShdNil, false},
		{"solid", wml.ShdSolid, false},
		{"horzStripe", wml.ShdHorzStripe, false},
		{"pct50", wml.ShdPct50, false},
		{"invalid", "", true},
	}

	for _, test := range tests {
		result, err := wml.ShadingTypeFromStr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("ShadingFromStr(%q) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("ShadingFromStr(%q) = %v, want %v", test.input, result, test.expected)
		}
	}
}

// TestUnmarshalXMLAttr tests the UnmarshalXMLAttr method for the ShadingStruct type.
func TestUnmarshalXMLAttr(t *testing.T) {
	tests := []struct {
		input    xml.Attr
		expected wml.ShadingType
		hasError bool
	}{
		{xml.Attr{Name: xml.Name{Local: "pattern"}, Value: "diagStripe"}, wml.ShdDiagStripe, false},
		{xml.Attr{Name: xml.Name{Local: "pattern"}, Value: "thinHorzCross"}, wml.ShdThinHorzCross, false},
		{xml.Attr{Name: xml.Name{Local: "pattern"}, Value: "invalid"}, "", true},
	}

	for _, test := range tests {
		var result wml.ShadingType
		err := result.UnmarshalXMLAttr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("UnmarshalXMLAttr(%v) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("UnmarshalXMLAttr(%v) = %v, want %v", test.input, result, test.expected)
		}
	}
}
func TestShd_MarshalXML(t *testing.T) {
	themeColor1 := wml.ThemeColorAccent2
	themeFill1 := wml.ThemeColorAccent1
	tests := []struct {
		name     string
		shading  wml.ShadingStruct
		expected string
	}{
		{
			name: "Basic Shd with Val",
			shading: wml.ShadingStruct{
				Val: wml.ShdClear,
			},
			expected: `<w:shd w:val="clear"></w:shd>`,
		},
		{
			name: "Shd with all attributes",
			shading: wml.ShadingStruct{
				Val:              wml.ShdSolid,
				Color_v:          wml.NewString("FFFFFF"),
				ThemeColor_v:     &themeColor1,
				ThemeFill_v:      &themeFill1,
				ThemeTint_v:      wml.NewString("500"),
				ThemeShade_v:     wml.NewString("200"),
				Fill_v:           wml.NewString("000000"),
				ThemeFillTint_v:  wml.NewString("600"),
				ThemeFillShade_v: wml.NewString("300"),
			},
			expected: `<w:shd w:val="solid" w:color="FFFFFF" w:themeColor="accent2" w:fill="000000" w:themeFill="accent1" w:themeTint="500" w:themeShade="200" w:themeFillTint="600" w:themeFillShade="300"></w:shd>`,
		},
		{
			name: "Shd with some attributes nil",
			shading: wml.ShadingStruct{
				Val:              wml.ShdDiagStripe,
				ThemeColor_v:     &themeColor1,
				ThemeFill_v:      &themeFill1,
				ThemeTint_v:      wml.NewString("500"),
				ThemeFillTint_v:  wml.NewString("600"),
				ThemeFillShade_v: wml.NewString("300"),
			},
			expected: `<w:shd w:val="diagStripe" w:themeColor="accent2" w:themeFill="accent1" w:themeTint="500" w:themeFillTint="600" w:themeFillShade="300"></w:shd>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			enc := xml.NewEncoder(&b)
			start := xml.StartElement{Name: xml.Name{Local: "w:shd"}}
			err := tt.shading.MarshalXML(enc, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			enc.Flush()

			result := b.String()
			if result != tt.expected {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expected, result)
			}
		})
	}
}

func TestShd_UnmarshalXML(t *testing.T) {
	themeColor1 := wml.ThemeColorAccent2
	themeFill1 := wml.ThemeColorAccent1
	tests := []struct {
		name        string
		inputXML    string
		expectedShd wml.ShadingStruct
	}{
		{
			name:     "Basic Shd with Val",
			inputXML: `<w:shd w:val="clear"></w:shd>`,
			expectedShd: wml.ShadingStruct{
				Val: wml.ShdClear,
			},
		},
		{
			name:     "Shd with all attributes",
			inputXML: `<w:shd w:val="solid" w:color="FFFFFF" w:themeColor="accent2" w:themeFill="accent1" w:themeTint="500" w:themeShade="200" w:fill="000000" w:themeFillTint="600" w:themeFillShade="300"></w:shd>`,
			expectedShd: wml.ShadingStruct{
				Val:              wml.ShdSolid,
				Color_v:          wml.NewString("FFFFFF"),
				ThemeColor_v:     &themeColor1,
				ThemeFill_v:      &themeFill1,
				ThemeTint_v:      wml.NewString("500"),
				ThemeShade_v:     wml.NewString("200"),
				Fill_v:           wml.NewString("000000"),
				ThemeFillTint_v:  wml.NewString("600"),
				ThemeFillShade_v: wml.NewString("300"),
			},
		},
		{
			name:     "Shd with some attributes missing",
			inputXML: `<w:shd w:val="diagStripe" w:themeColor="accent2" w:themeFill="accent1" w:themeTint="500" w:themeFillTint="600" w:themeFillShade="300"></w:shd>`,
			expectedShd: wml.ShadingStruct{
				Val:              wml.ShdDiagStripe,
				ThemeColor_v:     &themeColor1,
				ThemeFill_v:      &themeFill1,
				ThemeTint_v:      wml.NewString("500"),
				ThemeFillTint_v:  wml.NewString("600"),
				ThemeFillShade_v: wml.NewString("300"),
			},
		},
		{
			name:        "Invalid XML",
			inputXML:    `<w:shd invalidattr="invalid"></w:shd>`,
			expectedShd: wml.ShadingStruct{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.ShadingStruct
			err := xml.Unmarshal([]byte(tt.inputXML), &result)

			if err != nil {
				t.Fatalf("Error during unmarshaling: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expectedShd, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
