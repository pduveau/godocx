package ctypes

import (
	"encoding/xml"
	"regexp"

	"github.com/pduveau/godocx/wml/stypes"
)

type Paragraph struct {
	// Attributes
	RsidRPr      *stypes.LongHexNum // Revision Identifier for Paragraph Glyph Formatting
	RsidR        *stypes.LongHexNum // Revision Identifier for Paragraph
	RsidDel      *stypes.LongHexNum // Revision Identifier for Paragraph Deletion
	RsidP        *stypes.LongHexNum // Revision Identifier for Paragraph Properties
	RsidRDefault *stypes.LongHexNum // Default Revision Identifier for Runs

	// 1. Paragraph Properties
	Property *ParagraphProp

	// 2. Choices (Slice of Child elements)
	Children []ParagraphChild
}

type ParagraphChild struct {
	Link *Hyperlink // w:hyperlink
	Run  *Run       // i.e w:r
}

type Hyperlink struct {
	XMLName  xml.Name `xml:"http://schemas.openxmlformats.org/wordprocessingml/2006/main hyperlink,omitempty"`
	ID       string   `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
	Run      *Run
	Children []ParagraphChild
}

func (p Paragraph) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	start.Name.Local = "w:p"

	if p.RsidRPr != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:rsidRPr"}, Value: string(*p.RsidRPr)})
	}

	if p.RsidR != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:rsidR"}, Value: string(*p.RsidR)})
	}
	if p.RsidDel != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:rsidDel"}, Value: string(*p.RsidDel)})
	}
	if p.RsidP != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:rsidP"}, Value: string(*p.RsidP)})
	}
	if p.RsidRDefault != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:rsidRDefault"}, Value: string(*p.RsidRDefault)})
	}

	if err = e.EncodeToken(start); err != nil {
		return err
	}

	if p.Property != nil {
		if err = p.Property.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:r"},
		}); err != nil {
			return err
		}
	}

	for _, cElem := range p.Children {
		if cElem.Run != nil {
			if err = cElem.Run.MarshalXML(e, xml.StartElement{
				Name: xml.Name{Local: "w:r"},
			}); err != nil {
				return err
			}
		}

		if cElem.Link != nil {
			if err = e.EncodeElement(cElem.Link, xml.StartElement{
				Name: xml.Name{Local: "w:hyperlink"},
			}); err != nil {
				return err
			}
		}
	}

	// Closing </w:p> element
	return e.EncodeToken(start.End())
}

func (p *Paragraph) UnmarshalXML(d *xml.Decoder, start xml.StartElement) (err error) {
	p.Property = &ParagraphProp{}

	// Decode attributes
	for _, attr := range start.Attr {
		switch attr.Name.Local {
		case "rsidRPr":
			a, _ := stypes.LongHexNumFromStr(attr.Value)
			p.RsidRPr = &a
		case "rsidR":
			a, _ := stypes.LongHexNumFromStr(attr.Value)
			p.RsidR = &a
		case "rsidDel":
			a, _ := stypes.LongHexNumFromStr(attr.Value)
			p.RsidDel = &a
		case "rsidP":
			a, _ := stypes.LongHexNumFromStr(attr.Value)
			p.RsidP = &a
		case "rsidRDefault":
			a, _ := stypes.LongHexNumFromStr(attr.Value)
			p.RsidRDefault = &a
		}
	}

loop:
	for {
		currentToken, err := d.Token()
		if err != nil {
			return err
		}

		switch elem := currentToken.(type) {
		case xml.StartElement:
			switch elem.Name.Local {
			case "r":
				r := NewRun()
				if err = d.DecodeElement(r, &elem); err != nil {
					return err
				}

				p.Children = append(p.Children, ParagraphChild{Run: r})
			case "pPr":
				if err = d.DecodeElement(p.Property, &elem); err != nil {
					return err
				}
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

func (p *Paragraph) addText(text string) *Run {
	t := TextFromString(text)

	runChildren := []RunChild{}
	runChildren = append(runChildren, RunChild{
		Text: t,
	})
	run := &Run{
		Children: runChildren,
	}

	p.Children = append(p.Children, ParagraphChild{Run: run})

	return run
}

func AddParagraph(text string) *Paragraph {
	p := Paragraph{
		Property: &ParagraphProp{},
	}
	p.addText(text)
	return &p
}

func (p *Paragraph) getText() string {
	s := ""
	for _, v := range p.Children {
		s += v.Run.getText()
	}
	return s
}

func (p *Paragraph) Match(re *regexp.Regexp) (bool, []string) {
	s := p.getText()

	if re.MatchString(s) {
		return true, re.FindStringSubmatch(s)
	}
	return false, []string{s}
}

func (p *Paragraph) SetLangCheck(check ...any) *Paragraph {
	p.Property.SetLangCheck(check)

	for _, child := range p.Children {
		if child.Run != nil {
			if child.Run.Property == nil {
				child.Run.Property = &RunProperty{}
			}
			child.Run.Property.NoGrammar = p.Property.RunProperty.NoGrammar
			child.Run.Property.Lang = p.Property.RunProperty.Lang
		}
	}
	return p
}
