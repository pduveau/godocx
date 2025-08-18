package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestParagraphProp(t *testing.T) {
	xmlString := `<w:pPr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:pStyle w:val="Heading1"></w:pStyle>
  <w:jc w:val="center"></w:jc>
</w:pPr>`

	var parsedParagraphProp ctypes.ParagraphProp
	err := xml.Unmarshal([]byte(xmlString), &parsedParagraphProp)
	if err != nil {
		t.Fatalf("Error unmarshaling XML to ParagraphProp: %v", err)
	}

	expectedParagraphProp := ctypes.ParagraphProp{
		Style:         ctypes.NewCTString("Heading1"),
		Justification: ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
	}

	reporter := DiffReporter{}
	if !cmp.Equal(expectedParagraphProp, parsedParagraphProp, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}

func TestNewParagraphStyle(t *testing.T) {
	expected := "TestStyle"
	style := ctypes.NewCTString(expected)

	if style.Val != expected {
		t.Errorf("NewParagraphStyle() = %s; want %s", style.Val, expected)
	}
}

func TestDefaultParagraphStyle(t *testing.T) {
	expected := "Normal"
	style := ctypes.DefaultParagraphStyle()

	if style.Val != expected {
		t.Errorf("DefaultParagraphStyle() = %s; want %s", style.Val, expected)
	}
}
func TestParagraphProp_MarshalUnmarshal(t *testing.T) {
	paraProp := ctypes.ParagraphProp{
		Style: &ctypes.CTString{
			Val: "teststyle",
		},
		NumProp: &ctypes.NumProp{
			ILvl: ctypes.NewDecimalNum(10),
		},
		Indent: &ctypes.Indent{
			Left: stypes.NewInt(10),
		},
		Spacing: &ctypes.Spacing{
			After: stypes.NewUint64(10),
		},
		Border: &ctypes.ParaBorder{
			Top: &ctypes.Border{
				Val: "single",
			},
		},
		FrameProp: &ctypes.FrameProp{
			Width: stypes.NewInt64(10),
		},
		KeepNext:            &ctypes.OnOff{},
		KeepLines:           &ctypes.OnOff{},
		PageBreakBefore:     &ctypes.OnOff{},
		WindowControl:       &ctypes.OnOff{},
		SuppressLineNmbrs:   &ctypes.OnOff{},
		SuppressAutoHyphens: &ctypes.OnOff{},
		Kinsoku:             &ctypes.OnOff{},
		WordWrap:            &ctypes.OnOff{},
		OverflowPunct:       &ctypes.OnOff{},
		TopLinePunct:        &ctypes.OnOff{},
		AutoSpaceDE:         &ctypes.OnOff{},
		AutoSpaceDN:         &ctypes.OnOff{},
		Bidi:                &ctypes.OnOff{},
		AdjustRightInd:      &ctypes.OnOff{},
		SnapToGrid:          &ctypes.OnOff{},
		CtxlSpacing:         &ctypes.OnOff{},
		MirrorIndents:       &ctypes.OnOff{},
		SuppressOverlap:     &ctypes.OnOff{},
		Shading: &ctypes.Shading{
			Val: stypes.ShdDiagStripe,
		},
		TextDirection:    ctypes.NewGenSingleStrVal(stypes.TextDirectionBtLr),
		TextAlignment:    ctypes.NewGenSingleStrVal(stypes.TextAlignAuto),
		TextboxTightWrap: ctypes.NewGenSingleStrVal(stypes.TextboxTightWrapAllLines),
		Tabs: ctypes.Tabs{
			Tab: []ctypes.Tab{
				{
					Val: stypes.CustTabStopBar,
				},
			},
		},
		OutlineLvl: &ctypes.DecimalNum{
			Val: 10000,
		},
		DivID: &ctypes.DecimalNum{
			Val: 2222222,
		},
		ConfStyle: &ctypes.ConfStyle{
			Val: "cnftest",
		},
		RunProperty: &ctypes.RunProperty{
			Shading: ctypes.DefaultShading(),
		},
		Justification: ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
		PPrChange: &ctypes.PPrChange{
			ID:     1,
			Author: "authortest",
		},
		SectPr: &ctypes.SectionProp{
			TitlePg: ctypes.NewGenSingleStrVal(stypes.OnOffTrue),
		},
	}

	// marshaledXML, err := xml.Marshal(paraProp)
	// if err != nil {
	// 	t.Fatalf("Error marshaling XML: %v", err)
	// }

	var result strings.Builder
	encoder := xml.NewEncoder(&result)
	start := xml.StartElement{Name: xml.Name{Local: "w:pPr"}}

	err := paraProp.MarshalXML(encoder, start)
	if err != nil {
		t.Fatalf("Error marshaling XML: %v", err)
	}

	encoder.Flush()
	if err != nil {
		t.Errorf("Error flushing encoder: %v", err)
	}

	marshaledXML := result.String()

	// Unmarshal the marshaled XML back into a new ParagraphProp instance
	var unmarshaledProp ctypes.ParagraphProp
	err = xml.Unmarshal([]byte(marshaledXML), &unmarshaledProp)
	if err != nil {
		t.Fatalf("Error unmarshaling XML: %v", err)
	}

	reporter := DiffReporter{}
	if !cmp.Equal(paraProp, unmarshaledProp, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}

	var rresult strings.Builder
	rencoder := xml.NewEncoder(&rresult)

	err = paraProp.MarshalXML(rencoder, start)
	if err != nil {
		t.Fatalf("Error marshaling XML: %v", err)
	}

	rencoder.Flush()
	if err != nil {
		t.Errorf("Error flushing encoder: %v", err)
	}

	if marshaledXML != rresult.String() {
		t.Errorf("Expected XML :\n%s\nGot:\n%s", result.String(), rresult.String())
	}
}

// <== ParaProp Tests end here ==>

func TestPPrChange_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.PPrChange
		expected string
	}{
		{
			name: "With all attributes",
			input: ctypes.PPrChange{
				ID:       123,
				Author:   "John Doe",
				Date:     stypes.NewString("2024-06-19"),
				ParaProp: &ctypes.ParagraphProp{
					// Initialize ParagraphProp fields here if needed
				},
			},
			expected: `<w:pPrChange id="123" author="John Doe" date="2024-06-19"></w:pPrChange>`,
		},
		{
			name: "Without date attribute",
			input: ctypes.PPrChange{
				ID:       456,
				Author:   "Jane Smith",
				ParaProp: &ctypes.ParagraphProp{
					// Initialize ParagraphProp fields here if needed
				},
			},
			expected: `<w:pPrChange id="456" author="Jane Smith"></w:pPrChange>`,
		},
		{
			name: "Without paraProp",
			input: ctypes.PPrChange{
				ID:     789,
				Author: "Alice Brown",
				Date:   stypes.NewString("2024-06-20"),
			},
			expected: `<w:pPrChange id="789" author="Alice Brown" date="2024-06-20"></w:pPrChange>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "w:pPrChange"}}
			if err := tt.input.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			// Finalize encoding
			encoder.Flush()

			got := strings.TrimSpace(result.String())
			if got != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, got)
			}
		})
	}
}

// <== PPrChange Test end here ==>
