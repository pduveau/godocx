package ctypes

import (
	"encoding/xml"
	"fmt"
	"strconv"

	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/stypes"
)

type CellProperty struct {

	// Sequence:

	// 1. Table Cell Conditional Formatting
	ConfStyle_v *ConfStyle `xml:"cnfStyle,omitempty"`

	// 2. Preferred Table Cell Width
	Width_v *TableWidth `xml:"tcW,omitempty"`

	// 3.Grid Columns Spanned by Current Table Cell
	GridSpan_v *DecimalNum `xml:"gridSpan,omitempty"`

	// 4.Horizontally Merged Cell
	HMerge_v *GenOptStrVal[stypes.MergeCell] `xml:"hMerge,omitempty"`

	// 5.Vertically Merged Cell
	VMerge_v *GenOptStrVal[stypes.MergeCell] `xml:"vMerge,omitempty"`

	// 6.Table Cell Borders
	Borders_v *CellBorders `xml:"tcBorders,omitempty"`

	//7.Table Cell Shading
	Shading_v *Shading `xml:"shd,omitempty"`

	//8.Don't Wrap Cell Content
	NoWrap_v *OnOff `xml:"noWrap,omitempty"`

	//9.Single Table Cell Margins
	Margins_v *CellMargins `xml:"tcMar,omitempty"`

	//10.Table Cell Text Flow Direction
	TextDirection_v *GenSingleStrVal[stypes.TextDirection] `xml:"textDirection,omitempty"`

	//11.Fit Text Within Cell
	FitText_v *OnOff `xml:"tcFitText,omitempty"`

	//12. Table Cell Vertical Alignment
	VAlign_v *GenSingleStrVal[stypes.VerticalJc] `xml:"vAlign,omitempty"`

	//13.Ignore End Of Cell Marker In Row Height Calculation
	HideMark_v *OnOff `xml:"hideMark,omitempty"`

	//14. Choice - ZeroOrOne
	// At max only one of these element should exist

	//Table Cell Insertion
	CellInsertion_v *TrackChange `xml:"cellIns,omitempty"`

	//Table Cell Deletion
	CellDeletion_v *TrackChange `xml:"cellDel,omitempty"`

	//Vertically Merged/Split Table Cells
	CellMerge_v *CellMerge `xml:"cellMerge,omitempty"`

	//15.Revision Information for Table Cell Properties
	PrChange_v *TCPrChange `xml:"tcPrChange,omitempty"`
}

