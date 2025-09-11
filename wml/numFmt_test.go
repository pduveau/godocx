package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestNumFmtFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.NumFmt
	}{
		{"decimal", wml.NumFmtDecimal},
		{"upperRoman", wml.NumFmtUpperRoman},
		{"lowerRoman", wml.NumFmtLowerRoman},
		{"upperLetter", wml.NumFmtUpperLetter},
		{"lowerLetter", wml.NumFmtLowerLetter},
		{"ordinal", wml.NumFmtOrdinal},
		{"cardinalText", wml.NumFmtCardinalText},
		{"ordinalText", wml.NumFmtOrdinalText},
		{"hex", wml.NumFmtHex},
		{"chicago", wml.NumFmtChicago},
		{"ideographDigital", wml.NumFmtIdeographDigital},
		{"japaneseCounting", wml.NumFmtJapaneseCounting},
		{"aiueo", wml.NumFmtAIUEO},
		{"iroha", wml.NumFmtIroha},
		{"decimalFullWidth", wml.NumFmtDecimalFullWidth},
		{"decimalHalfWidth", wml.NumFmtDecimalHalfWidth},
		{"japaneseLegal", wml.NumFmtJapaneseLegal},
		{"japaneseDigitalTenThousand", wml.NumFmtJapaneseDigitalTenThousand},
		{"decimalEnclosedCircle", wml.NumFmtDecimalEnclosedCircle},
		{"decimalFullWidth2", wml.NumFmtDecimalFullWidth2},
		{"aiueoFullWidth", wml.NumFmtAIUEOFullWidth},
		{"irohaFullWidth", wml.NumFmtIrohaFullWidth},
		{"decimalZero", wml.NumFmtDecimalZero},
		{"bullet", wml.NumFmtBullet},
		{"ganada", wml.NumFmtGanada},
		{"chosung", wml.NumFmtChosung},
		{"decimalEnclosedFullstop", wml.NumFmtDecimalEnclosedFullstop},
		{"decimalEnclosedParen", wml.NumFmtDecimalEnclosedParen},
		{"decimalEnclosedCircleChinese", wml.NumFmtDecimalEnclosedCircleChinese},
		{"ideographEnclosedCircle", wml.NumFmtIdeographEnclosedCircle},
		{"ideographTraditional", wml.NumFmtIdeographTraditional},
		{"ideographZodiac", wml.NumFmtIdeographZodiac},
		{"ideographZodiacTraditional", wml.NumFmtIdeographZodiacTraditional},
		{"taiwaneseCounting", wml.NumFmtTaiwaneseCounting},
		{"ideographLegalTraditional", wml.NumFmtIdeographLegalTraditional},
		{"taiwaneseCountingThousand", wml.NumFmtTaiwaneseCountingThousand},
		{"taiwaneseDigital", wml.NumFmtTaiwaneseDigital},
		{"chineseCounting", wml.NumFmtChineseCounting},
		{"chineseLegalSimplified", wml.NumFmtChineseLegalSimplified},
		{"chineseCountingThousand", wml.NumFmtChineseCountingThousand},
		{"koreanDigital", wml.NumFmtKoreanDigital},
		{"koreanCounting", wml.NumFmtKoreanCounting},
		{"koreanLegal", wml.NumFmtKoreanLegal},
		{"koreanDigital2", wml.NumFmtKoreanDigital2},
		{"vietnameseCounting", wml.NumFmtVietnameseCounting},
		{"russianLower", wml.NumFmtRussianLower},
		{"russianUpper", wml.NumFmtRussianUpper},
		{"none", wml.NumFmtNone},
		{"numberInDash", wml.NumFmtNumberInDash},
		{"hebrew1", wml.NumFmtHebrew1},
		{"hebrew2", wml.NumFmtHebrew2},
		{"arabicAlpha", wml.NumFmtArabicAlpha},
		{"arabicAbjad", wml.NumFmtArabicAbjad},
		{"hindiVowels", wml.NumFmtHindiVowels},
		{"hindiConsonants", wml.NumFmtHindiConsonants},
		{"hindiNumbers", wml.NumFmtHindiNumbers},
		{"hindiCounting", wml.NumFmtHindiCounting},
		{"thaiLetters", wml.NumFmtThaiLetters},
		{"thaiNumbers", wml.NumFmtThaiNumbers},
		{"thaiCounting", wml.NumFmtThaiCounting},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.NumFmtFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestNumFmtFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.NumFmtFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Numbering Format"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestNumFmt_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.NumFmt
	}{
		{`<element numFmt="decimal"></element>`, wml.NumFmtDecimal},
		{`<element numFmt="upperRoman"></element>`, wml.NumFmtUpperRoman},
		{`<element numFmt="lowerRoman"></element>`, wml.NumFmtLowerRoman},
		{`<element numFmt="upperLetter"></element>`, wml.NumFmtUpperLetter},
		{`<element numFmt="lowerLetter"></element>`, wml.NumFmtLowerLetter},
		// Add more valid values as needed
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name   `xml:"element"`
				NumFmt  wml.NumFmt `xml:"numFmt,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.NumFmt != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.NumFmt)
			}
		})
	}
}

func TestNumFmt_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element numFmt="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name   `xml:"element"`
		NumFmt  wml.NumFmt `xml:"numFmt,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid Numbering Format"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
