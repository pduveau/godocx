package docx

import (
	"encoding/xml"
	"regexp"

	"github.com/pduveau/godocx/internal"
	"github.com/pduveau/godocx/wml/stypes"
)

var docAttrsOrder = []string{
	"xmlns:wpc", "http://schemas.microsoft.com/office/word/2010/wordprocessingCanvas",
	"xmlns:cx", "http://schemas.microsoft.com/office/drawing/2014/chartex",
	"xmlns:cx1", "http://schemas.microsoft.com/office/drawing/2015/9/8/chartex",
	"xmlns:cx2", "http://schemas.microsoft.com/office/drawing/2015/10/21/chartex",
	"xmlns:cx3", "http://schemas.microsoft.com/office/drawing/2016/5/9/chartex",
	"xmlns:cx4", "http://schemas.microsoft.com/office/drawing/2016/5/10/chartex",
	"xmlns:cx5", "http://schemas.microsoft.com/office/drawing/2016/5/11/chartex",
	"xmlns:cx6", "http://schemas.microsoft.com/office/drawing/2016/5/12/chartex",
	"xmlns:cx7", "http://schemas.microsoft.com/office/drawing/2016/5/13/chartex",
	"xmlns:cx8", "http://schemas.microsoft.com/office/drawing/2016/5/14/chartex",
	"xmlns:mc", "http://schemas.openxmlformats.org/markup-compatibility/2006",
	"xmlns:aink", "http://schemas.microsoft.com/office/drawing/2016/ink",
	"xmlns:am3d", "http://schemas.microsoft.com/office/drawing/2017/model3d",
	"xmlns:o", "urn:schemas-microsoft-com:office:office",
	"xmlns:oel", "http://schemas.microsoft.com/office/2019/extlst",
	"xmlns:r", "http://schemas.openxmlformats.org/officeDocument/2006/relationships",
	"xmlns:m", "http://schemas.openxmlformats.org/officeDocument/2006/math",
	"xmlns:v", "urn:schemas-microsoft-com:vml",
	"xmlns:wp14", "http://schemas.microsoft.com/office/word/2010/wordprocessingDrawing",
	"xmlns:wp", "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing",
	"xmlns:w10", "urn:schemas-microsoft-com:office:word",
	"xmlns:w", "http://schemas.openxmlformats.org/wordprocessingml/2006/main",
	"xmlns:w14", "http://schemas.microsoft.com/office/word/2010/wordml",
	"xmlns:w15", "http://schemas.microsoft.com/office/word/2012/wordml",
	"xmlns:w16cex", "http://schemas.microsoft.com/office/word/2018/wordml/cex",
	"xmlns:w16cid", "http://schemas.microsoft.com/office/word/2016/wordml/cid",
	"xmlns:w16", "http://schemas.microsoft.com/office/word/2018/wordml",
	"xmlns:w16du", "http://schemas.microsoft.com/office/word/2023/wordml/word16du",
	"xmlns:w16sdtdh", "http://schemas.microsoft.com/office/word/2020/wordml/sdtdatahash",
	"xmlns:w16sdtfl", "http://schemas.microsoft.com/office/word/2024/wordml/sdtformatlock",
	"xmlns:w16se", "http://schemas.microsoft.com/office/word/2015/wordml/symex",
	"xmlns:wpg", "http://schemas.microsoft.com/office/word/2010/wordprocessingGroup",
	"xmlns:wpi", "http://schemas.microsoft.com/office/word/2010/wordprocessingInk",
	"xmlns:wne", "http://schemas.microsoft.com/office/word/2006/wordml",
	"xmlns:wps", "http://schemas.microsoft.com/office/word/2010/wordprocessingShape",
	"mc:Ignorable", "w14 w15 w16se w16cid w16 w16cex w16sdtdh w16sdtfl w16du wp14",
}

