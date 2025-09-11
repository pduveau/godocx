package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

// TestThemeColorFromStr tests the wml.ThemeColorFromStr function with a few example values.
func TestThemeColorFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.ThemeColor
		hasError bool
	}{
		{"dark1", wml.ThemeColorDark1, false},
		{"light2", wml.ThemeColorLight2, false},
		{"accent5", wml.ThemeColorAccent5, false},
		{"invalid", "", true},
	}

	for _, test := range tests {
		result, err := wml.ThemeColorFromStr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("ThemeColorFromStr(%q) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("ThemeColorFromStr(%q) = %v, want %v", test.input, result, test.expected)
		}
	}
}

// TestUnmarshalXMLAttr tests the UnmarshalXMLAttr method for the wml.ThemeColor type.
func TestThemeColorUnmarshal(t *testing.T) {
	tests := []struct {
		input    xml.Attr
		expected wml.ThemeColor
		hasError bool
	}{
		{xml.Attr{Name: xml.Name{Local: "color"}, Value: "accent3"}, wml.ThemeColorAccent3, false},
		{xml.Attr{Name: xml.Name{Local: "color"}, Value: "background2"}, wml.ThemeColorBackground2, false},
		{xml.Attr{Name: xml.Name{Local: "color"}, Value: "invalid"}, "", true},
	}

	for _, test := range tests {
		var result wml.ThemeColor
		err := result.UnmarshalXMLAttr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("UnmarshalXMLAttr(%v) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("UnmarshalXMLAttr(%v) = %v, want %v", test.input, result, test.expected)
		}
	}
}
