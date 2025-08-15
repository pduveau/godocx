package docx

import (
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

// TOC represents a Table of Contents in a document
type toc struct {
	ct   *ctypes.Sdt
	root *RootDoc
}

func (rd *RootDoc) AddTableOfContents(title, style, font, help string, fontsize uint64, maxLevel int) {
	ct_toc := ctypes.NewTableOfContents(title, style, font, help, fontsize, maxLevel)

	// Insert at the beginning
	rd.Document.Body.Children = append(rd.Document.Body.Children, DocumentChild{
		Toc: &toc{ct: ct_toc, root: rd},
	})
}

func (rd *RootDoc) AddTableOfFigures(styleName string) {
	styleID := "tableoffigures"

	paraStyle := ctypes.Style{
		Type:           stypes.NewStyleType(stypes.StyleTypeParagraph),
		CustomStyle:    stypes.NewOnOff(stypes.OnOffOne),
		ID:             stypes.NewString(styleID),
		Name:           ctypes.NewCTString(styleName),
		BasedOn:        ctypes.NewCTString("Normal"),
		UIPriority:     ctypes.NewDecimalNum(99),
		UnhideWhenUsed: &ctypes.OnOff{},
	}

	rd.AddOrReplaceStyle(paraStyle)

	p := rd.AddEmptyParagraph().Style(styleID).AddTab(stypes.CustTabStopRight, 9736, stypes.CustLeadCharDot)
	p.GetCT().Property.RunProperty = &ctypes.RunProperty{NoGrammar: &ctypes.OnOff{}}
	r := p.AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		FldChar: &ctypes.FldChar{FldCharType: stypes.FieldCharTypeBegin},
	})
	r = p.AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		InstrText: &ctypes.RawText{Text: ` TOC \h \z \c "Figure" `},
	})
	r = p.AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		FldChar: &ctypes.FldChar{FldCharType: stypes.FieldCharTypeSeparate},
	})
	r = rd.AddEmptyParagraph().AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		FldChar: &ctypes.FldChar{FldCharType: stypes.FieldCharTypeEnd},
	})
}
