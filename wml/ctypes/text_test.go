package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestTextMarshalXML(t *testing.T) {
	testCases := []struct {
		input    *ctypes.Text
		expected string
	}{
		{ctypes.NewText(), `<w:t></w:t>`},
		{ctypes.TextFromString("Hello, World!"), `<w:t>Hello, World!</w:t>`},
	}

	for _, tc := range testCases {
		var result strings.Builder
		encoder := xml.NewEncoder(&result)

		start := xml.StartElement{Name: xml.Name{Local: "w:t"}}
		err := tc.input.MarshalXML(encoder, start)

		if err != nil {
			t.Errorf("Error during MarshalXML: %v", err)
		}

		err = encoder.Flush()
		if err != nil {
			t.Errorf("Error flushing encoder: %v", err)
		}

		if result.String() != tc.expected {
			t.Errorf("Expected XML:\n%s\n\nActual XML:\n%s", tc.expected, result.String())
		}
	}
}

func TestTextUnmarshalXML(t *testing.T) {
	testCases := []struct {
		input    string
		expected *ctypes.Text
	}{
		{`<w:t></w:t>`, ctypes.NewText()},
		{`<w:t xml:space="preserve">Hello, World!</w:t>`, &ctypes.Text{
			Text:  "Hello, World!",
			Space: stypes.NewString("preserve"),
		}},
		{`<w:t xml:space="preserve">Some text</w:t>`, &ctypes.Text{
			Text:  "Some text",
			Space: stypes.NewString("preserve"),
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			decoder := xml.NewDecoder(strings.NewReader(tc.input))
			var result ctypes.Text

			startToken, err := decoder.Token()
			if err != nil {
				t.Fatalf("Error getting start token: %v", err)
			}

			err = result.UnmarshalXML(decoder, startToken.(xml.StartElement))
			if err != nil {
				t.Fatalf("Error during UnmarshalXML: %v", err)
			}

			if result.Text != tc.expected.Text {
				t.Errorf("Expected text %q, but got %q", tc.expected.Text, result.Text)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tc.expected, &result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
