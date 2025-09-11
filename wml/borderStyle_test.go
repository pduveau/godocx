package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

// TestBorderStyleFromStr tests the BorderStyleFromStr function with a few example values.
func TestBorderStyleFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.BorderStyle
		hasError bool
	}{
		{"nil", wml.BorderStyleNil, false},
		{"single", wml.BorderStyleSingle, false},
		{"double", wml.BorderStyleDouble, false},
		{"invalid", "", true},
	}

	for _, test := range tests {
		result, err := wml.BorderStyleFromStr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("BorderStyleFromStr(%q) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("BorderStyleFromStr(%q) = %v, want %v", test.input, result, test.expected)
		}
	}
}

// TestUnmarshalXMLAttr tests the UnmarshalXMLAttr method for the wml.BorderStyle type.
func TestBorderStyleUnmarshal(t *testing.T) {
	tests := []struct {
		input    xml.Attr
		expected wml.BorderStyle
		hasError bool
	}{
		{xml.Attr{Name: xml.Name{Local: "border"}, Value: "dotted"}, wml.BorderStyleDotted, false},
		{xml.Attr{Name: xml.Name{Local: "border"}, Value: "dashed"}, wml.BorderStyleDashed, false},
		{xml.Attr{Name: xml.Name{Local: "border"}, Value: "invalid"}, "", true},
	}

	for _, test := range tests {
		var result wml.BorderStyle
		err := result.UnmarshalXMLAttr(test.input)
		if (err != nil) != test.hasError {
			t.Errorf("UnmarshalXMLAttr(%v) error = %v, hasError %v", test.input, err, test.hasError)
		}
		if result != test.expected {
			t.Errorf("UnmarshalXMLAttr(%v) = %v, want %v", test.input, result, test.expected)
		}
	}
}
