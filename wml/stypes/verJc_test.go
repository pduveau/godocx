package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestVerticalJc_MarshalXMLAttr(t *testing.T) {
	tests := []struct {
		name     string
		input    stypes.VerticalJc
		expected xml.Attr
	}{
		{
			name:     "Marshal 'top'",
			input:    stypes.VerticalJcTop,
			expected: xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "top"},
		},
		{
			name:     "Marshal 'center'",
			input:    stypes.VerticalJcCenter,
			expected: xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "center"},
		},
		{
			name:     "Marshal 'both'",
			input:    stypes.VerticalJcBoth,
			expected: xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "both"},
		},
		{
			name:     "Marshal 'bottom'",
			input:    stypes.VerticalJcBottom,
			expected: xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "bottom"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attr, err := tt.input.MarshalXMLAttr(xml.Name{Local: "alignment"})
			if err != nil {
				t.Fatalf("Error marshaling XML attribute: %v", err)
			}

			if attr.Name.Local != "alignment" {
				t.Errorf("Expected attribute name 'alignment', got '%s'", attr.Name.Local)
			}

			if attr.Value != tt.expected.Value {
				t.Errorf("Expected attribute value '%s', got '%s'", tt.expected.Value, attr.Value)
			}
		})
	}
}

func TestVerticalJc_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		name     string
		input    xml.Attr
		expected stypes.VerticalJc
	}{
		{
			name:     "Unmarshal attribute 'top'",
			input:    xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "top"},
			expected: stypes.VerticalJcTop,
		},
		{
			name:     "Unmarshal attribute 'center'",
			input:    xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "center"},
			expected: stypes.VerticalJcCenter,
		},
		{
			name:     "Unmarshal attribute 'both'",
			input:    xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "both"},
			expected: stypes.VerticalJcBoth,
		},
		{
			name:     "Unmarshal attribute 'bottom'",
			input:    xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "bottom"},
			expected: stypes.VerticalJcBottom,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v stypes.VerticalJc
			err := v.UnmarshalXMLAttr(tt.input)
			if err != nil {
				t.Fatalf("Error unmarshaling XML attribute: %v", err)
			}

			if v != tt.expected {
				t.Errorf("Expected VerticalJc '%s', got '%s'", tt.expected, v)
			}
		})
	}
}

func TestVerticalJc_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	input := xml.Attr{Name: xml.Name{Local: "alignment"}, Value: "invalid"}

	var v stypes.VerticalJc
	err := v.UnmarshalXMLAttr(input)
	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "unexpected value for VerticalJc: invalid"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
