package ctypes

import (
	"encoding/xml"
	"strconv"

	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/stypes"
)

// This element specifies the set of table-wide properties applied to the current table. These properties affect the appearance of all rows and cells within the parent table, but may be overridden by individual table-level exception, row, and cell level properties as defined by each TableProp.
type TableProp struct {

	// 1. Referenced Table Style
	// TableStyle represents the style of a table in a document.
	// This is applicable when creating a new document. When using this style in a new document, you need to ensure
	// that the specified style ID exists in your document's style base or is manually created through the library.
	//
	// Some examples of predefined style IDs that can be used for table styles:
	//
	//   - "LightShading"
	//   - "LightShading-Accent1"
	//   - "LightShading-Accent2"
	//   - "LightShading-Accent3"
	//   - "LightShading-Accent4"
	//   - "LightShading-Accent5"
	//   - "LightShading-Accent6"
	//   - "LightList"
	//   - "LightList-Accent1"..."LightList-Accent6"
	//   - "LightGrid"
	//   - "LightGrid-Accent1"..."LightGrid-Accent6"
	//   - "MediumShading"
	//   - "MediumShading-Accent1"..."MediumShading-Accent6"
	//   - "MediumShading2"
	//   - "MediumShading2-Accent1"..."MediumShading2-Accent6"
	//   - "MediumList1"
	//   - "MediumList1-Accent1"..."MediumList1-Accent6"
	//   - "MediumList2"
	//   - "MediumList2-Accent1"..."MediumList2-Accent6"
	//   - "TableGrid"
	//   - "MediumGrid1"
	//   - "MediumGrid1-Accent1"..."MediumGrid1-Accent6"
	//   - "MediumGrid2"
	//   - "MediumGrid2-Accent1"..."MediumGrid2-Accent6"
	//   - "MediumGrid3"
	//   - "MediumGrid3-Accent1"..."MediumGrid3-Accent6"
	//   - "DarkList"
	//   - "DarkList-Accent1"..."DarkList-Accent6"
	//   - "ColorfulShading"
	//   - "ColorfulShading-Accent1"..."ColorfulShading-Accent6"
	//   - "ColorfulList"
	//   - "ColorfulList-Accent1"..."ColorfulList-Accent6"
	//   - "ColorfulGrid"
	//   - "ColorfulGrid-Accent1"..."ColorfulGrid-Accent6"
	Style *CTString `xml:"tblStyle,omitempty"`

	// 2. Floating Table Positioning
	FloatPos *FloatPos `xml:"tblpPr,omitempty"`

	// 3.Floating Table Allows Other Tables to Overlap
	Overlap *GenSingleStrVal[stypes.TblOverlap] `xml:"tblOverlap,omitempty"`

	// 4. Visually Right to Left Table
	BidiVisual *OnOff `xml:"bidiVisual,omitempty"`

	// 5. Number of Rows in Row Band
	RowCountInRowBand *DecimalNum `xml:"tblStyleRowBandSize,omitempty"`

	// 6. Number of Columns in Column Band
	RowCountInColBand *DecimalNum `xml:"tblStyleColBandSize,omitempty"`

	// 7. Preferred Table Width
	Width *TableWidth `xml:"tblW,omitempty"`

	// 8.Table Alignment
	Justification *GenSingleStrVal[stypes.Justification] `xml:"jc,omitempty"`

	// 9.Table Cell Spacing Default
	CellSpacing *TableWidth `xml:"blCellSpacing,omitempty"`

	// 10. Table Indent from Leading Margin
	Indent *TableWidth `xml:"tblInd,omitempty"`

	// 11. Table Indent from Leading Margin
	Borders *TableBorders `xml:"tblBorders,omitempty"`

	// 12. Table Shading
	Shading *Shading `xml:"shd,omitempty"`

	// 13. Table Layout
	Layout *TableLayout `xml:"tblLayout,omitempty"`

	// 14. Table Cell Margin Defaults
	CellMargin *CellMargins `xml:"tblCellMar,omitempty"`

	// 15. Table Style Conditional Formatting Settings
	Look *TableLook `xml:"tblLook,omitempty"`

	//16. Revision Information for Table Properties
	PrChange *TblPrChange `xml:"tblPrChange,omitempty"`
}

func DefaultTableProp() *TableProp {
	return &TableProp{}
}

