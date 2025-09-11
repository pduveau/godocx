package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestOnOffFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.OnOffAttr
	}{
		{"0", wml.OnOffZero},
		{"1", wml.OnOffOne},
		{"false", wml.OnOffFalse},
		{"true", wml.OnOffTrue},
		{"off", wml.OnOffOff},
		{"on", wml.OnOffOn},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.OnOffValueFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestOnOffFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.OnOffValueFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid OnOffAttr string"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestOnOff_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.OnOffAttr
	}{
		{`<element onOff="0"></element>`, wml.OnOffZero},
		{`<element onOff="1"></element>`, wml.OnOffOne},
		{`<element onOff="false"></element>`, wml.OnOffFalse},
		{`<element onOff="true"></element>`, wml.OnOffTrue},
		{`<element onOff="off"></element>`, wml.OnOffOff},
		{`<element onOff="on"></element>`, wml.OnOffOn},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name      `xml:"element"`
				OnOff   wml.OnOffAttr `xml:"onOff,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.OnOff != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.OnOff)
			}
		})
	}
}

func TestOnOff_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element onOff="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name      `xml:"element"`
		OnOff   wml.OnOffAttr `xml:"onOff,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid OnOffAttr string"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestOnOff_MarshalXML(t *testing.T) {

	tests := []struct {
		name     string
		input    *wml.OnOff
		expected string
	}{
		{
			name:     "With value",
			input:    wml.NewOnOffStruct(wml.OnOffFalse),
			expected: `<w:rStyle w:val="false"></w:rStyle>`,
		},
		{
			name:     "Empty value",
			input:    &wml.OnOff{Val: nil},
			expected: `<w:rStyle></w:rStyle>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:rStyle"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			// Finalize encoding
			encoder.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestOnOff_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected *wml.OnOff
	}{
		{
			name:     "With value",
			inputXML: `<w:rStyle w:val="true"></w:rStyle>`,
			expected: wml.NewOnOffStruct(wml.OnOffTrue),
		},
		{
			name:     "Empty value",
			inputXML: `<w:rStyle></w:rStyle>`,
			expected: &wml.OnOff{Val: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.OnOff

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, &result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
