package docx

import (
	"encoding/xml"
	"regexp"

	"github.com/pduveau/godocx/internal"
	"github.com/pduveau/godocx/wml/stypes"
)

var docAttrs = map[string]string{
	"xmlns:w":      "http://schemas.openxmlformats.org/wordprocessingml/2006/main",
	"xmlns:o":      "urn:schemas-microsoft-com:office:office",
	"xmlns:r":      "http://schemas.openxmlformats.org/officeDocument/2006/relationships",
	"xmlns:v":      "urn:schemas-microsoft-com:vml",
	"xmlns:w10":    "urn:schemas-microsoft-com:office:word",
	"xmlns:wp":     "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing",
	"xmlns:wps":    "http://schemas.microsoft.com/office/word/2010/wordprocessingShape",
	"xmlns:wpg":    "http://schemas.microsoft.com/office/word/2010/wordprocessingGroup",
	"xmlns:mc":     "http://schemas.openxmlformats.org/markup-compatibility/2006",
	"xmlns:wp14":   "http://schemas.microsoft.com/office/word/2010/wordprocessingDrawing",
	"xmlns:w14":    "http://schemas.microsoft.com/office/word/2010/wordml",
	"xmlns:w15":    "http://schemas.microsoft.com/office/word/2012/wordml",
	"mc:Ignorable": "w14 wp14 w15",
}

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

	for key, value := range docAttrs {
		attr := xml.Attr{Name: xml.Name{Local: key}, Value: value}
		start.Attr = append(start.Attr, attr)
	}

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
