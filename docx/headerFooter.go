package docx

import (
	"encoding/xml"
	"fmt"
	"strconv"

	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

var headerFooterAttrs = map[string]string{
	"xmlns:w": "http://schemas.openxmlformats.org/wordprocessingml/2006/main",
	"xmlns:r": "http://schemas.openxmlformats.org/officeDocument/2006/relationships",
}

// Header represents a document header with its content and properties
type HeaderFooter struct {
	xmlname  string
	Root     *RootDoc
	Children []DocumentChild
	//rID      int
	filename string
}

// NewHeader creates a new header instance
func (root *RootDoc) newHeader(filename string) *HeaderFooter {
	return &HeaderFooter{
		xmlname:  "w:hdr",
		Root:     root,
		filename: filename,
	}
}

// NewFooter creates a new footer instance
func (root *RootDoc) newFooter(filename string) *HeaderFooter {
	return &HeaderFooter{
		xmlname:  "w:ftr",
		Root:     root,
		filename: filename,
	}
}

// AddParagraph adds a paragraph to the header/footer
func (h *HeaderFooter) AddParagraph(text string) *Paragraph {
	p := newParagraph(h.Root)
	p.AddText(text)
	h.Children = append(h.Children, DocumentChild{Para: p})
	return p
}

// AddEmptyParagraph adds an empty paragraph to the header/footer
func (h *HeaderFooter) AddEmptyParagraph() *Paragraph {
	p := newParagraph(h.Root)
	h.Children = append(h.Children, DocumentChild{Para: p})
	return p
}

// AddEmptyParagraph adds a table to the header/footer
func (h *HeaderFooter) AddTable() *Table {
	t := NewTable(h.Root)
	h.Children = append(h.Children, DocumentChild{Table: t})
	return t
}

// Update saves the current header content to the document's FileMap
func (h *HeaderFooter) Update() error {
	return h.Root.SaveHeader(h)
}

// MarshalXML implements the xml.Marshaler interface for the Header type
func (h *HeaderFooter) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = h.xmlname

	for key, value := range headerFooterAttrs {
		attr := xml.Attr{Name: xml.Name{Local: key}, Value: value}
		start.Attr = append(start.Attr, attr)
	}

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	for _, child := range h.Children {
		if child.Para != nil {
			if err = child.Para.ct.MarshalXML(e, xml.StartElement{}); err != nil {
				return err
			}
		}
		if child.Table != nil {
			if err = child.Table.ct.MarshalXML(e, xml.StartElement{}); err != nil {
				return err
			}
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

func (dr *HeaderFooter) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	dr.xmlname = "w:" + start.Name.Local
loop:
	for {
		currentToken, err := d.Token()
		if err != nil {
			return err
		}

		switch elem := currentToken.(type) {
		case xml.StartElement:
			switch elem.Name.Local {
			case "p":
				ar := DocumentChild{
					Para: &Paragraph{root: dr.Root},
				}
				if err = d.DecodeElement(ar.Para, &elem); err != nil {
					return err
				}
				dr.Children = append(dr.Children, ar)
			case "tbl":
				ar := DocumentChild{
					Table: &Table{root: dr.Root},
				}
				if err = d.DecodeElement(ar.Table, &elem); err != nil {
					return err
				}
				dr.Children = append(dr.Children, ar)
			default:
				if err = d.Skip(); err != nil {
					return err
				}
			}
		case xml.EndElement:
			break loop
		}
	}

	return nil
}

// AddHeader adds a header to the document
func (rd *RootDoc) AddHeader(hdrType stypes.HdrFtrType) *HeaderFooter {
	// Generate unique filename for header
	headerCount := rd.getHeaderCount() + 1
	filename := fmt.Sprintf("word/header%d.xml", headerCount)

	// Create header instance
	header := rd.newHeader(filename)

	// Add relationship to document
	rID := rd.Document.addRelation(constants.SourceRelationshipHeader, "header"+strconv.Itoa(headerCount)+".xml")

	// Add content type override
	contentType := "application/vnd.openxmlformats-officedocument.wordprocessingml.header+xml"
	rd.ContentType.AddOverride("/"+filename, contentType)

	// Update section properties
	rd.ensureSectionProperties()
	rd.Document.Body.SectPr.HeaderReference = append(rd.Document.Body.SectPr.HeaderReference, ctypes.HeaderReference{
		Type: hdrType,
		ID:   rID,
	})

	// Store header for automatic serialization
	rd.HeadersFooters = append(rd.HeadersFooters, header)

	return header
}

// AddFooter adds a footer to the document
func (rd *RootDoc) AddFooter(ftrType stypes.HdrFtrType) *HeaderFooter {
	// Generate unique filename for footer
	footerCount := rd.getFooterCount() + 1
	filename := fmt.Sprintf("word/footer%d.xml", footerCount)

	// Create footer instance
	footer := rd.newFooter(filename)

	// Add relationship to document
	rID := rd.Document.addRelation(constants.SourceRelationshipFooter, "footer"+strconv.Itoa(footerCount)+".xml")

	// Add content type override
	contentType := "application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"
	rd.ContentType.AddOverride("/"+filename, contentType)

	// Update section properties
	rd.ensureSectionProperties()
	rd.Document.Body.SectPr.FooterReference = append(rd.Document.Body.SectPr.FooterReference, ctypes.FooterReference{
		Type: ftrType,
		ID:   rID,
	})

	// Store footer for automatic serialization
	rd.HeadersFooters = append(rd.HeadersFooters, footer)

	return footer
}

// getHeaderCount returns the current number of headers in the document
func (rd *RootDoc) getHeaderCount() int {
	count := 0
	rd.FileMap.Range(func(key, value interface{}) bool {
		keyStr, ok := key.(string)
		if ok && len(keyStr) > 11 && keyStr[:11] == "word/header" {
			count++
		}
		return true
	})
	return count
}

// getFooterCount returns the current number of footers in the document
func (rd *RootDoc) getFooterCount() int {
	count := 0
	rd.FileMap.Range(func(key, value interface{}) bool {
		keyStr, ok := key.(string)
		if ok && len(keyStr) > 11 && keyStr[:11] == "word/footer" {
			count++
		}
		return true
	})
	return count
}

// ensureSectionProperties ensures the document has section properties
func (rd *RootDoc) ensureSectionProperties() {
	if rd.Document.Body.SectPr == nil {
		rd.Document.Body.SectPr = ctypes.NewSectionProper()
	}
}

// SaveHeader saves the header XML to the document's FileMap
func (rd *RootDoc) SaveHeader(headerfooter *HeaderFooter) error {
	xmlData, err := xml.Marshal(headerfooter)
	if err != nil {
		return err
	}

	// Add XML header
	fullXML := append(constants.XMLHeader, xmlData...)
	rd.FileMap.Store(headerfooter.filename, fullXML)

	return nil
}
