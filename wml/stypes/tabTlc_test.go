package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestCustLeadCharFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.CustLeadChar
	}{
		{"none", stypes.CustLeadCharNone},
		{"dot", stypes.CustLeadCharDot},
		{"hyphen", stypes.CustLeadCharHyphen},
		{"underscore", stypes.CustLeadCharUnderScore},
		{"heavy", stypes.CustLeadCharHeavy},
		{"middleDot", stypes.CustLeadCharMiddleDot},
		{"invalid", stypes.CustLeadCharInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.CustLeadCharFromStr(tt.input)
			if tt.expected == stypes.CustLeadCharInvalid && err == nil {
				t.Fatalf("Expected error for input %s but got none", tt.input)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestCustLeadChar_UnmarshalXMLAttr(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected stypes.CustLeadChar
	}{
		{
			name:     "Valid attribute none",
			inputXML: `<element leader="none"></element>`,
			expected: stypes.CustLeadCharNone,
		},
		{
			name:     "Valid attribute dot",
			inputXML: `<element leader="dot"></element>`,
			expected: stypes.CustLeadCharDot,
		},
		{
			name:     "Valid attribute hyphen",
			inputXML: `<element leader="hyphen"></element>`,
			expected: stypes.CustLeadCharHyphen,
		},
		{
			name:     "invalid attribute",
			inputXML: `<element leader="invalid"></element>`,
			expected: stypes.CustLeadCharInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name            `xml:"element"`
				Leader  stypes.CustLeadChar `xml:"leader,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if tt.expected == stypes.CustLeadCharInvalid && err == nil {
				t.Fatalf("Expected error for input XML %s but got none", tt.inputXML)
			}

			if elem.Leader != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Leader)
			}
		})
	}
}
