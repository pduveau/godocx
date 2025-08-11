// gomutex project main.go
package main

import (
	"github.com/pduveau/godocx"
	"github.com/pduveau/godocx/docx"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func main() {
	d, _ := godocx.NewDocument()

	spacing := &ctypes.Spacing{
		After:    stypes.NewUint64(0),
		Line:     stypes.NewInt(240),
		LineRule: stypes.NewLineSpacingRule(stypes.LineSpacingRuleAuto),
	}

	runprop := &ctypes.RunProperty{
		Fonts: &ctypes.RunFonts{
			Ascii: "Calibri",
			HAnsi: "Calibri",
		},
		Size: &ctypes.FontSize{Value: 22},
	}

	paraStyle := ctypes.Style{
		Type:        stypes.NewStyleType(stypes.StyleTypeParagraph),
		CustomStyle: stypes.NewOnOff(stypes.OnOffOne),
		ID:          stypes.NewString("MyStyle"),
		Name:        ctypes.NewCTString("My Style"),
		QFormat:     &ctypes.OnOff{},
		ParaProp: &ctypes.ParagraphProp{
			Spacing: spacing,
		},
		RunProp: runprop,
	}

	d.DocStyles.StyleList = append(d.DocStyles.StyleList, paraStyle)

	myTableBorder := ctypes.NewCellBorder(stypes.BorderStyleSingle, "auto", "0", 4)

	myTableCellMargin := ctypes.NewTableWidth(57, stypes.TableWidthDxa)

	tableStyle := ctypes.Style{
		Type:        stypes.NewStyleType(stypes.StyleTypeTable),
		CustomStyle: stypes.NewOnOff(stypes.OnOffOne),
		ID:          stypes.NewString("RequirementTable"),
		Name:        ctypes.NewCTString("Requirement Table"),
		BasedOn:     ctypes.NewCTString("TableauNormal"),
		UIPriority:  ctypes.NewDecimalNum(99),
		ParaProp:    &ctypes.ParagraphProp{Spacing: spacing},
		RunProp:     runprop,
		TableProp: &ctypes.TableProp{
			RowCountInRowBand: ctypes.NewDecimalNum(1),
			RowCountInColBand: ctypes.NewDecimalNum(1),
			Borders: &ctypes.TableBorders{
				Top:     myTableBorder,
				Bottom:  myTableBorder,
				Left:    myTableBorder,
				Right:   myTableBorder,
				InsideH: myTableBorder,
				InsideV: myTableBorder,
			},
			CellMargin: &ctypes.CellMargins{
				Left:  myTableCellMargin,
				Right: myTableCellMargin,
			},
		},
		TableCellProp: &ctypes.CellProperty{
			Shading: ctypes.NewShading().SetColor("auto").SetFill("auto").SetShadingType(stypes.ShdClear),
			VAlign:  ctypes.NewGenSingleStrVal(stypes.VerticalJcCenter),
		},
		TableStylePr: []ctypes.TableStyleProp{
			{
				Type: stypes.TblStyleOverrideFirstCol,
				RunProp: &ctypes.RunProperty{
					Bold: &ctypes.OnOff{},
				},
			},
			{
				Type: stypes.TblStyleOverrideBand1Vert,
				ParaProp: &ctypes.ParagraphProp{
					Justification: ctypes.NewGenSingleStrVal(stypes.JustificationLeft),
				},
			},
			{
				Type: stypes.TblStyleOverrideBand1Horz,

				CellProp: &ctypes.CellProperty{
					Shading: &ctypes.Shading{
						Val:            stypes.ShdClear,
						Color:          stypes.NewString(stypes.ColorIndexAuto),
						Fill:           stypes.NewString("D9D9D9"),
						ThemeFill:      stypes.NewThemeColor(stypes.ThemeColorBackground1),
						ThemeFillShade: stypes.NewString("D9"),
					},
				},
			},
		},
	}

	d.DocStyles.StyleList = append(d.DocStyles.StyleList, tableStyle)

	//t := d.AddTable()
	t := docx.NewFreeTable()
	t.Grid(1379, 7688)
	t.Style("RequirementTable", 0) //docx.TABLE_STYLE_OPTION_HORIZONTAL_BAND|docx.TABLE_STYLE_OPTION_FIRST_COLUMN)

	r := t.AddRow()
	c := r.AddCell().Width(1379, stypes.TableWidthDxa)
	c.AddEmptyPara().KeepNext().LangCheck(false).Style("MyStyle").AddText("ID")

	c = r.AddCell().Width(7688, stypes.TableWidthDxa)
	c.AddEmptyPara().KeepNext().LangCheck(false).Style("MyStyle").AddText("MonID")

	r = t.AddRow()
	c = r.AddCell().Width(1379, stypes.TableWidthDxa)
	c.AddEmptyPara().KeepNext().LangCheck("fr-FR").Style("MyStyle").AddText("Exigences")

	c = r.AddCell().Width(7688, stypes.TableWidthDxa)
	c.AddEmptyPara().KeepNext().LangCheck("fr-FR").Style("MyStyle").AddText("Mon test")

	d.AppendFreeTable(t)

	d.SaveTo("test.docx")
}
