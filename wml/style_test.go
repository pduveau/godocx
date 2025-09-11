package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestStyle_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		style    *wml.Style
		expected string
	}{
		{
			name: "all properties set",
			style: &wml.Style{
				Name:             wml.NewCTString("StyleName"),
				Alias:            wml.NewCTString("Alias"),
				BasedOn:          wml.NewCTString("BaseStyle"),
				Next:             wml.NewCTString("NextStyle"),
				Link_v:           wml.NewCTString("LinkedStyle"),
				AutoRedefine_v:   wml.NewOnOffStruct(wml.OnOffOn),
				Hidden_v:         wml.NewOnOffStruct(wml.OnOffOff),
				UIPriority_v:     wml.NewDecimalNum(1),
				SemiHidden_v:     wml.NewOnOffStruct(wml.OnOffOn),
				UnhideWhenUsed_v: wml.NewOnOffStruct(wml.OnOffOn),
				QFormat_v:        wml.NewOnOffStruct(wml.OnOffOff),
				Locked_v:         wml.NewOnOffStruct(wml.OnOffOn),
				Personal:         wml.NewOnOffStruct(wml.OnOffOff),
				PersonalCompose:  wml.NewOnOffStruct(wml.OnOffOff),
				PersonalReply:    wml.NewOnOffStruct(wml.OnOffOff),
				RevID:            wml.NewGenSingleStrVal(wml.LongHexNum("FF00")),
				ParaProp:         &wml.ParagraphProp{},
				RunProp:          &wml.RunProperty{},
				TableProp:        &wml.TableProp{},
				TableRowProp:     &wml.RowProperty{},
				TableCellProp:    &wml.CellProperty{},
				TableStylePr: []*wml.TableStyleProp{
					{
						Type: wml.TblStyleOverrideWholeTable,
					},
				},
				Type:        wml.NewStyleType(wml.StyleTypeCharacter),
				ID:          wml.NewString("styleID"),
				Default:     wml.NewOnOff(wml.OnOffOn),
				CustomStyle: wml.NewOnOff(wml.OnOffOff),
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
		expected *wml.Style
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
			expected: &wml.Style{
				Name:             wml.NewCTString("StyleName"),
				Alias:            wml.NewCTString("Alias"),
				BasedOn:          wml.NewCTString("BaseStyle"),
				Next:             wml.NewCTString("NextStyle"),
				Link_v:           wml.NewCTString("LinkedStyle"),
				AutoRedefine_v:   wml.NewOnOffStruct(wml.OnOffOn),
				Hidden_v:         wml.NewOnOffStruct(wml.OnOffOff),
				UIPriority_v:     wml.NewDecimalNum(1),
				SemiHidden_v:     wml.NewOnOffStruct(wml.OnOffOn),
				UnhideWhenUsed_v: wml.NewOnOffStruct(wml.OnOffOn),
				QFormat_v:        wml.NewOnOffStruct(wml.OnOffOff),
				Locked_v:         wml.NewOnOffStruct(wml.OnOffOn),
				Personal:         wml.NewOnOffStruct(wml.OnOffOff),
				PersonalCompose:  wml.NewOnOffStruct(wml.OnOffOff),
				PersonalReply:    wml.NewOnOffStruct(wml.OnOffOff),
				RevID:            wml.NewGenSingleStrVal(wml.LongHexNum("FF00")),
				ParaProp:         &wml.ParagraphProp{},
				RunProp:          &wml.RunProperty{},
				TableProp:        &wml.TableProp{},
				TableRowProp:     &wml.RowProperty{},
				TableCellProp:    &wml.CellProperty{},
				TableStylePr: []*wml.TableStyleProp{
					{
						Type: wml.TblStyleOverrideWholeTable,
					},
				},
				Type:        wml.NewStyleType(wml.StyleTypeCharacter),
				ID:          wml.NewString("styleID"),
				Default:     wml.NewOnOff(wml.OnOffOn),
				CustomStyle: wml.NewOnOff(wml.OnOffOff),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var style wml.Style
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
