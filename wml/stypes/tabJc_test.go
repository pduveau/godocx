package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestCustTabStopFromStr(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.CustTabStop
	}{
		{"clear", stypes.CustTabStopClear},
		{"left", stypes.CustTabStopLeft},
		{"center", stypes.CustTabStopCenter},
		{"right", stypes.CustTabStopRight},
		{"decimal", stypes.CustTabStopDecimal},
		{"bar", stypes.CustTabStopBar},
		{"num", stypes.CustTabStopNum},
		{"invalid", stypes.CustTabStopInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.CustTabStopFromStr(tt.input)
			if tt.expected == stypes.CustTabStopInvalid && err == nil {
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
		expected stypes.CustTabStop
	}{
		{
			name:     "Valid attribute clear",
			inputXML: `<element tab="clear"></element>`,
			expected: stypes.CustTabStopClear,
		},
		{
			name:     "Valid attribute left",
			inputXML: `<element tab="left"></element>`,
			expected: stypes.CustTabStopLeft,
		},
		{
			name:     "Valid attribute center",
			inputXML: `<element tab="center"></element>`,
			expected: stypes.CustTabStopCenter,
		},
		{
			name:     "invalid attribute",
			inputXML: `<element tab="invalid"></element>`,
			expected: stypes.CustTabStopInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name           `xml:"element"`
				Tab     stypes.CustTabStop `xml:"tab,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if tt.expected == stypes.CustTabStopInvalid && err == nil {
				t.Fatalf("Expected error for input XML %s but got none", tt.inputXML)
			}

			if elem.Tab != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Tab)
			}
		})
	}
}
