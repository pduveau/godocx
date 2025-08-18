package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestLineSpacingRuleFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.LineSpacingRule
	}{
		{"auto", stypes.LineSpacingRuleAuto},
		{"exact", stypes.LineSpacingRuleExact},
		{"atLeast", stypes.LineSpacingRuleAtLeast},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.LineSpacingRuleFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestLineSpacingRuleFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.LineSpacingRuleFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid LineSpacingRule value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestLineSpacingRule_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.LineSpacingRule
	}{
		{`<element lineSpacing="auto"></element>`, stypes.LineSpacingRuleAuto},
		{`<element lineSpacing="exact"></element>`, stypes.LineSpacingRuleExact},
		{`<element lineSpacing="atLeast"></element>`, stypes.LineSpacingRuleAtLeast},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName     xml.Name               `xml:"element"`
				LineSpacing stypes.LineSpacingRule `xml:"lineSpacing,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.LineSpacing != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.LineSpacing)
			}
		})
	}
}

func TestLineSpacingRule_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element lineSpacing="invalidValue"></element>`

	type Element struct {
		XMLName     xml.Name               `xml:"element"`
		LineSpacing stypes.LineSpacingRule `xml:"lineSpacing,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid LineSpacingRule value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
