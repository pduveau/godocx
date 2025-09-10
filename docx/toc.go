package docx

import (
	"fmt"

	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

// TOC represents a Table of Contents in a document
type toc struct {
	ct   *ctypes.Sdt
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
	ct_toc := ctypes.NewTableOfContents(title, style, font, help, fontsize, maxLevel)

	// Insert at the beginning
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

	paraStyle := &ctypes.Style{
		Type:           stypes.NewStyleType(stypes.StyleTypeParagraph),
		CustomStyle:    stypes.NewOnOff(stypes.OnOffOne),
		ID:             stypes.NewString(styleID),
		Name:           ctypes.NewCTString(styleName),
		BasedOn:        ctypes.NewCTString("Normal"),
		UIPriority:     ctypes.NewDecimalNum(99),
		UnhideWhenUsed: &ctypes.OnOff{},
	}

	rd.AddOrReplaceStyle(paraStyle)

	p := rd.AddParagraph().Style(styleID).AddTab(stypes.CustTabStopRight, 9736, stypes.CustLeadCharDot)
	p.GetCT().Property.RunProperty = &ctypes.RunProperty{NoGrammar: &ctypes.OnOff{}}
	r := p.AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		FldChar: &ctypes.FldChar{FldCharType: stypes.FieldCharTypeBegin},
	})
	r = p.AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		InstrText: &ctypes.RawText{Text: item},
	})
	r = p.AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		FldChar: &ctypes.FldChar{FldCharType: stypes.FieldCharTypeSeparate},
	})
	r = rd.AddParagraph().AddRun()
	r.ct.Children = append(r.ct.Children, ctypes.RunChild{
		FldChar: &ctypes.FldChar{FldCharType: stypes.FieldCharTypeEnd},
	})
}
