package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestXAlignFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.XAlign
	}{
		{"left", wml.XAlignLeft},
		{"center", wml.XAlignCenter},
		{"right", wml.XAlignRight},
		{"inside", wml.XAlignInside},
		{"outside", wml.XAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.XAlignFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestXAlignFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.XAlignFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid XAlign value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestXAlign_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.XAlign
	}{
		{`<element val="left"></element>`, wml.XAlignLeft},
		{`<element val="center"></element>`, wml.XAlignCenter},
		{`<element val="right"></element>`, wml.XAlignRight},
		{`<element val="inside"></element>`, wml.XAlignInside},
		{`<element val="outside"></element>`, wml.XAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name   `xml:"element"`
				Val     wml.XAlign `xml:"val,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Val != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Val)
			}
		})
	}
}

func TestXAlign_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name   `xml:"element"`
		Val     wml.XAlign `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid XAlign value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestYAlignFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.YAlign
	}{
		{"inline", wml.YAlignInline},
		{"top", wml.YAlignTop},
		{"center", wml.YAlignCenter},
		{"bottom", wml.YAlignBottom},
		{"inside", wml.YAlignInside},
		{"outside", wml.YAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.YAlignFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestYAlignFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.YAlignFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid YAlign value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestYAlign_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.YAlign
	}{
		{`<element val="inline"></element>`, wml.YAlignInline},
		{`<element val="top"></element>`, wml.YAlignTop},
		{`<element val="center"></element>`, wml.YAlignCenter},
		{`<element val="bottom"></element>`, wml.YAlignBottom},
		{`<element val="inside"></element>`, wml.YAlignInside},
		{`<element val="outside"></element>`, wml.YAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name   `xml:"element"`
				Val     wml.YAlign `xml:"val,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Val != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Val)
			}
		})
	}
}

func TestYAlign_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name   `xml:"element"`
		Val     wml.YAlign `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid YAlign value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
