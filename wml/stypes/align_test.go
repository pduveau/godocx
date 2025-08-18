package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestXAlignFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.XAlign
	}{
		{"left", stypes.XAlignLeft},
		{"center", stypes.XAlignCenter},
		{"right", stypes.XAlignRight},
		{"inside", stypes.XAlignInside},
		{"outside", stypes.XAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.XAlignFromStr(tt.input)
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

	result, err := stypes.XAlignFromStr(input)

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
		expected stypes.XAlign
	}{
		{`<element val="left"></element>`, stypes.XAlignLeft},
		{`<element val="center"></element>`, stypes.XAlignCenter},
		{`<element val="right"></element>`, stypes.XAlignRight},
		{`<element val="inside"></element>`, stypes.XAlignInside},
		{`<element val="outside"></element>`, stypes.XAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name      `xml:"element"`
				Val     stypes.XAlign `xml:"val,attr"`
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
		XMLName xml.Name      `xml:"element"`
		Val     stypes.XAlign `xml:"val,attr"`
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
		expected stypes.YAlign
	}{
		{"inline", stypes.YAlignInline},
		{"top", stypes.YAlignTop},
		{"center", stypes.YAlignCenter},
		{"bottom", stypes.YAlignBottom},
		{"inside", stypes.YAlignInside},
		{"outside", stypes.YAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.YAlignFromStr(tt.input)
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

	result, err := stypes.YAlignFromStr(input)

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
		expected stypes.YAlign
	}{
		{`<element val="inline"></element>`, stypes.YAlignInline},
		{`<element val="top"></element>`, stypes.YAlignTop},
		{`<element val="center"></element>`, stypes.YAlignCenter},
		{`<element val="bottom"></element>`, stypes.YAlignBottom},
		{`<element val="inside"></element>`, stypes.YAlignInside},
		{`<element val="outside"></element>`, stypes.YAlignOutside},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name      `xml:"element"`
				Val     stypes.YAlign `xml:"val,attr"`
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
		XMLName xml.Name      `xml:"element"`
		Val     stypes.YAlign `xml:"val,attr"`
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
