package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestTextEffectFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.TextEffect
	}{
		{"blinkBackground", stypes.TextEffectBlinkBackground},
		{"lights", stypes.TextEffectLights},
		{"antsBlack", stypes.TextEffectAntsBlack},
		{"antsRed", stypes.TextEffectAntsRed},
		{"shimmer", stypes.TextEffectShimmer},
		{"sparkle", stypes.TextEffectSparkle},
		{"none", stypes.TextEffectNone},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.TextEffectFromStr(tt.input)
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

	_, err := stypes.TextEffectFromStr(input)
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
		expected stypes.TextEffect
	}{
		{`<element effect="blinkBackground"></element>`, stypes.TextEffectBlinkBackground},
		{`<element effect="lights"></element>`, stypes.TextEffectLights},
		{`<element effect="antsBlack"></element>`, stypes.TextEffectAntsBlack},
		{`<element effect="antsRed"></element>`, stypes.TextEffectAntsRed},
		{`<element effect="shimmer"></element>`, stypes.TextEffectShimmer},
		{`<element effect="sparkle"></element>`, stypes.TextEffectSparkle},
		{`<element effect="none"></element>`, stypes.TextEffectNone},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name          `xml:"element"`
				Effect  stypes.TextEffect `xml:"effect,attr"`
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
		XMLName xml.Name          `xml:"element"`
		Effect  stypes.TextEffect `xml:"effect,attr"`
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
