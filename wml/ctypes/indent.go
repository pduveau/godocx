package ctypes

import (
	"encoding/xml"
	"strconv"
)

// Indent represents the Paragraph Indentation structure.
type Indent struct {
	Left_v           *int    `xml:"left,attr,omitempty"`           // Left Indentation
	LeftChars_v      *int    `xml:"leftChars,attr,omitempty"`      // Left Indentation in Character Units
	Right_v          *int    `xml:"right,attr,omitempty"`          // Right Indentation
	RightChars_v     *int    `xml:"rightChars,attr,omitempty"`     // Right Indentation in Character Units
	Hanging_v        *uint64 `xml:"hanging,attr,omitempty"`        // Indentation Removed from First Line
	HangingChars_v   *int    `xml:"hangingChars,attr,omitempty"`   // Indentation Removed From First Line in Character Units
	FirstLine_v      *uint64 `xml:"firstLine,attr,omitempty"`      // Additional First Line Indentation
	FirstLineChars_v *int    `xml:"firstLineChars,attr,omitempty"` // Additional First Line Indentation in Character Units
}

// MarshalXML implements the xml.Marshaler interface for Indent.
func (i Indent) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if i.NoMarshalling() {
		return nil
	}

	start.Name.Local = "w:ind"
	start.Attr = []xml.Attr{}

	if i.Left_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:left"}, Value: strconv.Itoa(*i.Left_v)})
	}

	if i.LeftChars_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:leftChars"}, Value: strconv.Itoa(*i.LeftChars_v)})
	}

	if i.Right_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:right"}, Value: strconv.Itoa(*i.Right_v)})
	}

	if i.RightChars_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:rightChars"}, Value: strconv.Itoa(*i.RightChars_v)})
	}

	if i.Hanging_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:hanging"}, Value: strconv.FormatUint(*i.Hanging_v, 10)})
	}

	if i.HangingChars_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:hangingChars"}, Value: strconv.Itoa(*i.HangingChars_v)})
	}

	if i.FirstLine_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstLine"}, Value: strconv.FormatUint(*i.FirstLine_v, 10)})
	}

	if i.FirstLineChars_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:firstLineChars"}, Value: strconv.Itoa(*i.FirstLineChars_v)})
	}

	return e.EncodeElement("", start)
}

// NoMarshalXML marshals RunProperty to XML.
func (i Indent) NoMarshalling() bool {

	if i.Left_v != nil || i.LeftChars_v != nil || i.Right_v != nil || i.RightChars_v != nil || i.Hanging_v != nil || i.HangingChars_v != nil ||
		i.FirstLine_v != nil || i.FirstLineChars_v != nil {
		return false
	}

	return true
}

func NewIndent() *Indent {
	return &Indent{}
}

// Set left
func (i *Indent) Left(value int) *Indent {
	i.Left_v = &value
	return i
}

// Set left in chars unit
func (i *Indent) LeftChars(value int) *Indent {
	i.LeftChars_v = &value
	return i
}

// Set right
func (i *Indent) Right(value int) *Indent {
	i.Right_v = &value
	return i
}

// Set right in chars unit
func (i *Indent) RightChars(value int) *Indent {
	i.RightChars_v = &value
	return i
}

// Set hanging
func (i *Indent) Hanging(value uint64) *Indent {
	i.Hanging_v = &value
	return i
}

// Set hanging in chars unit
func (i *Indent) HangingChars(value int) *Indent {
	i.HangingChars_v = &value
	return i
}

// Set first line
func (i *Indent) FirstLine(value uint64) *Indent {
	i.FirstLine_v = &value
	return i
}

// Set first line in chars unit
func (i *Indent) FirstLineChars(value int) *Indent {
	i.FirstLineChars_v = &value
	return i
}
