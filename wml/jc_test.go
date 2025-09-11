package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestJustificationFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.Justification
	}{
		{"left", wml.JustificationLeft},
		{"center", wml.JustificationCenter},
		{"right", wml.JustificationRight},
		{"both", wml.JustificationBoth},
		{"mediumKashida", wml.JustificationMediumKashida},
		{"distribute", wml.JustificationDistribute},
		{"numTab", wml.JustificationNumTab},
		{"highKashida", wml.JustificationHighKashida},
		{"lowKashida", wml.JustificationLowKashida},
		{"thaiDistribute", wml.JustificationThaiDistribute},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.JustificationFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestJustificationFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.JustificationFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Justification value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestJustification_UnmarshalXMLAttr(t *testing.T) {
	tests := []struct {
		name         string
		xmlAttrValue string
		expected     wml.Justification
		expectError  bool
	}{
		{
			name:         "Valid attribute 'left'",
			xmlAttrValue: "left",
			expected:     wml.JustificationLeft,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'center'",
			xmlAttrValue: "center",
			expected:     wml.JustificationCenter,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'right'",
			xmlAttrValue: "right",
			expected:     wml.JustificationRight,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'both'",
			xmlAttrValue: "both",
			expected:     wml.JustificationBoth,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'mediumKashida'",
			xmlAttrValue: "mediumKashida",
			expected:     wml.JustificationMediumKashida,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'distribute'",
			xmlAttrValue: "distribute",
			expected:     wml.JustificationDistribute,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'numTab'",
			xmlAttrValue: "numTab",
			expected:     wml.JustificationNumTab,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'highKashida'",
			xmlAttrValue: "highKashida",
			expected:     wml.JustificationHighKashida,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'lowKashida'",
			xmlAttrValue: "lowKashida",
			expected:     wml.JustificationLowKashida,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'thaiDistribute'",
			xmlAttrValue: "thaiDistribute",
			expected:     wml.JustificationThaiDistribute,
			expectError:  false,
		},
		{
			name:         "invalid attribute value",
			xmlAttrValue: "invalid",
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var j wml.Justification
			attr := xml.Attr{Name: xml.Name{Local: "align"}, Value: tt.xmlAttrValue}

			err := j.UnmarshalXMLAttr(attr)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}

				if j != tt.expected {
					t.Errorf("Expected Justification %s but got %s", tt.expected, j)
				}
			}
		})
	}
}
