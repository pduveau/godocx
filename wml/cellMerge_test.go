package wml_test

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestCellMerge_MarshalXML(t *testing.T) {
	// Create a CellMerge instance for testing
	cellMerge := &wml.CellMerge{
		ID:         1,
		Author:     "John Doe",
		Date:       nil,
		VMerge:     wml.NewVMerge(wml.VMergeCont),
		VMergeOrig: wml.NewVMerge(wml.VMergeRest),
	}

	// Marshal the CellMerge instance to XML
	xmlData, err := xml.Marshal(cellMerge)
	if err != nil {
		t.Fatalf("Error marshaling CellMerge to XML: %v", err)
	}

	// Define the expected XML string
	expectedXMLString := `<CellMerge w:id="1" w:author="John Doe" w:vMerge="cont" w:vMergeOrig="rest"></CellMerge>`

	// Compare the generated XML with the expected XML string
	if !bytes.Contains(xmlData, []byte(expectedXMLString)) {
		t.Errorf("Expected XML string %s, got %s", expectedXMLString, string(xmlData))
	}
}

func TestCellMerge_UnmarshalXML(t *testing.T) {
	// Define a sample XML data corresponding to CellMerge structure
	xmlData := []byte(`<CellMerge w:id="2" w:author="Jane Smith" w:date="2024-06-25" w:vMerge="rest"></CellMerge>`)

	// Define the expected CellMerge instance after unmarshaling
	expectedCellMerge := &wml.CellMerge{
		ID:         2,
		Author:     "Jane Smith",
		Date:       xmlStrPtr("2024-06-25"), // Helper function to get pointer to string
		VMerge:     wml.NewVMerge(wml.VMergeRest),
		VMergeOrig: nil,
	}

	// Variable to hold unmarshaled CellMerge instance
	var unmarshaledCellMerge wml.CellMerge

	// Unmarshal the XML into the CellMerge instance
	err := xml.Unmarshal(xmlData, &unmarshaledCellMerge)
	if err != nil {
		t.Fatalf("Error unmarshaling XML to CellMerge: %v", err)
	}

	// Compare the decoded result with the expectedStruct
	reporter := DiffReporter{}
	if !cmp.Equal(&unmarshaledCellMerge, expectedCellMerge, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}

// Helper function to return pointer to string
func xmlStrPtr(s string) *string {
	return &s
}
