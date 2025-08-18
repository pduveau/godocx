package ctypes_test

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/ctypes"
)

func TestParagraphXML(t *testing.T) {
	// Create a sample paragraph
	p := ctypes.AddParagraph("This is a sample paragraph.")

	// Marshal the paragraph to XML
	var buf bytes.Buffer

	encoder := xml.NewEncoder(&buf)
	start := xml.StartElement{Name: xml.Name{Local: "fake"}}
	if err := p.MarshalXML(encoder, start); err != nil {
		t.Errorf("Error during MarshalXML: %v", err)
	}

	err := encoder.Flush()
	if err != nil {
		t.Errorf("Error flushing encoder: %v", err)
	}

	// Unmarshal the XML back to a paragraph
	var paraUnmarshaled ctypes.Paragraph
	ns := map[string]string{
		"w": constants.WMLNamespace,
	}
	decoder := xml.NewDecoder(&buf)
	decoder.DefaultSpace = constants.WMLNamespace
	decoder.Entity = ns

	if err := decoder.Decode(&paraUnmarshaled); err != nil {
		t.Errorf("Error unmarshaling XML to paragraph: %v", err)
		return
	}

	// Compare the decoded result with the expectedStruct
	reporter := DiffReporter{}
	if !cmp.Equal(p, &paraUnmarshaled, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}
