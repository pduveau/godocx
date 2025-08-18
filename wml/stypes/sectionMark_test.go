package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestSectionMarkFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.SectionMark
	}{
		{"nextPage", stypes.SectionMarkNextPage},
		{"nextColumn", stypes.SectionMarkNextColumn},
		{"continuous", stypes.SectionMarkNextContinuous},
		{"evenPage", stypes.SectionMarkEvenPage},
		{"oddPage", stypes.SectionMarkOddPage},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.SectionMarkFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestSectionMarkFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.SectionMarkFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Section Mark"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestSectionMark_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.SectionMark
	}{
		{`<element mark="nextPage"></element>`, stypes.SectionMarkNextPage},
		{`<element mark="nextColumn"></element>`, stypes.SectionMarkNextColumn},
		{`<element mark="continuous"></element>`, stypes.SectionMarkNextContinuous},
		{`<element mark="evenPage"></element>`, stypes.SectionMarkEvenPage},
		{`<element mark="oddPage"></element>`, stypes.SectionMarkOddPage},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name           `xml:"element"`
				Mark    stypes.SectionMark `xml:"mark,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Mark != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Mark)
			}
		})
	}
}

func TestSectionMark_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element mark="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name           `xml:"element"`
		Mark    stypes.SectionMark `xml:"mark,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid Section Mark"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
