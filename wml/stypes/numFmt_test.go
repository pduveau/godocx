package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestNumFmtFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.NumFmt
	}{
		{"decimal", stypes.NumFmtDecimal},
		{"upperRoman", stypes.NumFmtUpperRoman},
		{"lowerRoman", stypes.NumFmtLowerRoman},
		{"upperLetter", stypes.NumFmtUpperLetter},
		{"lowerLetter", stypes.NumFmtLowerLetter},
		{"ordinal", stypes.NumFmtOrdinal},
		{"cardinalText", stypes.NumFmtCardinalText},
		{"ordinalText", stypes.NumFmtOrdinalText},
		{"hex", stypes.NumFmtHex},
		{"chicago", stypes.NumFmtChicago},
		{"ideographDigital", stypes.NumFmtIdeographDigital},
		{"japaneseCounting", stypes.NumFmtJapaneseCounting},
		{"aiueo", stypes.NumFmtAIUEO},
		{"iroha", stypes.NumFmtIroha},
		{"decimalFullWidth", stypes.NumFmtDecimalFullWidth},
		{"decimalHalfWidth", stypes.NumFmtDecimalHalfWidth},
		{"japaneseLegal", stypes.NumFmtJapaneseLegal},
		{"japaneseDigitalTenThousand", stypes.NumFmtJapaneseDigitalTenThousand},
		{"decimalEnclosedCircle", stypes.NumFmtDecimalEnclosedCircle},
		{"decimalFullWidth2", stypes.NumFmtDecimalFullWidth2},
		{"aiueoFullWidth", stypes.NumFmtAIUEOFullWidth},
		{"irohaFullWidth", stypes.NumFmtIrohaFullWidth},
		{"decimalZero", stypes.NumFmtDecimalZero},
		{"bullet", stypes.NumFmtBullet},
		{"ganada", stypes.NumFmtGanada},
		{"chosung", stypes.NumFmtChosung},
		{"decimalEnclosedFullstop", stypes.NumFmtDecimalEnclosedFullstop},
		{"decimalEnclosedParen", stypes.NumFmtDecimalEnclosedParen},
		{"decimalEnclosedCircleChinese", stypes.NumFmtDecimalEnclosedCircleChinese},
		{"ideographEnclosedCircle", stypes.NumFmtIdeographEnclosedCircle},
		{"ideographTraditional", stypes.NumFmtIdeographTraditional},
		{"ideographZodiac", stypes.NumFmtIdeographZodiac},
		{"ideographZodiacTraditional", stypes.NumFmtIdeographZodiacTraditional},
		{"taiwaneseCounting", stypes.NumFmtTaiwaneseCounting},
		{"ideographLegalTraditional", stypes.NumFmtIdeographLegalTraditional},
		{"taiwaneseCountingThousand", stypes.NumFmtTaiwaneseCountingThousand},
		{"taiwaneseDigital", stypes.NumFmtTaiwaneseDigital},
		{"chineseCounting", stypes.NumFmtChineseCounting},
		{"chineseLegalSimplified", stypes.NumFmtChineseLegalSimplified},
		{"chineseCountingThousand", stypes.NumFmtChineseCountingThousand},
		{"koreanDigital", stypes.NumFmtKoreanDigital},
		{"koreanCounting", stypes.NumFmtKoreanCounting},
		{"koreanLegal", stypes.NumFmtKoreanLegal},
		{"koreanDigital2", stypes.NumFmtKoreanDigital2},
		{"vietnameseCounting", stypes.NumFmtVietnameseCounting},
		{"russianLower", stypes.NumFmtRussianLower},
		{"russianUpper", stypes.NumFmtRussianUpper},
		{"none", stypes.NumFmtNone},
		{"numberInDash", stypes.NumFmtNumberInDash},
		{"hebrew1", stypes.NumFmtHebrew1},
		{"hebrew2", stypes.NumFmtHebrew2},
		{"arabicAlpha", stypes.NumFmtArabicAlpha},
		{"arabicAbjad", stypes.NumFmtArabicAbjad},
		{"hindiVowels", stypes.NumFmtHindiVowels},
		{"hindiConsonants", stypes.NumFmtHindiConsonants},
		{"hindiNumbers", stypes.NumFmtHindiNumbers},
		{"hindiCounting", stypes.NumFmtHindiCounting},
		{"thaiLetters", stypes.NumFmtThaiLetters},
		{"thaiNumbers", stypes.NumFmtThaiNumbers},
		{"thaiCounting", stypes.NumFmtThaiCounting},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.NumFmtFromStr(tt.input)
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

	result, err := stypes.NumFmtFromStr(input)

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
		expected stypes.NumFmt
	}{
		{`<element numFmt="decimal"></element>`, stypes.NumFmtDecimal},
		{`<element numFmt="upperRoman"></element>`, stypes.NumFmtUpperRoman},
		{`<element numFmt="lowerRoman"></element>`, stypes.NumFmtLowerRoman},
		{`<element numFmt="upperLetter"></element>`, stypes.NumFmtUpperLetter},
		{`<element numFmt="lowerLetter"></element>`, stypes.NumFmtLowerLetter},
		// Add more valid values as needed
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name      `xml:"element"`
				NumFmt  stypes.NumFmt `xml:"numFmt,attr"`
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
		XMLName xml.Name      `xml:"element"`
		NumFmt  stypes.NumFmt `xml:"numFmt,attr"`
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
