package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestTableStyleProp_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		prop     *wml.TableStyleProp
		expected string
	}{
		{
			name: "all properties set",
			prop: &wml.TableStyleProp{
				ParaProp:  &wml.ParagraphProp{},
				RunProp:   &wml.RunProperty{},
				TableProp: &wml.TableProp{},
				RowProp:   &wml.RowProperty{},
				CellProp:  &wml.CellProperty{},
				Type:      wml.TblStyleOverrideType("testType"),
			},
			expected: `<w:tblStylePr w:type="testType"><w:tblPr></w:tblPr></w:tblStylePr>`,
		},
		{
			name: "some properties nil",
			prop: &wml.TableStyleProp{
				ParaProp:  nil,
				RunProp:   &wml.RunProperty{},
				TableProp: nil,
				RowProp:   &wml.RowProperty{},
				CellProp:  nil,
				Type:      wml.TblStyleOverrideType("testType"),
			},
			expected: `<w:tblStylePr w:type="testType"></w:tblStylePr>`,
		},
		{
			name: "all properties nil",
			prop: &wml.TableStyleProp{
				ParaProp:  nil,
				RunProp:   nil,
				TableProp: nil,
				RowProp:   nil,
				CellProp:  nil,
				Type:      wml.TblStyleOverrideType("testType"),
			},
			expected: `<w:tblStylePr w:type="testType"></w:tblStylePr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := xml.Marshal(tt.prop)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := string(output); got != tt.expected {
				t.Errorf("expected\n%s\n But got\n%s", tt.expected, got)
			}
		})
	}
}

func TestTableStyleProp_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		xmlInput string
		expected *wml.TableStyleProp
	}{
		{
			name: "all properties set",
			xmlInput: `<w:tblStylePr w:type="neCell">
							<w:pPr></w:pPr>
							<w:rPr></w:rPr>
							<w:tblPr></w:tblPr>
							<w:trPr></w:trPr>
							<w:tcPr></w:tcPr>
						</w:tblStylePr>`,
			expected: &wml.TableStyleProp{
				ParaProp:  &wml.ParagraphProp{},
				RunProp:   &wml.RunProperty{},
				TableProp: &wml.TableProp{},
				RowProp:   &wml.RowProperty{},
				CellProp:  &wml.CellProperty{},
				Type:      wml.TblStyleOverrideNeCell,
			},
		},
		{
			name: "some properties nil",
			xmlInput: `<w:tblStylePr w:type="neCell">
							<w:rPr></w:rPr>
							<w:trPr></w:trPr>
						</w:tblStylePr>`,
			expected: &wml.TableStyleProp{
				RunProp: &wml.RunProperty{},
				RowProp: &wml.RowProperty{},
				Type:    wml.TblStyleOverrideNeCell,
			},
		},
		{
			name:     "all properties nil",
			xmlInput: `<w:tblStylePr w:type="neCell"></w:tblStylePr>`,
			expected: &wml.TableStyleProp{
				Type: wml.TblStyleOverrideNeCell,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var prop wml.TableStyleProp
			err := xml.Unmarshal([]byte(tt.xmlInput), &prop)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, &prop, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
