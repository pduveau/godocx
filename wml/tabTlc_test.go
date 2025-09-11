package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestCustLeadCharFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.CustLeadChar
	}{
		{"none", wml.CustLeadCharNone},
		{"dot", wml.CustLeadCharDot},
		{"hyphen", wml.CustLeadCharHyphen},
		{"underscore", wml.CustLeadCharUnderScore},
		{"heavy", wml.CustLeadCharHeavy},
		{"middleDot", wml.CustLeadCharMiddleDot},
		{"invalid", wml.CustLeadCharInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.CustLeadCharFromStr(tt.input)
			if tt.expected == wml.CustLeadCharInvalid && err == nil {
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
		expected wml.CustLeadChar
	}{
		{
			name:     "Valid attribute none",
			inputXML: `<element leader="none"></element>`,
			expected: wml.CustLeadCharNone,
		},
		{
			name:     "Valid attribute dot",
			inputXML: `<element leader="dot"></element>`,
			expected: wml.CustLeadCharDot,
		},
		{
			name:     "Valid attribute hyphen",
			inputXML: `<element leader="hyphen"></element>`,
			expected: wml.CustLeadCharHyphen,
		},
		{
			name:     "invalid attribute",
			inputXML: `<element leader="invalid"></element>`,
			expected: wml.CustLeadCharInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name         `xml:"element"`
				Leader  wml.CustLeadChar `xml:"leader,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if tt.expected == wml.CustLeadCharInvalid && err == nil {
				t.Fatalf("Expected error for input XML %s but got none", tt.inputXML)
			}

			if elem.Leader != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Leader)
			}
		})
	}
}