func (t CellProperty) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	if t.NoMarshaliing() {
		return nil
	}
	start.Name.Local = "w:tcPr"

	err = e.EncodeToken(start)
	if err != nil {
		return err
	}

	//1. Table Cell Conditional Formatting
	if t.ConfStyle_v != nil {
		if err = t.ConfStyle_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cnfStyle"},
		}); err != nil {
			return fmt.Errorf("marshaling cnfstyle failed in table cell property: %w", err)
		}
	}

	//2. Preferred Table Cell Width
	if t.Width_v != nil {
		if err = t.Width_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcW"}}); err != nil {
			return err
		}
	}

	//3. Grid Columns Spanned by Current Table Cell
	if t.GridSpan_v != nil {
		if err = t.GridSpan_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:gridSpan"}}); err != nil {
			return err
		}
	}

	//4. Horizontally Merged Cell
	if t.HMerge_v != nil {
		if err = t.HMerge_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:hMerge"}}); err != nil {
			return err
		}
	}

	//5. Vertically Merged Cell
	if t.VMerge_v != nil {
		if err = t.VMerge_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:vMerge"}}); err != nil {
			return err
		}
	}

	//6.Table Cell Borders
	if t.Borders_v != nil {
		if err = t.Borders_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcBorders"}}); err != nil {
			return err
		}
	}

	//7.Table Cell Shading
	if t.Shading_v != nil {
		if err = t.Shading_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:shd"}}); err != nil {
			return err
		}
	}

	//8.Don't Wrap Cell Content
	if t.NoWrap_v != nil {
		if err = t.NoWrap_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:noWrap"}}); err != nil {
			return err
		}
	}

	//9.Single Table Cell Margins
	if t.Margins_v != nil {
		if err = t.Margins_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcMar"}}); err != nil {
			return err
		}
	}

	//10.Table Cell Text Flow Direction
	if t.TextDirection_v != nil {
		if err = t.TextDirection_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:textDirection"}}); err != nil {
			return err
		}
	}

	//11.Table Cell Text Flow Direction
	if t.FitText_v != nil {
		if err = t.FitText_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcFitText"}}); err != nil {
			return err
		}
	}

	//12.Table Cell Vertical Alignment
	if t.VAlign_v != nil {
		if err = t.VAlign_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:vAlign"}}); err != nil {
			return err
		}
	}

	//13.Ignore End Of Cell Marker In Row Height Calculation
	if t.HideMark_v != nil {
		if err = t.HideMark_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:hideMark"}}); err != nil {
			return err
		}
	}

	//14. Choice: Cell Markup Elements
	if t.CellInsertion_v != nil {
		if err = t.CellInsertion_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cellIns"},
		}); err != nil {
			return err
		}
	}

	if t.CellDeletion_v != nil {
		if err = t.CellDeletion_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cellDel"},
		}); err != nil {
			return err
		}
	}

	if t.CellMerge_v != nil {
		if err = t.CellMerge_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cellMerge"},
		}); err != nil {
			return err
		}
	}

	//15. Revision Information for Table Cell Properties
	if t.PrChange_v != nil {
		if err = t.PrChange_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

func (t CellProperty) NoMarshaliing() bool {

	if t.ConfStyle_v != nil || t.Width_v != nil || t.GridSpan_v != nil || t.HMerge_v != nil || t.VMerge_v != nil || t.Borders_v != nil || t.Shading_v != nil || t.NoWrap_v != nil ||
		t.Margins_v != nil || t.TextDirection_v != nil || t.FitText_v != nil || t.VAlign_v != nil || t.HideMark_v != nil || t.CellInsertion_v != nil || t.CellDeletion_v != nil ||
		t.CellMerge_v != nil || t.PrChange_v != nil {
		return false
	}

	return true
}

type TCPrChange struct {
	ID     int          `xml:"id,attr"`
	Author string       `xml:"author,attr"`
	Date   *string      `xml:"date,attr,omitempty"`
	Prop   CellProperty `xml:"tcPr"`
}

func (t TCPrChange) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:tcPrChange"

	start.Attr = []xml.Attr{
		{Name: xml.Name{Local: "w:id"}, Value: strconv.Itoa(t.ID)},
		{Name: xml.Name{Local: "w:author"}, Value: t.Author},
	}

	if t.Date != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:date"}, Value: *t.Date})
	}

	if err := e.EncodeToken(start); err != nil {
		return err
	}

	if err := t.Prop.MarshalXML(e, xml.StartElement{}); err != nil {
		return err
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

// Shading set the shading of the cell
//
// Parameters:
// - value: defines the shading to set
// Returns:
// - the CellProperty
func (c *CellProperty) Shading(value *Shading) *CellProperty {
	c.Shading_v = value
	return c
}

// VAlign set the vertical alignment of the cell
//
// Parameters:
// - value: defines the vertical alignment to set
// Returns:
// - the CellProperty
func (c *CellProperty) VAlign(value stypes.VerticalJc) *CellProperty {
	c.VAlign_v = NewGenSingleStrVal(value)
	return c
}

// Width set the width of the cell
//
// Parameters:
// - width: value of the width
// - widthType:  widthType
// Returns:
// - the CellProperty
func (c *CellProperty) Width(width int, widthType stypes.TableWidth) *CellProperty {
	c.Width_v = NewTableWidth(width, widthType)
	return c
}

// TextDirection set the text direction in the cell
//
// Parameters:
// - value: text direction
// Returns:
// - the CellProperty
func (c *CellProperty) TextDirection(value stypes.TextDirection) *CellProperty {
	c.TextDirection_v = NewGenSingleStrVal(value)
	return c
}

// Borders set one or more borders of the cell
//
// Parameters:
// - which: defines the list of borders to set
// - style: border style
// - color: border color; @see github.com/pduveau/godocx/wml/color
// - space: the gap between the border and the cell content
// - size:  border size
// Returns:
// - the CellProperty
func (c *CellProperty) Borders(which constants.BORDER, border stypes.BorderStyle, color, space string, size int) *CellProperty {
	g := c.Borders_v
	b := NewBorder(border, color, space, size)
	for _, f := range v_border_list {
		switch which & f {
		case constants.BORDER_TOP:
			g.Top = b
		case constants.BORDER_LEFT:
			g.Left = b
		case constants.BORDER_BOTTOM:
			g.Bottom = b
		case constants.BORDER_RIGHT:
			g.Right = b
		case constants.BORDER_INSIDEH:
			g.InsideH = b
		case constants.BORDER_INSIDEV:
			g.InsideV = b
		case constants.BORDER_TL2BR:
			g.TL2BR = b
		case constants.BORDER_TR2BL:
			g.TR2BL = b
		}
	}
	return c
}

var v_border_list []constants.BORDER = []constants.BORDER{
	constants.BORDER_TOP, constants.BORDER_LEFT, constants.BORDER_BOTTOM, constants.BORDER_RIGHT,
	constants.BORDER_INSIDEH, constants.BORDER_INSIDEV, constants.BORDER_TL2BR, constants.BORDER_TR2BL,
}

// CellMargin set one or more margins of the cell
//
// Parameters:
// - which: defines the list of margins to set
// - width: value of the width
// - widthType:  widthType
// Returns:
// - the CellProperty
func (c *CellProperty) CellMargin(which constants.MARGIN, width int, widthType stypes.TableWidth) *CellProperty {
	g := c.Margins_v
	b := NewTableWidth(width, widthType)
	for _, f := range v_margin_list {
		switch which & f {
		case constants.MARGIN_TOP:
			g.Top = b
		case constants.MARGIN_LEFT:
			g.Left = b
		case constants.MARGIN_BOTTOM:
			g.Bottom = b
		case constants.MARGIN_RIGHT:
			g.Right = b
		}
	}
	return c
}

var v_margin_list []constants.MARGIN = []constants.MARGIN{
	constants.MARGIN_TOP, constants.MARGIN_LEFT, constants.MARGIN_BOTTOM, constants.MARGIN_RIGHT,
}
