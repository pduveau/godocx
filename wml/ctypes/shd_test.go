package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestShd_MarshalXML(t *testing.T) {
	themeColor1 := stypes.ThemeColorAccent2
	themeFill1 := stypes.ThemeColorAccent1
	tests := []struct {
		name     string
		shading  ctypes.Shading
		expected string
	}{
		{
			name: "Basic Shd with Val",
			shading: ctypes.Shading{
				Val: stypes.ShdClear,
			},
			expected: `<w:shd w:val="clear"></w:shd>`,
		},
		{
			name: "Shd with all attributes",
			shading: ctypes.Shading{
				Val:            stypes.ShdSolid,
				Color:          stypes.NewString("FFFFFF"),
				ThemeColor:     &themeColor1,
				ThemeFill:      &themeFill1,
				ThemeTint:      stypes.NewString("500"),
				ThemeShade:     stypes.NewString("200"),
				Fill:           stypes.NewString("000000"),
				ThemeFillTint:  stypes.NewString("600"),
				ThemeFillShade: stypes.NewString("300"),
			},
			expected: `<w:shd w:val="solid" w:color="FFFFFF" w:themeColor="accent2" w:fill="000000" w:themeFill="accent1" w:themeTint="500" w:themeShade="200" w:themeFillTint="600" w:themeFillShade="300"></w:shd>`,
		},
		{
			name: "Shd with some attributes nil",
			shading: ctypes.Shading{
				Val:            stypes.ShdDiagStripe,
				ThemeColor:     &themeColor1,
				ThemeFill:      &themeFill1,
				ThemeTint:      stypes.NewString("500"),
				ThemeFillTint:  stypes.NewString("600"),
				ThemeFillShade: stypes.NewString("300"),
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
	themeColor1 := stypes.ThemeColorAccent2
	themeFill1 := stypes.ThemeColorAccent1
	tests := []struct {
		name        string
		inputXML    string
		expectedShd ctypes.Shading
	}{
		{
			name:     "Basic Shd with Val",
			inputXML: `<w:shd w:val="clear"></w:shd>`,
			expectedShd: ctypes.Shading{
				Val: stypes.ShdClear,
			},
		},
		{
			name:     "Shd with all attributes",
			inputXML: `<w:shd w:val="solid" w:color="FFFFFF" w:themeColor="accent2" w:themeFill="accent1" w:themeTint="500" w:themeShade="200" w:fill="000000" w:themeFillTint="600" w:themeFillShade="300"></w:shd>`,
			expectedShd: ctypes.Shading{
				Val:            stypes.ShdSolid,
				Color:          stypes.NewString("FFFFFF"),
				ThemeColor:     &themeColor1,
				ThemeFill:      &themeFill1,
				ThemeTint:      stypes.NewString("500"),
				ThemeShade:     stypes.NewString("200"),
				Fill:           stypes.NewString("000000"),
				ThemeFillTint:  stypes.NewString("600"),
				ThemeFillShade: stypes.NewString("300"),
			},
		},
		{
			name:     "Shd with some attributes missing",
			inputXML: `<w:shd w:val="diagStripe" w:themeColor="accent2" w:themeFill="accent1" w:themeTint="500" w:themeFillTint="600" w:themeFillShade="300"></w:shd>`,
			expectedShd: ctypes.Shading{
				Val:            stypes.ShdDiagStripe,
				ThemeColor:     &themeColor1,
				ThemeFill:      &themeFill1,
				ThemeTint:      stypes.NewString("500"),
				ThemeFillTint:  stypes.NewString("600"),
				ThemeFillShade: stypes.NewString("300"),
			},
		},
		{
			name:        "Invalid XML",
			inputXML:    `<w:shd invalidattr="invalid"></w:shd>`,
			expectedShd: ctypes.Shading{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.Shading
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