// var docAttrs = map[string]string{
// 	"xmlns:cx":       "http://schemas.microsoft.com/office/drawing/2014/chartex",
// 	"xmlns:cx1":      "http://schemas.microsoft.com/office/drawing/2015/9/8/chartex",
// 	"xmlns:cx2":      "http://schemas.microsoft.com/office/drawing/2015/10/21/chartex",
// 	"xmlns:cx3":      "http://schemas.microsoft.com/office/drawing/2016/5/9/chartex",
// 	"xmlns:cx4":      "http://schemas.microsoft.com/office/drawing/2016/5/10/chartex",
// 	"xmlns:cx5":      "http://schemas.microsoft.com/office/drawing/2016/5/11/chartex",
// 	"xmlns:cx6":      "http://schemas.microsoft.com/office/drawing/2016/5/12/chartex",
// 	"xmlns:cx7":      "http://schemas.microsoft.com/office/drawing/2016/5/13/chartex",
// 	"xmlns:cx8":      "http://schemas.microsoft.com/office/drawing/2016/5/14/chartex",
// 	"xmlns:mc":       "http://schemas.openxmlformats.org/markup-compatibility/2006",
// 	"xmlns:aink":     "http://schemas.microsoft.com/office/drawing/2016/ink",
// 	"xmlns:am3d":     "http://schemas.microsoft.com/office/drawing/2017/model3d",
// 	"xmlns:o":        "urn:schemas-microsoft-com:office:office",
// 	"xmlns:oel":      "http://schemas.microsoft.com/office/2019/extlst",
// 	"xmlns:r":        "http://schemas.openxmlformats.org/officeDocument/2006/relationships",
// 	"xmlns:m":        "http://schemas.openxmlformats.org/officeDocument/2006/math",
// 	"xmlns:v":        "urn:schemas-microsoft-com:vml",
// 	"xmlns:wp14":     "http://schemas.microsoft.com/office/word/2010/wordprocessingDrawing",
// 	"xmlns:wp":       "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing",
// 	"xmlns:w10":      "urn:schemas-microsoft-com:office:word",
// 	"xmlns:w":        "http://schemas.openxmlformats.org/wordprocessingml/2006/main",
// 	"xmlns:w14":      "http://schemas.microsoft.com/office/word/2010/wordml",
// 	"xmlns:w15":      "http://schemas.microsoft.com/office/word/2012/wordml",
// 	"xmlns:w16cex":   "http://schemas.microsoft.com/office/word/2018/wordml/cex",
// 	"xmlns:w16cid":   "http://schemas.microsoft.com/office/word/2016/wordml/cid",
// 	"xmlns:w16":      "http://schemas.microsoft.com/office/word/2018/wordml",
// 	"xmlns:w16du":    "http://schemas.microsoft.com/office/word/2023/wordml/word16du",
// 	"xmlns:w16sdtdh": "http://schemas.microsoft.com/office/word/2020/wordml/sdtdatahash",
// 	"xmlns:w16sdtfl": "http://schemas.microsoft.com/office/word/2024/wordml/sdtformatlock",
// 	"xmlns:w16se":    "http://schemas.microsoft.com/office/word/2015/wordml/symex",
// 	"xmlns:wpg":      "http://schemas.microsoft.com/office/word/2010/wordprocessingGroup",
// 	"xmlns:wpi":      "http://schemas.microsoft.com/office/word/2010/wordprocessingInk",
// 	"xmlns:wne":      "http://schemas.microsoft.com/office/word/2006/wordml",
// 	"xmlns:wps":      "http://schemas.microsoft.com/office/word/2010/wordprocessingShape",
// 	"mc:Ignorable":   "w14 w15 w16se w16cid w16 w16cex w16sdtdh w16sdtfl w16du wp14",
// }

// This element specifies the contents of a main document part in a WordprocessingML document.
type Document struct {
	// Reference to the RootDoc
	Root *RootDoc

	// Elements
	Background *Background
	Body       *Body

	// Non elements - helper fields
	DocRels      Relationships // DocRels represents relationships specific to the document.
	RID          int
	relativePath string
}

// IncRelationID increments the relation ID of the document and returns the new ID.
// This method is used to generate unique IDs for relationships within the document.
func (doc *Document) IncRelationID() int {
	doc.RID += 1
	return doc.RID
}

// MarshalXML implements the xml.Marshaler interface for the Document type.
func (doc Document) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	start.Name.Local = "w:document"

	for i := 0; i < len(docAttrsOrder); {
		attr := xml.Attr{Name: xml.Name{Local: docAttrsOrder[i]}, Value: docAttrsOrder[i+1]}
		start.Attr = append(start.Attr, attr)
		i += 2
	}

	// for key, value := range docAttrs {
	// 	attr := xml.Attr{Name: xml.Name{Local: key}, Value: value}
	// 	start.Attr = append(start.Attr, attr)
	// }

	err = e.EncodeToken(start)
	if err != nil {
		return err
	}

	if doc.Background != nil {
		if err = doc.Background.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}

	if doc.Body != nil {
		bodyElement := xml.StartElement{Name: xml.Name{Local: "w:body"}}
		if err = e.EncodeElement(doc.Body, bodyElement); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

func (d *Document) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) (err error) {

	for {
		currentToken, err := decoder.Token()
		if err != nil {
			return err
		}

		switch elem := currentToken.(type) {
		case xml.StartElement:
			switch elem.Name.Local {
			case "body":
				body := NewBody(d.Root)
				if err := decoder.DecodeElement(body, &elem); err != nil {
					return err
				}
				d.Body = body
			case "background":
				bg := NewBackground()
				if err := decoder.DecodeElement(bg, &elem); err != nil {
					return err
				}
				d.Background = bg
			default:
				if err = decoder.Skip(); err != nil {
					return err
				}
			}
		case xml.EndElement:
			return nil
		}
	}

}

