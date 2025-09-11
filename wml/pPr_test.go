package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestParagraphProp(t *testing.T) {
	xmlString := `<w:pPr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:pStyle w:val="Heading1"></w:pStyle>
  <w:jc w:val="center"></w:jc>
</w:pPr>`

	var parsedParagraphProp wml.ParagraphProp
	err := xml.Unmarshal([]byte(xmlString), &parsedParagraphProp)
	if err != nil {
		t.Fatalf("Error unmarshaling XML to ParagraphProp: %v", err)
	}

	expectedParagraphProp := wml.ParagraphProp{
		Style_v:         wml.NewCTString("Heading1"),
		Justification_v: wml.NewGenSingleStrVal(wml.JustificationCenter),
	}

	reporter := DiffReporter{}
	if !cmp.Equal(expectedParagraphProp, parsedParagraphProp, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}

func TestNewParagraphStyle(t *testing.T) {
	expected := "TestStyle"
	style := wml.NewCTString(expected)

	if style.Val != expected {
		t.Errorf("NewParagraphStyle() = %s; want %s", style.Val, expected)
	}
}

func TestDefaultParagraphStyle(t *testing.T) {
	expected := "Normal"
	style := wml.DefaultParagraphStyle()

	if style.Val != expected {
		t.Errorf("DefaultParagraphStyle() = %s; want %s", style.Val, expected)
	}
}
func TestParagraphProp_MarshalUnmarshal(t *testing.T) {
	paraProp := wml.ParagraphProp{
		Style_v: &wml.CTString{
			Val: "teststyle",
		},
		NumProp_v: &wml.NumProp{
			ILvl: wml.NewDecimalNum(10),
		},
		Indent_v: &wml.Indent{
			Left_v: wml.NewInt(10),
		},
		Spacing_v: &wml.Spacing{
			After: wml.NewUint64(10),
		},
		Border_v: &wml.ParaBorder{
			Top: &wml.Border{
				Val: "single",
			},
		},
		FrameProp_v: &wml.FrameProp{
			Width: wml.NewInt64(10),
		},
		KeepNext_v:            &wml.OnOff{},
		KeepLines_v:           &wml.OnOff{},
		PageBreakBefore_v:     &wml.OnOff{},
		WindowControl_v:       &wml.OnOff{},
		SuppressLineNmbrs_v:   &wml.OnOff{},
		SuppressAutoHyphens_v: &wml.OnOff{},
		Kinsoku_v:             &wml.OnOff{},
		WordWrap_v:            &wml.OnOff{},
		OverflowPunct_v:       &wml.OnOff{},
		TopLinePunct_v:        &wml.OnOff{},
		AutoSpaceDE_v:         &wml.OnOff{},
		AutoSpaceDN_v:         &wml.OnOff{},
		Bidi_v:                &wml.OnOff{},
		AdjustRightInd_v:      &wml.OnOff{},
		SnapToGrid_v:          &wml.OnOff{},
		CtxlSpacing_v:         &wml.OnOff{},
		MirrorIndents_v:       &wml.OnOff{},
		SuppressOverlap_v:     &wml.OnOff{},
		Shading_v: &wml.ShadingStruct{
			Val: wml.ShdDiagStripe,
		},
		TextDirection_v:    wml.NewGenSingleStrVal(wml.TextDirectionBottomToTopLeftToRight),
		TextAlignment_v:    wml.NewGenSingleStrVal(wml.TextAlignAuto),
		TextboxTightWrap_v: wml.NewGenSingleStrVal(wml.TextboxTightWrapAllLines),
		Tabs_v: wml.Tabs{
			Tab: []wml.Tab{
				{
					Val: wml.CustTabStopBar,
				},
			},
		},
		OutlineLvl_v: &wml.DecimalNum{
			Val: 10000,
		},
		DivID_v: &wml.DecimalNum{
			Val: 2222222,
		},
		ConfStyle_v: &wml.ConfStyle{
			Val: "cnftest",
		},
		RunProperty: &wml.RunProperty{
			Shading_v: wml.DefaultShading(),
		},
		Justification_v: wml.NewGenSingleStrVal(wml.JustificationCenter),
		PPrChange_v: &wml.PPrChange{
			ID:     1,
			Author: "authortest",
		},
		SectPr: &wml.SectionProp{
			TitlePg: wml.NewGenSingleStrVal(wml.OnOffTrue),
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
	var unmarshaledProp wml.ParagraphProp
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
		input    wml.PPrChange
		expected string
	}{
		{
			name: "With all attributes",
			input: wml.PPrChange{
				ID:       123,
				Author:   "John Doe",
				Date:     wml.NewString("2024-06-19"),
				ParaProp: &wml.ParagraphProp{
					// Initialize ParagraphProp fields here if needed
				},
			},
			expected: `<w:pPrChange id="123" author="John Doe" date="2024-06-19"></w:pPrChange>`,
		},
		{
			name: "Without date attribute",
			input: wml.PPrChange{
				ID:       456,
				Author:   "Jane Smith",
				ParaProp: &wml.ParagraphProp{
					// Initialize ParagraphProp fields here if needed
				},
			},
			expected: `<w:pPrChange id="456" author="Jane Smith"></w:pPrChange>`,
		},
		{
			name: "Without paraProp",
			input: wml.PPrChange{
				ID:     789,
				Author: "Alice Brown",
				Date:   wml.NewString("2024-06-20"),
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
