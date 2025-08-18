package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestPTabLeaderFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.PTabLeader
	}{
		{"none", stypes.PTabLeaderNone},
		{"dot", stypes.PTabLeaderDot},
		{"hyphen", stypes.PTabLeaderHyphen},
		{"underscore", stypes.PTabLeaderUnderscore},
		{"middleDot", stypes.PTabLeaderMiddleDot},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.PTabLeaderFromStr(tt.input)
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

	result, err := stypes.PTabLeaderFromStr(input)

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
		expected stypes.PTabLeader
	}{
		{`<element tabLeader="none"></element>`, stypes.PTabLeaderNone},
		{`<element tabLeader="dot"></element>`, stypes.PTabLeaderDot},
		{`<element tabLeader="hyphen"></element>`, stypes.PTabLeaderHyphen},
		{`<element tabLeader="underscore"></element>`, stypes.PTabLeaderUnderscore},
		{`<element tabLeader="middleDot"></element>`, stypes.PTabLeaderMiddleDot},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName   xml.Name          `xml:"element"`
				TabLeader stypes.PTabLeader `xml:"tabLeader,attr"`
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
		XMLName   xml.Name          `xml:"element"`
		TabLeader stypes.PTabLeader `xml:"tabLeader,attr"`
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
		expected stypes.PTabRelativeTo
	}{
		{"margin", stypes.PTabRelativeToMargin},
		{"indent", stypes.PTabRelativeToIndent},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.PTabRelativeToFromStr(tt.input)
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

	result, err := stypes.PTabRelativeToFromStr(input)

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
		expected stypes.PTabRelativeTo
	}{
		{`<element tabRelativeTo="margin"></element>`, stypes.PTabRelativeToMargin},
		{`<element tabRelativeTo="indent"></element>`, stypes.PTabRelativeToIndent},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName       xml.Name              `xml:"element"`
				TabRelativeTo stypes.PTabRelativeTo `xml:"tabRelativeTo,attr"`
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
		XMLName       xml.Name              `xml:"element"`
		TabRelativeTo stypes.PTabRelativeTo `xml:"tabRelativeTo,attr"`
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
		expected stypes.PTabAlignment
	}{
		{"left", stypes.PTabAlignmentLeft},
		{"center", stypes.PTabAlignmentCenter},
		{"right", stypes.PTabAlignmentRight},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.PTabAlignmentFromStr(tt.input)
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

	result, err := stypes.PTabAlignmentFromStr(input)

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
		expected stypes.PTabAlignment
	}{
		{`<element tabAlignment="left"></element>`, stypes.PTabAlignmentLeft},
		{`<element tabAlignment="center"></element>`, stypes.PTabAlignmentCenter},
		{`<element tabAlignment="right"></element>`, stypes.PTabAlignmentRight},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName      xml.Name             `xml:"element"`
				TabAlignment stypes.PTabAlignment `xml:"tabAlignment,attr"`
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
		XMLName      xml.Name             `xml:"element"`
		TabAlignment stypes.PTabAlignment `xml:"tabAlignment,attr"`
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
