package ctypes

import (
	"encoding/xml"
	"strconv"
)

// PageMargin represents the page margins of a Word document.
type Cols struct {
	Space *int `xml:"space,attr,omitempty"`
}

// MarshalXML implements the xml.Marshaler interface for the PageMargin type.
// It encodes the PageMargin to its corresponding XML representation.
func (p Cols) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if p.Space == nil {
		return nil
	}
	start.Name.Local = "w:cols"

	start.Attr = []xml.Attr{{Name: xml.Name{Local: "w:space"}, Value: strconv.Itoa(*p.Space)}}

	return e.EncodeElement("", start)
}
