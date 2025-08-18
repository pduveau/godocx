package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

// TestBorderStyleFromStr tests the BorderStyleFromStr function with a few example values.
func TestBorderStyleFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.BorderStyle
		hasError bool
	}{
		{"nil", stypes.BorderStyleNil, false},
		{"single", stypes.BorderStyleSingle, false},
		{"double", stypes.BorderStyleDouble, false},
		{"invalid", "", true},
	}

	for _, test := range tests {
		result, err := stypes.BorderStyleFromStr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("BorderStyleFromStr(%q) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("BorderStyleFromStr(%q) = %v, want %v", test.input, result, test.expected)
		}
	}
}

// TestUnmarshalXMLAttr tests the UnmarshalXMLAttr method for the stypes.BorderStyle type.
func TestBorderStyleUnmarshal(t *testing.T) {
	tests := []struct {
		input    xml.Attr
		expected stypes.BorderStyle
		hasError bool
	}{
		{xml.Attr{Name: xml.Name{Local: "border"}, Value: "dotted"}, stypes.BorderStyleDotted, false},
		{xml.Attr{Name: xml.Name{Local: "border"}, Value: "dashed"}, stypes.BorderStyleDashed, false},
		{xml.Attr{Name: xml.Name{Local: "border"}, Value: "invalid"}, "", true},
	}

	for _, test := range tests {
		var result stypes.BorderStyle
		err := result.UnmarshalXMLAttr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("UnmarshalXMLAttr(%v) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("UnmarshalXMLAttr(%v) = %v, want %v", test.input, result, test.expected)
		}
	}
}
