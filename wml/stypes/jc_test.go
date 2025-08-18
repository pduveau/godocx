package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestJustificationFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.Justification
	}{
		{"left", stypes.JustificationLeft},
		{"center", stypes.JustificationCenter},
		{"right", stypes.JustificationRight},
		{"both", stypes.JustificationBoth},
		{"mediumKashida", stypes.JustificationMediumKashida},
		{"distribute", stypes.JustificationDistribute},
		{"numTab", stypes.JustificationNumTab},
		{"highKashida", stypes.JustificationHighKashida},
		{"lowKashida", stypes.JustificationLowKashida},
		{"thaiDistribute", stypes.JustificationThaiDistribute},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.JustificationFromStr(tt.input)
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

	result, err := stypes.JustificationFromStr(input)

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
		expected     stypes.Justification
		expectError  bool
	}{
		{
			name:         "Valid attribute 'left'",
			xmlAttrValue: "left",
			expected:     stypes.JustificationLeft,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'center'",
			xmlAttrValue: "center",
			expected:     stypes.JustificationCenter,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'right'",
			xmlAttrValue: "right",
			expected:     stypes.JustificationRight,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'both'",
			xmlAttrValue: "both",
			expected:     stypes.JustificationBoth,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'mediumKashida'",
			xmlAttrValue: "mediumKashida",
			expected:     stypes.JustificationMediumKashida,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'distribute'",
			xmlAttrValue: "distribute",
			expected:     stypes.JustificationDistribute,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'numTab'",
			xmlAttrValue: "numTab",
			expected:     stypes.JustificationNumTab,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'highKashida'",
			xmlAttrValue: "highKashida",
			expected:     stypes.JustificationHighKashida,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'lowKashida'",
			xmlAttrValue: "lowKashida",
			expected:     stypes.JustificationLowKashida,
			expectError:  false,
		},
		{
			name:         "Valid attribute 'thaiDistribute'",
			xmlAttrValue: "thaiDistribute",
			expected:     stypes.JustificationThaiDistribute,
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
			var j stypes.Justification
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
