package ctypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestStyle_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		style    *ctypes.Style
		expected string
	}{
		{
			name: "all properties set",
			style: &ctypes.Style{
				Name:            ctypes.NewCTString("StyleName"),
				Alias:           ctypes.NewCTString("Alias"),
				BasedOn:         ctypes.NewCTString("BaseStyle"),
				Next:            ctypes.NewCTString("NextStyle"),
				Link:            ctypes.NewCTString("LinkedStyle"),
				AutoRedefine:    ctypes.NewOnOffStruct(stypes.OnOffOn),
				Hidden:          ctypes.NewOnOffStruct(stypes.OnOffOff),
				UIPriority:      ctypes.NewDecimalNum(1),
				SemiHidden:      ctypes.NewOnOffStruct(stypes.OnOffOn),
				UnhideWhenUsed:  ctypes.NewOnOffStruct(stypes.OnOffOn),
				QFormat:         ctypes.NewOnOffStruct(stypes.OnOffOff),
				Locked:          ctypes.NewOnOffStruct(stypes.OnOffOn),
				Personal:        ctypes.NewOnOffStruct(stypes.OnOffOff),
				PersonalCompose: ctypes.NewOnOffStruct(stypes.OnOffOff),
				PersonalReply:   ctypes.NewOnOffStruct(stypes.OnOffOff),
				RevID:           ctypes.NewGenSingleStrVal(stypes.LongHexNum("FF00")),
				ParaProp:        &ctypes.ParagraphProp{},
				RunProp:         &ctypes.RunProperty{},
				TableProp:       &ctypes.TableProp{},
				TableRowProp:    &ctypes.RowProperty{},
				TableCellProp:   &ctypes.CellProperty{},
				TableStylePr: []ctypes.TableStyleProp{
					{
						Type: stypes.TblStyleOverrideWholeTable,
					},
				},
				Type:        stypes.NewStyleType(stypes.StyleTypeCharacter),
				ID:          stypes.NewString("styleID"),
				Default:     stypes.NewOnOff(stypes.OnOffOn),
				CustomStyle: stypes.NewOnOff(stypes.OnOffOff),
			},
			expected: `<w:style w:type="character" w:default="on" w:customStyle="off" w:styleId="styleID">` +
				`<w:name w:val="StyleName"></w:name>` +
				`<w:alias w:val="Alias"></w:alias>` +
				`<w:basedOn w:val="BaseStyle"></w:basedOn>` +
				`<w:next w:val="NextStyle"></w:next>` +
				`<w:link w:val="LinkedStyle"></w:link>` +
				`<w:autoRedefine w:val="on"></w:autoRedefine>` +
				`<w:hidden w:val="off"></w:hidden>` +
				`<w:uiPriority w:val="1"></w:uiPriority>` +
				`<w:semiHidden w:val="on"></w:semiHidden>` +
				`<w:unhideWhenUsed w:val="on"></w:unhideWhenUsed>` +
				`<w:qFormat w:val="off"></w:qFormat>` +
				`<w:locked w:val="on"></w:locked>` +
				`<w:personal w:val="off"></w:personal>` +
				`<w:personalCompose w:val="off"></w:personalCompose>` +
				`<w:personalReply w:val="off"></w:personalReply>` +
				`<w:rsid w:val="FF00"></w:rsid>` +
				`<w:tblPr></w:tblPr>` +
				`<w:tblStylePr w:type="wholeTable"></w:tblStylePr>` +
				`</w:style>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := xml.Marshal(tt.style)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := string(output); got != tt.expected {
				t.Errorf("Expected:\n%s,\nBut got:\n%s", tt.expected, got)
			}
		})
	}
}
func TestStyle_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		xmlInput string
		expected *ctypes.Style
	}{
		{
			name: "all properties set",
			xmlInput: `<w:style w:type="character" w:default="on" w:customStyle="off" w:styleId="styleID">
							<w:name w:val="StyleName"></w:name>
							<w:alias w:val="Alias"></w:alias>
							<w:basedOn w:val="BaseStyle"></w:basedOn>
							<w:next w:val="NextStyle"></w:next>
							<w:link w:val="LinkedStyle"></w:link>
							<w:autoRedefine w:val="on"></w:autoRedefine>
							<w:hidden w:val="off"></w:hidden>
							<w:uiPriority w:val="1"></w:uiPriority>
							<w:semiHidden w:val="on"></w:semiHidden>
							<w:unhideWhenUsed w:val="on"></w:unhideWhenUsed>
							<w:qFormat w:val="off"></w:qFormat>
							<w:locked w:val="on"></w:locked>
							<w:personal w:val="off"></w:personal>
							<w:personalCompose w:val="off"></w:personalCompose>
							<w:personalReply w:val="off"></w:personalReply>
							<w:rsid w:val="FF00"></w:rsid>
							<w:pPr></w:pPr>
							<w:rPr></w:rPr>
							<w:tblPr></w:tblPr>
							<w:trPr></w:trPr>
							<w:tcPr></w:tcPr>
							<w:tblStylePr w:type="wholeTable"></w:tblStylePr>
						</w:style>`,
			expected: &ctypes.Style{
				Name:            ctypes.NewCTString("StyleName"),
				Alias:           ctypes.NewCTString("Alias"),
				BasedOn:         ctypes.NewCTString("BaseStyle"),
				Next:            ctypes.NewCTString("NextStyle"),
				Link:            ctypes.NewCTString("LinkedStyle"),
				AutoRedefine:    ctypes.NewOnOffStruct(stypes.OnOffOn),
				Hidden:          ctypes.NewOnOffStruct(stypes.OnOffOff),
				UIPriority:      ctypes.NewDecimalNum(1),
				SemiHidden:      ctypes.NewOnOffStruct(stypes.OnOffOn),
				UnhideWhenUsed:  ctypes.NewOnOffStruct(stypes.OnOffOn),
				QFormat:         ctypes.NewOnOffStruct(stypes.OnOffOff),
				Locked:          ctypes.NewOnOffStruct(stypes.OnOffOn),
				Personal:        ctypes.NewOnOffStruct(stypes.OnOffOff),
				PersonalCompose: ctypes.NewOnOffStruct(stypes.OnOffOff),
				PersonalReply:   ctypes.NewOnOffStruct(stypes.OnOffOff),
				RevID:           ctypes.NewGenSingleStrVal(stypes.LongHexNum("FF00")),
				ParaProp:        &ctypes.ParagraphProp{},
				RunProp:         &ctypes.RunProperty{},
				TableProp:       &ctypes.TableProp{},
				TableRowProp:    &ctypes.RowProperty{},
				TableCellProp:   &ctypes.CellProperty{},
				TableStylePr: []ctypes.TableStyleProp{
					{
						Type: stypes.TblStyleOverrideWholeTable,
					},
				},
				Type:        stypes.NewStyleType(stypes.StyleTypeCharacter),
				ID:          stypes.NewString("styleID"),
				Default:     stypes.NewOnOff(stypes.OnOffOn),
				CustomStyle: stypes.NewOnOff(stypes.OnOffOff),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var style ctypes.Style
			err := xml.Unmarshal([]byte(tt.xmlInput), &style)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, &style, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
