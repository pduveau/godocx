package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestUnderlineFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.Underline
	}{
		{"none", wml.UnderlineNone},
		{"single", wml.UnderlineSingle},
		{"words", wml.UnderlineWords},
		{"double", wml.UnderlineDouble},
		{"dotted", wml.UnderlineDotted},
		{"thick", wml.UnderlineThick},
		{"dash", wml.UnderlineDash},
		{"dotDash", wml.UnderlineDotDash},
		{"dotDotDash", wml.UnderlineDotDotDash},
		{"wavy", wml.UnderlineWavy},
		{"dottedHeavy", wml.UnderlineDottedHeavy},
		{"dashHeavy", wml.UnderlineDashHeavy},
		{"dotDashHeavy", wml.UnderlineDotDashHeavy},
		{"dotDotDashHeavy", wml.UnderlineDotDotDashHeavy},
		{"wavyHeavy", wml.UnderlineWavyHeavy},
		{"dashLong", wml.UnderlineDashLong},
		{"wavyDouble", wml.UnderlineWavyDouble},
		{"dashLongHeavy", wml.UnderlineDashLongHeavy},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.UnderlineFromStr(tt.input)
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

	result, err := wml.UnderlineFromStr(input)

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
		expected wml.Underline
	}{
		{`<element underline="none"></element>`, wml.UnderlineNone},
		{`<element underline="single"></element>`, wml.UnderlineSingle},
		{`<element underline="words"></element>`, wml.UnderlineWords},
		{`<element underline="double"></element>`, wml.UnderlineDouble},
		{`<element underline="dotted"></element>`, wml.UnderlineDotted},
		{`<element underline="thick"></element>`, wml.UnderlineThick},
		{`<element underline="dash"></element>`, wml.UnderlineDash},
		{`<element underline="dotDash"></element>`, wml.UnderlineDotDash},
		{`<element underline="dotDotDash"></element>`, wml.UnderlineDotDotDash},
		{`<element underline="wavy"></element>`, wml.UnderlineWavy},
		{`<element underline="dottedHeavy"></element>`, wml.UnderlineDottedHeavy},
		{`<element underline="dashHeavy"></element>`, wml.UnderlineDashHeavy},
		{`<element underline="dotDashHeavy"></element>`, wml.UnderlineDotDashHeavy},
		{`<element underline="dotDotDashHeavy"></element>`, wml.UnderlineDotDotDashHeavy},
		{`<element underline="wavyHeavy"></element>`, wml.UnderlineWavyHeavy},
		{`<element underline="dashLong"></element>`, wml.UnderlineDashLong},
		{`<element underline="wavyDouble"></element>`, wml.UnderlineWavyDouble},
		{`<element underline="dashLongHeavy"></element>`, wml.UnderlineDashLongHeavy},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName   xml.Name      `xml:"element"`
				Underline wml.Underline `xml:"underline,attr"`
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
		XMLName   xml.Name      `xml:"element"`
		Underline wml.Underline `xml:"underline,attr"`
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
