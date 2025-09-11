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
		Style_v:         ctypes.NewCTString("Heading1"),
		Justification_v: ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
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
		Style_v: &ctypes.CTString{
			Val: "teststyle",
		},
		NumProp_v: &ctypes.NumProp{
			ILvl: ctypes.NewDecimalNum(10),
		},
		Indent_v: &ctypes.Indent{
			Left_v: stypes.NewInt(10),
		},
		Spacing_v: &ctypes.Spacing{
			After: stypes.NewUint64(10),
		},
		Border_v: &ctypes.ParaBorder{
			Top: &ctypes.Border{
				Val: "single",
			},
		},
		FrameProp_v: &ctypes.FrameProp{
			Width: stypes.NewInt64(10),
		},
		KeepNext_v:            &ctypes.OnOff{},
		KeepLines_v:           &ctypes.OnOff{},
		PageBreakBefore_v:     &ctypes.OnOff{},
		WindowControl_v:       &ctypes.OnOff{},
		SuppressLineNmbrs_v:   &ctypes.OnOff{},
		SuppressAutoHyphens_v: &ctypes.OnOff{},
		Kinsoku_v:             &ctypes.OnOff{},
		WordWrap_v:            &ctypes.OnOff{},
		OverflowPunct_v:       &ctypes.OnOff{},
		TopLinePunct_v:        &ctypes.OnOff{},
		AutoSpaceDE_v:         &ctypes.OnOff{},
		AutoSpaceDN_v:         &ctypes.OnOff{},
		Bidi_v:                &ctypes.OnOff{},
		AdjustRightInd_v:      &ctypes.OnOff{},
		SnapToGrid_v:          &ctypes.OnOff{},
		CtxlSpacing_v:         &ctypes.OnOff{},
		MirrorIndents_v:       &ctypes.OnOff{},
		SuppressOverlap_v:     &ctypes.OnOff{},
		Shading_v: &ctypes.Shading{
			Val: stypes.ShdDiagStripe,
		},
		TextDirection_v:    ctypes.NewGenSingleStrVal(stypes.TextDirectionBottomToTopLeftToRight),
		TextAlignment_v:    ctypes.NewGenSingleStrVal(stypes.TextAlignAuto),
		TextboxTightWrap_v: ctypes.NewGenSingleStrVal(stypes.TextboxTightWrapAllLines),
		Tabs_v: ctypes.Tabs{
			Tab: []ctypes.Tab{
				{
					Val: stypes.CustTabStopBar,
				},
			},
		},
		OutlineLvl_v: &ctypes.DecimalNum{
			Val: 10000,
		},
		DivID_v: &ctypes.DecimalNum{
			Val: 2222222,
		},
		ConfStyle_v: &ctypes.ConfStyle{
			Val: "cnftest",
		},
		RunProperty: &ctypes.RunProperty{
			Shading: ctypes.DefaultShading(),
		},
		Justification_v: ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
		PPrChange_v: &ctypes.PPrChange{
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
