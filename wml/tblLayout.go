package wml

import (
	"encoding/xml"
)

// TableLayoutStruct represents the layout of a table in a document.
type TableLayoutStruct struct {
	LayoutType *TableLayoutType `xml:"type,attr,omitempty"`
}

func DefaultTableLayoutStruct() *TableLayoutStruct {
	return &TableLayoutStruct{}
}

// NewTableLayoutStruct creates a new TableLayoutStruct instance.
func NewTableLayoutStruct(t TableLayoutType) *TableLayoutStruct {
	return &TableLayoutStruct{LayoutType: &t}
}

// MarshalXML implements the xml.Marshaler interface for TableLayoutStruct.
func (t TableLayoutStruct) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:tblLayout"
	if t.LayoutType != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:type"}, Value: string(*t.LayoutType)})
	}
	return e.EncodeElement("", start)
}
