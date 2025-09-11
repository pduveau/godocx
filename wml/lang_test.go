package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestLang_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		lang     wml.Lang
		expected string
	}{
		{
			name:     "All attributes set",
			lang:     wml.Lang{Val: wml.NewString("en-US"), EastAsia: wml.NewString("ja-JP"), Bidi: wml.NewString("ar-SA")},
			expected: `<w:lang w:val="en-US" w:eastAsia="ja-JP" w:bidi="ar-SA"></w:lang>`,
		},
		{
			name:     "Only val set",
			lang:     wml.Lang{Val: wml.NewString("en-US")},
			expected: `<w:lang w:val="en-US"></w:lang>`,
		},
		{
			name:     "Only eastAsia set",
			lang:     wml.Lang{EastAsia: wml.NewString("ja-JP")},
			expected: `<w:lang w:eastAsia="ja-JP"></w:lang>`,
		},
		{
			name:     "Only bidi set",
			lang:     wml.Lang{Bidi: wml.NewString("ar-SA")},
			expected: `<w:lang w:bidi="ar-SA"></w:lang>`,
		},
		{
			name:     "No attributes set",
			lang:     wml.Lang{},
			expected: `<w:lang></w:lang>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			e := xml.NewEncoder(&result)
			err := tt.lang.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:lang"}})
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

func TestLang_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.Lang
	}{
		{
			name:     "All attributes set",
			inputXML: `<w:lang w:val="en-US" w:eastAsia="ja-JP" w:bidi="ar-SA"></w:lang>`,
			expected: wml.Lang{Val: wml.NewString("en-US"), EastAsia: wml.NewString("ja-JP"), Bidi: wml.NewString("ar-SA")},
		},
		{
			name:     "Only val set",
			inputXML: `<w:lang w:val="en-US"></w:lang>`,
			expected: wml.Lang{Val: wml.NewString("en-US")},
		},
		{
			name:     "Only eastAsia set",
			inputXML: `<w:lang w:eastAsia="ja-JP"></w:lang>`,
			expected: wml.Lang{EastAsia: wml.NewString("ja-JP")},
		},
		{
			name:     "Only bidi set",
			inputXML: `<w:lang w:bidi="ar-SA"></w:lang>`,
			expected: wml.Lang{Bidi: wml.NewString("ar-SA")},
		},
		{
			name:     "No attributes set",
			inputXML: `<w:lang></w:lang>`,
			expected: wml.Lang{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var lang wml.Lang
			err := xml.Unmarshal([]byte(tt.inputXML), &lang)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, lang, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
