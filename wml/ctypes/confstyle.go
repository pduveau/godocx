package ctypes

import (
	"encoding/xml"
	"strconv"
)

type ConfStyle struct {
	Val              string `xml:"val,attr"`
	FirstRow         int    `xml:"firstRow,attr"`
	LastRow          int    `xml:"lastRow,attr"`
	FirstCol         int    `xml:"firstColumn,attr"`
	LastCol          int    `xml:"lastColumn,attr"`
	OddVBand         int    `xml:"oddVBand,attr"`
	EvenVBand        int    `xml:"evenVBand,attr"`
	OddHBand         int    `xml:"oddHBand,attr"`
	EvenHBand        int    `xml:"evenHBand,attr"`
	FirstRowFirstCol int    `xml:"firstRowFirstColumn,attr"`
	FirstRowLastCol  int    `xml:"firstRowLastColumn,attr"`
	LastRowFirstCol  int    `xml:"lastRowFirstColumn,attr"`
	LastRowLastCol   int    `xml:"lastRowLastColumn,attr"`
}

func (t *ConfStyle) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	start.Name.Local = "w:cnfStyle"

	err = e.EncodeToken(start)
	if err != nil {
		return err
	}

	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:val"}, Value: t.Val})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstRow"}, Value: strconv.Itoa(t.FirstRow)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:lastRow"}, Value: strconv.Itoa(t.LastRow)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstColumn"}, Value: strconv.Itoa(t.FirstCol)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:lastColumn"}, Value: strconv.Itoa(t.LastCol)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:oddVBand"}, Value: strconv.Itoa(t.OddVBand)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:evenVBand"}, Value: strconv.Itoa(t.EvenVBand)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:oddHBand"}, Value: strconv.Itoa(t.OddHBand)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:evenHBand"}, Value: strconv.Itoa(t.EvenHBand)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstRowFirstColumn"}, Value: strconv.Itoa(t.FirstRowFirstCol)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstRowLastColumn"}, Value: strconv.Itoa(t.FirstRowLastCol)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:lastRowFirstColumn"}, Value: strconv.Itoa(t.LastRowFirstCol)})
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:lastRowLastColumn"}, Value: strconv.Itoa(t.LastRowLastCol)})

	return e.EncodeElement("", start)
}
