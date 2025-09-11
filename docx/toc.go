package docx

import (
	"fmt"

	"github.com/pduveau/godocx/wml"
)

// TOC represents a Table of Contents in a document
type toc struct {
	ct   *wml.Sdt
	root *RootDoc
}

// AddTableOfContents Append an empty table of contents. Should be updated manually with Microsoft Word
//
// Parameters:
// - title is the title of the TOC (language dependent)
// - style is the style to apply to the title
// - font
// - help is the text of the paragraph within the doc to propose to update

func (rd *RootDoc) AddTableOfContents(title, style, font, help string, fontsize uint64, maxLevel int) {
	ct_toc := wml.NewTableOfContents(title, style, font, help, fontsize, maxLevel)

	// append it
	rd.document.Body.Children = append(rd.document.Body.Children, DocumentChild{
		Toc: &toc{ct: ct_toc, root: rd},
	})
}

func (rd *RootDoc) AddTableOfItems(itemSelector, styleName string) {
	styleID := "tableoffigures"
	if itemSelector == "" {
		return
	}
	if styleName == "" {
		styleName = "Table of " + itemSelector + "s"
	}

	item := fmt.Sprintf(` TOC \h \z \c "%s" `, itemSelector)

	paraStyle := &wml.Style{
		Type:             wml.NewStyleType(wml.StyleTypeParagraph),
		CustomStyle:      wml.NewOnOff(wml.OnOffOne),
		ID:               wml.NewString(styleID),
		Name:             wml.NewCTString(styleName),
		BasedOn:          wml.NewCTString("Normal"),
		UIPriority_v:     wml.NewDecimalNum(99),
		UnhideWhenUsed_v: &wml.OnOff{},
	}

	rd.AddOrReplaceStyle(paraStyle)

	p := rd.AddParagraph().Style(styleID).AddTab(wml.CustTabStopRight, 9736, wml.CustLeadCharDot)
	p.GetCT().Property.RunProperty = &wml.RunProperty{NoGrammar_v: &wml.OnOff{}}
	r := p.AddRun()
	r.ct.Children = append(r.ct.Children, wml.RunChild{
		FldChar: &wml.FldChar{FldCharType: wml.FieldCharTypeBegin},
	})
	r = p.AddRun()
	r.ct.Children = append(r.ct.Children, wml.RunChild{
		InstrText: &wml.RawText{Text: item},
	})
	r = p.AddRun()
	r.ct.Children = append(r.ct.Children, wml.RunChild{
		FldChar: &wml.FldChar{FldCharType: wml.FieldCharTypeSeparate},
	})
	r = rd.AddParagraph().AddRun()
	r.ct.Children = append(r.ct.Children, wml.RunChild{
		FldChar: &wml.FldChar{FldCharType: wml.FieldCharTypeEnd},
	})
}
