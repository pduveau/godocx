package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestBreakTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.BreakType
	}{
		{"page", wml.BreakTypePage},
		{"column", wml.BreakTypeColumn},
		{"textWrapping", wml.BreakTypeTextWrapping},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.BreakTypeFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestBreakTypeFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.BreakTypeFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid BreakType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestBreakType_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.BreakType
	}{
		{`<element breakType="page"></element>`, wml.BreakTypePage},
		{`<element breakType="column"></element>`, wml.BreakTypeColumn},
		{`<element breakType="textWrapping"></element>`, wml.BreakTypeTextWrapping},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName   xml.Name      `xml:"element"`
				BreakType wml.BreakType `xml:"breakType,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.BreakType != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.BreakType)
			}
		})
	}
}

func TestBreakType_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element breakType="invalidValue"></element>`

	type Element struct {
		XMLName   xml.Name      `xml:"element"`
		BreakType wml.BreakType `xml:"breakType,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid BreakType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestBreakClearFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.BreakClear
	}{
		{"none", wml.BreakClearNone},
		{"left", wml.BreakClearLeft},
		{"right", wml.BreakClearRight},
		{"all", wml.BreakClearAll},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.BreakClearFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestBreakClearFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.BreakClearFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid BreakClear value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestBreakClear_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.BreakClear
	}{
		{`<element breakClear="none"></element>`, wml.BreakClearNone},
		{`<element breakClear="left"></element>`, wml.BreakClearLeft},
		{`<element breakClear="right"></element>`, wml.BreakClearRight},
		{`<element breakClear="all"></element>`, wml.BreakClearAll},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName    xml.Name       `xml:"element"`
				BreakClear wml.BreakClear `xml:"breakClear,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.BreakClear != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.BreakClear)
			}
		})
	}
}

func TestBreakClear_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element breakClear="invalidValue"></element>`

	type Element struct {
		XMLName    xml.Name       `xml:"element"`
		BreakClear wml.BreakClear `xml:"breakClear,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid BreakClear value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
