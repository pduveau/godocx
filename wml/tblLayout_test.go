package wml_test

import (
	"encoding/xml"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestTableLayoutStruct_MarshalXML(t *testing.T) {
	layout := &wml.TableLayoutStruct{LayoutType: wml.NewTableLayoutType(wml.TableLayoutFixed)}

	expected := `<w:tblLayout w:type="fixed"></w:tblLayout>`

	var builder strings.Builder
	encoder := xml.NewEncoder(&builder)
	err := encoder.Encode(layout)
	if err != nil {
		t.Fatalf("Error encoding TableLayoutStruct: %v", err)
	}

	result := builder.String()
	if result != expected {
		t.Errorf("Unexpected XML. Expected: %s, Got: %s", expected, result)
	}
}

func TestLayout_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   wml.TableLayoutStruct
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "Test with Overlap Value `never`",
			inputXML: `<w:tblLayout w:type="fixed"></w:tblLayout>`,
			expected: wml.TableLayoutStruct{LayoutType: wml.NewTableLayoutType(wml.TableLayoutFixed)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.TableLayoutStruct
			err := xml.Unmarshal([]byte(tt.inputXML), &result)

			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if !cmp.Equal(tt.expected.LayoutType, result.LayoutType) {
				t.Error(fmt.Printf("Error expected %v got %v \n", tt.expected.LayoutType, result.LayoutType))
			}

		})
	}
}
