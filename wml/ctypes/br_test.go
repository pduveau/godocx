package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestBreakMarshaling(t *testing.T) {
	breakType := stypes.BreakTypePage
	br := ctypes.NewBreak(breakType)

	expectedXML := `<w:br w:type="page"></w:br>`

	xmlData, err := xml.Marshal(br)
	if err != nil {
		t.Fatalf("Error marshaling Break to XML: %v", err)
	}

	if strings.TrimSpace(string(xmlData)) != expectedXML {
		t.Errorf("Unexpected XML output. Expected:\n%s\nGot:\n%s", expectedXML, string(xmlData))
	}

	var result ctypes.Break
	err = xml.Unmarshal(xmlData, &result)
	if err != nil {
		t.Fatalf("Error unmarshaling XML to Break: %v", err)
	}

	// Compare the decoded result with the expectedStruct
	reporter := DiffReporter{}
	if !cmp.Equal(br, &result, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}
