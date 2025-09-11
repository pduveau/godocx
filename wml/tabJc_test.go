package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestCustTabStopFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.CustTabStop
	}{
		{"clear", wml.CustTabStopClear},
		{"left", wml.CustTabStopLeft},
		{"center", wml.CustTabStopCenter},
		{"right", wml.CustTabStopRight},
		{"decimal", wml.CustTabStopDecimal},
		{"bar", wml.CustTabStopBar},
		{"num", wml.CustTabStopNum},
		{"invalid", wml.CustTabStopInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.CustTabStopFromStr(tt.input)
			if tt.expected == wml.CustTabStopInvalid && err == nil {
				t.Fatalf("Expected error for input %s but got none", tt.input)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestCustTabStop_UnmarshalXMLAttr(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.CustTabStop
	}{
		{
			name:     "Valid attribute clear",
			inputXML: `<element tab="clear"></element>`,
			expected: wml.CustTabStopClear,
		},
		{
			name:     "Valid attribute left",
			inputXML: `<element tab="left"></element>`,
			expected: wml.CustTabStopLeft,
		},
		{
			name:     "Valid attribute center",
			inputXML: `<element tab="center"></element>`,
			expected: wml.CustTabStopCenter,
		},
		{
			name:     "invalid attribute",
			inputXML: `<element tab="invalid"></element>`,
			expected: wml.CustTabStopInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name        `xml:"element"`
				Tab     wml.CustTabStop `xml:"tab,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if tt.expected == wml.CustTabStopInvalid && err == nil {
				t.Fatalf("Expected error for input XML %s but got none", tt.inputXML)
			}

			if elem.Tab != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Tab)
			}
		})
	}
}