func (t TableProp) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	start.Name.Local = "w:tblPr"

	err = e.EncodeToken(start)
	if err != nil {
		return err
	}

	// 1. tblStyle
	if t.Style != nil {
		if err = t.Style.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblStyle"},
		}); err != nil {
			return err
		}
	}

	// 2. tblpPr
	if t.FloatPos != nil {
		if err = t.FloatPos.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblpPr"},
		}); err != nil {
			return err
		}
	}

	// 3. tblOverlap
	if t.Overlap != nil {
		if err = t.Overlap.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblOverlap"},
		}); err != nil {
			return err
		}
	}

	// 4. tblOverlap
	if t.BidiVisual != nil {
		if err = t.BidiVisual.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:bidiVisual"},
		}); err != nil {
			return err
		}
	}

	// 5. tblStyleRowBandSize
	if t.RowCountInRowBand != nil {
		if err = t.RowCountInRowBand.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblStyleRowBandSize"},
		}); err != nil {
			return err
		}
	}

	// 6. tblStyleColBandSize
	if t.RowCountInColBand != nil {
		if err = t.RowCountInColBand.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblStyleColBandSize"},
		}); err != nil {
			return err
		}
	}

	// 7. tblStyleColBandSize
	if t.Width != nil {
		if err = t.Width.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblW"},
		}); err != nil {
			return err
		}
	}

	// 8. jc
	if t.Justification != nil {
		if err = t.Justification.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:jc"},
		}); err != nil {
			return err
		}
	}

	// 9. blCellSpacing
	if t.CellSpacing != nil {
		if err = t.CellSpacing.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:blCellSpacing"},
		}); err != nil {
			return err
		}
	}

	// 10. tblInd
	if t.Indent != nil {
		if err = t.Indent.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblInd"},
		}); err != nil {
			return err
		}
	}

	// 11. tblBorders
	if t.Borders != nil {
		if err = t.Borders.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblBorders"},
		}); err != nil {
			return err
		}
	}

	// 12. shd
	if t.Shading != nil {
		if err = t.Shading.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:shd"},
		}); err != nil {
			return err
		}
	}

	// 13. tblLayout
	if t.Layout != nil {
		if err = t.Layout.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblLayout"},
		}); err != nil {
			return err
		}
	}

	// 14. CellMargin
	if t.CellMargin != nil {
		if err = t.CellMargin.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblCellMar"},
		}); err != nil {
			return err
		}
	}

	// 15. TableLook
	if t.Look != nil {
		if err = t.Look.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblLook"},
		}); err != nil {
			return err
		}
	}

	// 16. tblPrChange
	if t.PrChange != nil {
		if err = t.PrChange.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblPrChange"},
		}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

type TblPrChange struct {
	ID     int       `xml:"id,attr"`
	Author string    `xml:"author,attr"`
	Date   *string   `xml:"date,attr,omitempty"`
	Prop   TableProp `xml:"tblPr"`
}

func (t TblPrChange) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:tblPrChange"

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

func (c *TableProp) SetStyle(id string) *TableProp {
	c.Style = NewCTString(id)
	return c
}

// 2. Floating Table Positioning
func (c *TableProp) SetFloatPos(floatpos *FloatPos) *TableProp {
	c.FloatPos = floatpos
	return c
}

// 3.Floating Table Allows Other Tables to Overlap
func (c *TableProp) SetOverlap(value string) *TableProp {
	v, err := stypes.TblOverlapFromStr(value)
	if err == nil {
		c.Overlap = NewGenSingleStrVal(v)
	}
	return c
}

// 4. Visually Right to Left Table
func (c *TableProp) SetBidiVisual(value ...bool) *TableProp {
	if len(value) == 0 || value[0] {
		c.BidiVisual = &OnOff{}
	} else {
		c.BidiVisual = nil
	}
	return c
}

// 5. Number of Rows in Row Band
func (c *TableProp) SetRowCountInRowBand(n int) *TableProp {
	if n > 0 {
		c.RowCountInRowBand = NewDecimalNum(n)
	} else {
		c.RowCountInRowBand = nil
	}
	return c
}

// 6. Number of Columns in Column Band
func (c *TableProp) SetRowCountInColBand(n int) *TableProp {
	if n > 0 {
		c.RowCountInColBand = NewDecimalNum(n)
	} else {
		c.RowCountInColBand = nil
	}
	return c
}

// 7. Preferred Table Width
func (c *TableProp) SetWidth(width int, widthType stypes.TableWidth) *TableProp {
	if width > 0 {
		c.Width = NewTableWidth(width, widthType)
	} else {
		c.Width = nil
	}
	return c
}

// 8.Table Alignment
func (c *TableProp) SetJustification(jc stypes.Justification) *TableProp {
	c.Justification = NewGenSingleStrVal(jc)
	return c
}

// 9.Table Cell Spacing Default
func (c *TableProp) SetCellSpacing(width int, widthType stypes.TableWidth) *TableProp {
	if width > 0 {
		c.CellSpacing = NewTableWidth(width, widthType)
	} else {
		c.CellSpacing = nil
	}
	return c
}

// 10. Table Indent from Leading Margin
func (c *TableProp) SetIndent(width int, widthType stypes.TableWidth) *TableProp {
	if width > 0 {
		c.Indent = NewTableWidth(width, widthType)
	} else {
		c.Indent = nil
	}
	return c
}

// 11. Table Indent from Leading Margin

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
func (c *TableProp) SetBorders(which constants.BORDER, border stypes.BorderStyle, color, space string, size int) *TableProp {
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
		}
	}
	return c
}

// 12. Table Shading
func (c *TableProp) SetShading(shading *Shading) *TableProp {
	c.Shading = shading
	return c
}

// 13. Table Layout
func (c *TableProp) SetLayout(layout *TableLayout) *TableProp {
	c.Layout = layout
	return c
}

// 14. Table Cell Margin Defaults
func (c *TableProp) SetCellMargin(which constants.MARGIN, width int, widthType stypes.TableWidth) *TableProp {
	g := c.CellMargin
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

// 15. Table Style Conditional Formatting Settings
func (c *TableProp) SetLook(look *TableLook) *TableProp {
	c.Look = look
	return c
}