// AddPageBreak adds a page break to the document by inserting a paragraph containing only a page break.
//
// Returns:
//   - *Paragraph: A pointer to the newly created Paragraph object containing the page break.
//
// Example:
//
//	document := godocx.NewDocument()
//	para := document.AddPageBreak()
func (rd *RootDoc) AddPageBreak() *Paragraph {
	p := rd.AddEmptyParagraph()
	p.AddRun().AddBreak(internal.ToPtr(stypes.BreakTypePage))

	return p
}

// FindParagraphIndex find a the first paragraph matching a regexp.
//
// Returns:
//   - the position of the first match is the children (-1 if not found).
//   - the sub match strings see regexp.FindStringSubmatch() for details
//
// Example:
//
//  re := regexp.MustCompile("^[(.*)]$")
//	document := godocx.OpenDocument(path)
//	position, matches := document.FindParagraphIndex(re)
//  if position > -1 {
//       some code ...
//  }

func (rd *RootDoc) FindParagraphIndex(filter *regexp.Regexp) (int, []string) {
	for i, item := range rd.Document.Body.Children {
		if item.Para != nil {
			ok, sub := item.Para.ct.Match(filter)
			if ok {
				return i, sub
			}
		}
	}
	return -1, []string{}
}

type DocumentFragment struct {
	_children []DocumentChild
}

func NewDocumentFragment() *DocumentFragment {
	return &DocumentFragment{
		_children: make([]DocumentChild, 0, 64),
	}
}

func (df *DocumentFragment) AddParagraph(p *FreeParagraph) {
	df._children = append(df._children, DocumentChild{
		Para: p._paragraph,
	})
}

func (df *DocumentFragment) AddTable(t *FreeTable) {
	df._children = append(df._children, DocumentChild{
		Table: t._table,
	})
}

// InsertAt insert FreeParagrap or FreeTables at a given position.
// if position is < 0 or larger then the document Items array then the item(s) are appended at the end
// return the position to the next item after insertion or -1 if nothing inserted
func (rd *RootDoc) InsertAt(position int, fragment *DocumentFragment) int {
	if len(fragment._children) == 0 {
		return -1
	}
	for i := range fragment._children {
		if fragment._children[i].Para != nil {
			fragment._children[i].Para.root = rd
		}
		if fragment._children[0].Table != nil {
			fragment._children[0].Table.root = rd
		}
	}
	if position < 0 || position >= len(rd.Document.Body.Children) {
		rd.Document.Body.Children = append(rd.Document.Body.Children, fragment._children...)
		return len(rd.Document.Body.Children)
	}
	var start []DocumentChild = make([]DocumentChild, position, len(rd.Document.Body.Children)+len(fragment._children))

	if position > 0 {
		copy(start, rd.Document.Body.Children[:position])
	}
	start = append(start, fragment._children...)
	l := len(start)
	rd.Document.Body.Children = append(start, rd.Document.Body.Children[position:]...)
	return l
}

// replace at position and length with indepent item(s).
// if position is < 0 or larger then the document Items array then the item(s) are appended at the end
// return the position to the next item after insertion or -1 if nothing inserted
func (rd *RootDoc) ReplaceAt(position, length int, fragment *DocumentFragment) int {
	if len(fragment._children) == 0 {
		return -1
	}
	for i := range fragment._children {
		if fragment._children[i].Para != nil {
			fragment._children[i].Para.root = rd
		}
		if fragment._children[0].Table != nil {
			fragment._children[0].Table.root = rd
		}
	}
	if position < 0 || position >= len(rd.Document.Body.Children) {
		rd.Document.Body.Children = append(rd.Document.Body.Children, fragment._children...)
		return len(rd.Document.Body.Children)
	}

	var start []DocumentChild = make([]DocumentChild, position, len(rd.Document.Body.Children)+len(fragment._children))

	if position > 0 {
		copy(start, rd.Document.Body.Children[:position])
	}
	start = append(start, fragment._children...)
	l := len(start)

	if position+length < len(rd.Document.Body.Children) {
		rd.Document.Body.Children = append(start, rd.Document.Body.Children[(position+length):]...)
	} else {
		rd.Document.Body.Children = start
	}
	return l
}
