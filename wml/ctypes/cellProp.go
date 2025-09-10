package ctypes

import (
	"encoding/xml"
	"fmt"
	"strconv"

	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/stypes"
)

type CellProperty struct {

	// Sequnce:

	// 1. Table Cell Conditional Formatting
	ConfStyle *ConfStyle `xml:"cnfStyle,omitempty"`

	// 2. Preferred Table Cell Width
	Width *TableWidth `xml:"tcW,omitempty"`

	// 3.Grid Columns Spanned by Current Table Cell
	GridSpan *DecimalNum `xml:"gridSpan,omitempty"`

	// 4.Horizontally Merged Cell
	HMerge *GenOptStrVal[stypes.MergeCell] `xml:"hMerge,omitempty"`

	// 5.Vertically Merged Cell
	VMerge *GenOptStrVal[stypes.MergeCell] `xml:"vMerge,omitempty"`

	// 6.Table Cell Borders
	Borders *CellBorders `xml:"tcBorders,omitempty"`

	//7.Table Cell Shading
	Shading *Shading `xml:"shd,omitempty"`

	//8.Don't Wrap Cell Content
	NoWrap *OnOff `xml:"noWrap,omitempty"`

	//9.Single Table Cell Margins
	Margins *CellMargins `xml:"tcMar,omitempty"`

	//10.Table Cell Text Flow Direction
	TextDirection *GenSingleStrVal[stypes.TextDirection] `xml:"textDirection,omitempty"`

	//11.Fit Text Within Cell
	FitText *OnOff `xml:"tcFitText,omitempty"`

	//12. Table Cell Vertical Alignment
	VAlign *GenSingleStrVal[stypes.VerticalJc] `xml:"vAlign,omitempty"`

	//13.Ignore End Of Cell Marker In Row Height Calculation
	HideMark *OnOff `xml:"hideMark,omitempty"`

	//14. Choice - ZeroOrOne
	// At max only one of these element should exist

	//Table Cell Insertion
	CellInsertion *TrackChange `xml:"cellIns,omitempty"`

	//Table Cell Deletion
	CellDeletion *TrackChange `xml:"cellDel,omitempty"`

	//Vertically Merged/Split Table Cells
	CellMerge *CellMerge `xml:"cellMerge,omitempty"`

	//15.Revision Information for Table Cell Properties
	PrChange *TCPrChange `xml:"tcPrChange,omitempty"`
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
	if t.ConfStyle != nil {
		if err = t.ConfStyle.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cnfStyle"},
		}); err != nil {
			return fmt.Errorf("marshaling cnfstyle failed in table cell property: %w", err)
		}
	}

	//2. Preferred Table Cell Width
	if t.Width != nil {
		if err = t.Width.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcW"}}); err != nil {
			return err
		}
	}

	//3. Grid Columns Spanned by Current Table Cell
	if t.GridSpan != nil {
		if err = t.GridSpan.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:gridSpan"}}); err != nil {
			return err
		}
	}

	//4. Horizontally Merged Cell
	if t.HMerge != nil {
		if err = t.HMerge.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:hMerge"}}); err != nil {
			return err
		}
	}

	//5. Vertically Merged Cell
	if t.VMerge != nil {
		if err = t.VMerge.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:vMerge"}}); err != nil {
			return err
		}
	}

	//6.Table Cell Borders
	if t.Borders != nil {
		if err = t.Borders.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcBorders"}}); err != nil {
			return err
		}
	}

	//7.Table Cell Shading
	if t.Shading != nil {
		if err = t.Shading.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:shd"}}); err != nil {
			return err
		}
	}

	//8.Don't Wrap Cell Content
	if t.NoWrap != nil {
		if err = t.NoWrap.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:noWrap"}}); err != nil {
			return err
		}
	}

	//9.Single Table Cell Margins
	if t.Margins != nil {
		if err = t.Margins.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcMar"}}); err != nil {
			return err
		}
	}

	//10.Table Cell Text Flow Direction
	if t.TextDirection != nil {
		if err = t.TextDirection.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:textDirection"}}); err != nil {
			return err
		}
	}

	//11.Table Cell Text Flow Direction
	if t.FitText != nil {
		if err = t.FitText.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcFitText"}}); err != nil {
			return err
		}
	}

	//12.Table Cell Vertical Alignment
	if t.VAlign != nil {
		if err = t.VAlign.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:vAlign"}}); err != nil {
			return err
		}
	}

	//13.Ignore End Of Cell Marker In Row Height Calculation
	if t.HideMark != nil {
		if err = t.HideMark.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:hideMark"}}); err != nil {
			return err
		}
	}

	//14. Choice: Cell Markup Elements
	if t.CellInsertion != nil {
		if err = t.CellInsertion.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cellIns"},
		}); err != nil {
			return err
		}
	}

	if t.CellDeletion != nil {
		if err = t.CellDeletion.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cellDel"},
		}); err != nil {
			return err
		}
	}

	if t.CellMerge != nil {
		if err = t.CellMerge.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cellMerge"},
		}); err != nil {
			return err
		}
	}

	//15. Revision Information for Table Cell Properties
	if t.PrChange != nil {
		if err = t.PrChange.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

func (t CellProperty) NoMarshaliing() bool {

	if t.ConfStyle != nil || t.Width != nil || t.GridSpan != nil || t.HMerge != nil || t.VMerge != nil || t.Borders != nil || t.Shading != nil || t.NoWrap != nil ||
		t.Margins != nil || t.TextDirection != nil || t.FitText != nil || t.VAlign != nil || t.HideMark != nil || t.CellInsertion != nil || t.CellDeletion != nil ||
		t.CellMerge != nil || t.PrChange != nil {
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

func (c *CellProperty) SetShading(shading *Shading) *CellProperty {
	c.Shading = shading
	return c
}

func (c *CellProperty) SetVAling(value stypes.VerticalJc) *CellProperty {
	c.VAlign = NewGenSingleStrVal(value)
	return c
}

// Borders set the Borders
//
// Parameters:
// - which: defines the list of borders to set
// - style: border style
// - color: border color; @see github.com/pduveau/godocx/wml/color
// - space: the gap between the border and the cell content
// - size:  border size
// Returns:
// - the CellProperty
func (c *CellProperty) SetBorders(which constants.BORDER, border stypes.BorderStyle, color, space string, size int) *CellProperty {
	g := c.Borders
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

func (c *CellProperty) SetCellMargin(which constants.MARGIN, width int, widthType stypes.TableWidth) *CellProperty {
	g := c.Margins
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
