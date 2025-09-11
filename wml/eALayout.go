package wml

import (
	"encoding/xml"
	"strconv"
)

// East Asian Typography Settings
type EALayout struct {
	ID           *int             `xml:"id,attr,omitempty"`
	Combine      *OnOffAttr       `xml:"combine,attr,omitempty"`
	CombineBrkts *CombineBrackets `xml:"combineBrackets,attr,omitempty"`
	Vert         *OnOffAttr       `xml:"vert,attr,omitempty"`
	VertCompress *OnOffAttr       `xml:"vertCompress,attr,omitempty"`
}

func (ea EALayout) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:eastAsianLayout"

	if ea.ID != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:id"}, Value: strconv.Itoa(*ea.ID)})
	}
	if ea.Combine != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:combine"}, Value: string(*ea.Combine)})
	}
	if ea.CombineBrkts != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:combineBrackets"}, Value: string(*ea.CombineBrkts)})
	}
	if ea.Vert != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:vert"}, Value: string(*ea.Vert)})
	}
	if ea.VertCompress != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:vertCompress"}, Value: string(*ea.VertCompress)})
	}

	return e.EncodeElement("", start)
}
