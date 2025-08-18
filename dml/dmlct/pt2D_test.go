package dmlct_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlct"
)

func TestNewPoint2D(t *testing.T) {
	x := uint64(100)
	y := uint64(200)
	start := dmlct.NewPoint2D(x, y)

	if start.XAxis != x {
		t.Errorf("NewPoint2D() failed: Expected XAxis %d, got %d", x, start.XAxis)
	}

	if start.YAxis != y {
		t.Errorf("NewPoint2D() failed: Expected YAxis %d, got %d", y, start.YAxis)
	}
}

func TestMarshalPoint2D(t *testing.T) {
	start := &dmlct.Point2D{
		XAxis: 100,
		YAxis: 200,
	}

	var result strings.Builder
	encoder := xml.NewEncoder(&result)

	startElement := xml.StartElement{Name: xml.Name{Local: "wp:start"}}
	err := start.MarshalXML(encoder, startElement)
	if err != nil {
		t.Fatalf("MarshalXML() failed: %v", err)
	}

	err = encoder.Flush()
	if err != nil {
		t.Fatalf("Flush() failed: %v", err)
	}

	expectedXML := `<wp:start x="100" y="200"></wp:start>`
	if result.String() != expectedXML {
		t.Errorf("MarshalXML() failed: Expected XML:\n%s\nBut got:\n%s", expectedXML, result.String())
	}
}

func TestUnmarshalPoint2D(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlct.Point2D
	}{
		{
			inputXML: `<wp:start x="100" y="200"></wp:start>`,
			expected: dmlct.Point2D{
				XAxis: 100,
				YAxis: 200,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var result dmlct.Point2D

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Unmarshal() failed: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
