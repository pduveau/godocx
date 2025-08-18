package ctypes_test

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/ctypes"
)

func TestTocMarshalXML(t *testing.T) {
	testCases := []struct {
		input    *ctypes.Sdt
		expected string
	}{
		{
			ctypes.NewTableOfContents("Table of Contents", "", "Calibri", "Update TOC", 22, 4),
			`<w:sdt><w:sdtPr><w:docPartObj><w:docPartGallery w:val="Table of Contents"></w:docPartGallery><w:docPartUnique></w:docPartUnique></w:docPartObj></w:sdtPr>` +
				`<w:sdtEndPr><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri"></w:rFonts><w:sz w:val="22"></w:sz></w:rPr></w:sdtEndPr>` +
				`<w:sdtContent><w:p><w:r><w:t>Table of Contents</w:t></w:r></w:p>` +
				`<w:p><w:r><w:fldChar w:fldCharType="begin"></w:fldChar></w:r>` +
				`<w:r><w:instrText xml:space="preserve"> TOC \o "1-4" \h \z \u </w:instrText></w:r>` +
				`<w:r><w:fldChar w:fldCharType="separate"></w:fldChar></w:r>` +
				`<w:r><w:rPr><w:b></w:b><w:bCs></w:bCs></w:rPr><w:t>Update TOC</w:t></w:r>` +
				`<w:r><w:rPr><w:b></w:b><w:bCs></w:bCs></w:rPr><w:fldChar w:fldCharType="end"></w:fldChar></w:r></w:p></w:sdtContent></w:sdt>`,
		},
	}

	for _, tc := range testCases {
		var result strings.Builder
		encoder := xml.NewEncoder(&result)

		start := xml.StartElement{}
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

func TestToctUnmarshalXML(t *testing.T) {
	// Marshal the paragraph to XML
	var buf bytes.Buffer

	in := ctypes.NewTableOfContents("Table of Contents", "", "Calibri", "Update TOC", 22, 4)

	encoder := xml.NewEncoder(&buf)
	err := encoder.Encode(in)
	if err != nil {
		t.Errorf("Error during MarshalXML: %v", err)
	}

	err = encoder.Flush()
	if err != nil {
		t.Errorf("Error flushing encoder: %v", err)
	}

	// Unmarshal the XML back to a paragraph
	var out ctypes.Sdt
	ns := map[string]string{
		"w": constants.WMLNamespace,
	}
	decoder := xml.NewDecoder(&buf)
	decoder.DefaultSpace = constants.WMLNamespace
	decoder.Entity = ns

	err = decoder.Decode(&out)
	if err != nil {
		t.Errorf("Error unmarshaling XML to sdt: %v", err)
		return
	}

	// Compare the decoded result with the expectedStruct
	reporter := DiffReporter{}
	if !cmp.Equal(in, &out, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}
