package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestTextEffectFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.TextEffect
	}{
		{"blinkBackground", wml.TextEffectBlinkBackground},
		{"lights", wml.TextEffectLights},
		{"antsBlack", wml.TextEffectAntsBlack},
		{"antsRed", wml.TextEffectAntsRed},
		{"shimmer", wml.TextEffectShimmer},
		{"sparkle", wml.TextEffectSparkle},
		{"none", wml.TextEffectNone},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.TextEffectFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestTextEffectFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	_, err := wml.TextEffectFromStr(input)
	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none", input)
	}

	expectedError := "invalid TextEffect value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestTextEffect_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.TextEffect
	}{
		{`<element effect="blinkBackground"></element>`, wml.TextEffectBlinkBackground},
		{`<element effect="lights"></element>`, wml.TextEffectLights},
		{`<element effect="antsBlack"></element>`, wml.TextEffectAntsBlack},
		{`<element effect="antsRed"></element>`, wml.TextEffectAntsRed},
		{`<element effect="shimmer"></element>`, wml.TextEffectShimmer},
		{`<element effect="sparkle"></element>`, wml.TextEffectSparkle},
		{`<element effect="none"></element>`, wml.TextEffectNone},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name       `xml:"element"`
				Effect  wml.TextEffect `xml:"effect,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Effect != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Effect)
			}
		})
	}
}

func TestTextEffect_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element effect="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name       `xml:"element"`
		Effect  wml.TextEffect `xml:"effect,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)
	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid TextEffect value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
