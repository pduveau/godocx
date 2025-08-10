package ctypes

import (
	"encoding/xml"
	"strconv"
)

// TableLayout represents the layout of a table in a document.
type TableLook struct {
	Val      string `xml:"val,attr"`
	FirstRow int    `xml:"firstRow,attr"`
	LastRow  int    `xml:"lastRow,attr"`
	FirstCol int    `xml:"firstColumn,attr"`
	LastCol  int    `xml:"lastColumn,attr"`
	NoHBand  int    `xml:"noHBand,attr"`
	NoVBand  int    `xml:"noVBand,attr"`
}

func DefaultTableLook() *TableLook {
	return &TableLook{
		Val:     "0600",
		NoHBand: 1,
		NoVBand: 1,
	}
}

// MarshalXML implements the xml.Marshaler interface for TableLayout.
func (t TableLook) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:tblLook"
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:val"}, Value: t.Val})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstRow"}, Value: strconv.Itoa(t.FirstRow)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:lastRow"}, Value: strconv.Itoa(t.LastRow)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstColumn"}, Value: strconv.Itoa(t.FirstCol)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:lastColumn"}, Value: strconv.Itoa(t.LastRow)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:noHBand"}, Value: strconv.Itoa(t.NoHBand)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:noVBand"}, Value: strconv.Itoa(t.NoVBand)})
	return e.EncodeElement("", start)
}
