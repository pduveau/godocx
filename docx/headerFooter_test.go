package docx_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/pduveau/godocx/docx"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestHeaderFooter_MarshalXML(t *testing.T) {
	para := docx.NewParagraphTest(nil)
	para.AddText("Test Header")
	tests := []struct {
		name     string
		input    docx.HeaderFooter
		expected []string
	}{
		{
			name:  "Empty Header",
			input: docx.NewHeaderFooterTest("w:hdr", []docx.DocumentChild{}),
			expected: []string{
				`<w:hdr`,
				`xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`,
				`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`,
				`</w:hdr>`,
			},
		},
		{
			name: "F with Paragraph",
			input: docx.NewHeaderFooterTest("w:ftr", []docx.DocumentChild{
				{Para: para},
			}),
			expected: []string{
				`<w:ftr`,
				`xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`,
				`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`,
				`</w:ftr>`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:hdr"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()
			actual := result.String()

			for _, exp := range tt.expected {
				if !strings.Contains(actual, exp) {
					t.Errorf("Expected XML part not found in actual XML:\nExpected part: %s\nActual XML: %s", exp, actual)
				}
			}
		})
	}
}

func TestRootDoc_AddHeader(t *testing.T) {
	rd := docx.SetupRootDoc()

	// Test adding a default header
	header := rd.AddHeader(stypes.HdrFtrDefault)

	if header == nil {
		t.Fatal("AddHeader returned nil")
	}

	root, filename, _ := header.GetInternalTest()

	if root != rd {
		t.Error("Header root reference is incorrect")
	}

	if strings.Contains(filename, "header1.xml") == false {
		t.Errorf("Expected header filename to contain 'header1.xml', got: %s", filename)
	}

	// Check that section properties were created
	if rd.GetDocTest().Body.SectPr == nil {
		t.Error("Section properties were not created")
	}

	// Check that header reference was added
	if len(rd.GetDocTest().Body.SectPr.HeaderReference) == 0 {
		t.Error("Header reference was not added to section properties")
	}

	if rd.GetDocTest().Body.SectPr.HeaderReference[0].Type != stypes.HdrFtrDefault {
		t.Error("Header reference type is incorrect")
	}
}

func TestHeader_AddParagraphText(t *testing.T) {
	rd := docx.SetupRootDoc()
	header := rd.AddHeader(stypes.HdrFtrDefault)

	para := header.AddParagraphText("Test Header Text")

	if para == nil {
		t.Fatal("AddParagraph returned nil")
	}

	_, _, children := header.GetInternalTest()

	if len(children) != 1 {
		t.Errorf("Expected 1 child, got %d", len(children))
	}

	if children[0].Para != para {
		t.Error("Paragraph not properly added to header children")
	}
}

func TestHeader_AddParagraph(t *testing.T) {
	rd := docx.SetupRootDoc()
	header := rd.AddHeader(stypes.HdrFtrDefault)

	para := header.AddParagraph()

	if para == nil {
		t.Fatal("AddEmptyParagraph returned nil")
	}

	_, _, children := header.GetInternalTest()

	if len(children) != 1 {
		t.Errorf("Expected 1 child, got %d", len(children))
	}

	if children[0].Para != para {
		t.Error("Paragraph not properly added to header children")
	}
}

func TestRootDoc_SaveHeader(t *testing.T) {
	rd := docx.SetupRootDoc()
	header := rd.AddHeader(stypes.HdrFtrDefault)
	header.AddParagraphText("Test Header")

	err := rd.SaveHeader(header)
	if err != nil {
		t.Fatalf("SaveHeader failed: %v", err)
	}

	// Check that header was saved to FileMap
	value, ok := rd.FileMapLoadTest("word/header1.xml")
	if !ok {
		t.Error("Header was not saved to FileMap")
	}

	xmlData, ok := value.([]byte)
	if !ok {
		t.Error("Header data in FileMap is not []byte")
	}

	xmlString := string(xmlData)
	if !strings.Contains(xmlString, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>") {
		t.Error("Header XML does not contain XML declaration")
	}

	if !strings.Contains(xmlString, "<w:hdr") {
		t.Error("Header XML does not contain header element")
	}
}
