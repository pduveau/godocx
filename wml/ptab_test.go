package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestPTabLeaderFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.PTabLeader
	}{
		{"none", wml.PTabLeaderNone},
		{"dot", wml.PTabLeaderDot},
		{"hyphen", wml.PTabLeaderHyphen},
		{"underscore", wml.PTabLeaderUnderscore},
		{"middleDot", wml.PTabLeaderMiddleDot},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.PTabLeaderFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestPTabLeaderFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.PTabLeaderFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid PTabLeader value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestPTabLeader_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.PTabLeader
	}{
		{`<element tabLeader="none"></element>`, wml.PTabLeaderNone},
		{`<element tabLeader="dot"></element>`, wml.PTabLeaderDot},
		{`<element tabLeader="hyphen"></element>`, wml.PTabLeaderHyphen},
		{`<element tabLeader="underscore"></element>`, wml.PTabLeaderUnderscore},
		{`<element tabLeader="middleDot"></element>`, wml.PTabLeaderMiddleDot},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName   xml.Name       `xml:"element"`
				TabLeader wml.PTabLeader `xml:"tabLeader,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.TabLeader != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.TabLeader)
			}
		})
	}
}

func TestPTabLeader_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element tabLeader="invalidValue"></element>`

	type Element struct {
		XMLName   xml.Name       `xml:"element"`
		TabLeader wml.PTabLeader `xml:"tabLeader,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid PTabLeader value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestPTabRelativeToFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.PTabRelativeTo
	}{
		{"margin", wml.PTabRelativeToMargin},
		{"indent", wml.PTabRelativeToIndent},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.PTabRelativeToFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestPTabRelativeToFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.PTabRelativeToFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid PTabRelativeTo value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestPTabRelativeTo_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.PTabRelativeTo
	}{
		{`<element tabRelativeTo="margin"></element>`, wml.PTabRelativeToMargin},
		{`<element tabRelativeTo="indent"></element>`, wml.PTabRelativeToIndent},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName       xml.Name           `xml:"element"`
				TabRelativeTo wml.PTabRelativeTo `xml:"tabRelativeTo,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.TabRelativeTo != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.TabRelativeTo)
			}
		})
	}
}

func TestPTabRelativeTo_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element tabRelativeTo="invalidValue"></element>`

	type Element struct {
		XMLName       xml.Name           `xml:"element"`
		TabRelativeTo wml.PTabRelativeTo `xml:"tabRelativeTo,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid PTabRelativeTo value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestPTabAlignmentFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.PTabAlignment
	}{
		{"left", wml.PTabAlignmentLeft},
		{"center", wml.PTabAlignmentCenter},
		{"right", wml.PTabAlignmentRight},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.PTabAlignmentFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestPTabAlignmentFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.PTabAlignmentFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid PTabAlignment value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestPTabAlignment_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.PTabAlignment
	}{
		{`<element tabAlignment="left"></element>`, wml.PTabAlignmentLeft},
		{`<element tabAlignment="center"></element>`, wml.PTabAlignmentCenter},
		{`<element tabAlignment="right"></element>`, wml.PTabAlignmentRight},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName      xml.Name          `xml:"element"`
				TabAlignment wml.PTabAlignment `xml:"tabAlignment,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.TabAlignment != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.TabAlignment)
			}
		})
	}
}

func TestPTabAlignment_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element tabAlignment="invalidValue"></element>`

	type Element struct {
		XMLName      xml.Name          `xml:"element"`
		TabAlignment wml.PTabAlignment `xml:"tabAlignment,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid PTabAlignment value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
