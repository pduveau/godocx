package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestUnderlineFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.Underline
	}{
		{"none", stypes.UnderlineNone},
		{"single", stypes.UnderlineSingle},
		{"words", stypes.UnderlineWords},
		{"double", stypes.UnderlineDouble},
		{"dotted", stypes.UnderlineDotted},
		{"thick", stypes.UnderlineThick},
		{"dash", stypes.UnderlineDash},
		{"dotDash", stypes.UnderlineDotDash},
		{"dotDotDash", stypes.UnderlineDotDotDash},
		{"wavy", stypes.UnderlineWavy},
		{"dottedHeavy", stypes.UnderlineDottedHeavy},
		{"dashHeavy", stypes.UnderlineDashHeavy},
		{"dotDashHeavy", stypes.UnderlineDotDashHeavy},
		{"dotDotDashHeavy", stypes.UnderlineDotDotDashHeavy},
		{"wavyHeavy", stypes.UnderlineWavyHeavy},
		{"dashLong", stypes.UnderlineDashLong},
		{"wavyDouble", stypes.UnderlineWavyDouble},
		{"dashLongHeavy", stypes.UnderlineDashLongHeavy},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.UnderlineFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestUnderlineFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.UnderlineFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Underline value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestUnderline_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.Underline
	}{
		{`<element underline="none"></element>`, stypes.UnderlineNone},
		{`<element underline="single"></element>`, stypes.UnderlineSingle},
		{`<element underline="words"></element>`, stypes.UnderlineWords},
		{`<element underline="double"></element>`, stypes.UnderlineDouble},
		{`<element underline="dotted"></element>`, stypes.UnderlineDotted},
		{`<element underline="thick"></element>`, stypes.UnderlineThick},
		{`<element underline="dash"></element>`, stypes.UnderlineDash},
		{`<element underline="dotDash"></element>`, stypes.UnderlineDotDash},
		{`<element underline="dotDotDash"></element>`, stypes.UnderlineDotDotDash},
		{`<element underline="wavy"></element>`, stypes.UnderlineWavy},
		{`<element underline="dottedHeavy"></element>`, stypes.UnderlineDottedHeavy},
		{`<element underline="dashHeavy"></element>`, stypes.UnderlineDashHeavy},
		{`<element underline="dotDashHeavy"></element>`, stypes.UnderlineDotDashHeavy},
		{`<element underline="dotDotDashHeavy"></element>`, stypes.UnderlineDotDotDashHeavy},
		{`<element underline="wavyHeavy"></element>`, stypes.UnderlineWavyHeavy},
		{`<element underline="dashLong"></element>`, stypes.UnderlineDashLong},
		{`<element underline="wavyDouble"></element>`, stypes.UnderlineWavyDouble},
		{`<element underline="dashLongHeavy"></element>`, stypes.UnderlineDashLongHeavy},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName   xml.Name         `xml:"element"`
				Underline stypes.Underline `xml:"underline,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Underline != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Underline)
			}
		})
	}
}

func TestUnderline_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element underline="invalidValue"></element>`

	type Element struct {
		XMLName   xml.Name         `xml:"element"`
		Underline stypes.Underline `xml:"underline,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid Underline value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
