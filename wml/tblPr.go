package wml

import (
	"encoding/xml"
	"strconv"

	"github.com/pduveau/godocx/common/constants"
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
	Style_v *CTString `xml:"tblStyle,omitempty"`

	// 2. Floating Table Positioning
	FloatPos_v *FloatPos `xml:"tblpPr,omitempty"`

	// 3.Floating Table Allows Other Tables to Overlap
	Overlap_v *GenSingleStrVal[TblOverlap] `xml:"tblOverlap,omitempty"`

	// 4. Visually Right to Left Table
	BidiVisual_v *OnOff `xml:"bidiVisual,omitempty"`

	// 5. Number of Rows in Row Band
	RowCountInRowBand_v *DecimalNum `xml:"tblStyleRowBandSize,omitempty"`

	// 6. Number of Columns in Column Band
	RowCountInColBand_v *DecimalNum `xml:"tblStyleColBandSize,omitempty"`

	// 7. Preferred Table Width
	Width_v *TableWidth `xml:"tblW,omitempty"`

	// 8.Table Alignment
	Justification_v *GenSingleStrVal[Justification] `xml:"jc,omitempty"`

	// 9.Table Cell Spacing Default
	CellSpacing_v *TableWidth `xml:"blCellSpacing,omitempty"`

	// 10. Table Indent from Leading Margin
	Indent_v *TableWidth `xml:"tblInd,omitempty"`

	// 11. Table Indent from Leading Margin
	Borders_v *TableBorders `xml:"tblBorders,omitempty"`

	// 12. Table ShadingStruct
	Shading_v *ShadingStruct `xml:"shd,omitempty"`

	// 13. Table Layout
	Layout_v *TableLayoutStruct `xml:"tblLayout,omitempty"`

	// 14. Table Cell Margin Defaults
	CellMargin_v *CellMargins `xml:"tblCellMar,omitempty"`

	// 15. Table Style Conditional Formatting Settings
	Look_v *TableLook `xml:"tblLook,omitempty"`

	//16. Revision Information for Table Properties
	PrChange_v *TblPrChange `xml:"tblPrChange,omitempty"`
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
	if t.Style_v != nil {
		if err = t.Style_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblStyle"},
		}); err != nil {
			return err
		}
	}

	// 2. tblpPr
	if t.FloatPos_v != nil {
		if err = t.FloatPos_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblpPr"},
		}); err != nil {
			return err
		}
	}

	// 3. tblOverlap
	if t.Overlap_v != nil {
		if err = t.Overlap_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblOverlap"},
		}); err != nil {
			return err
		}
	}

	// 4. tblOverlap
	if t.BidiVisual_v != nil {
		if err = t.BidiVisual_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:bidiVisual"},
		}); err != nil {
			return err
		}
	}

	// 5. tblStyleRowBandSize
	if t.RowCountInRowBand_v != nil {
		if err = t.RowCountInRowBand_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblStyleRowBandSize"},
		}); err != nil {
			return err
		}
	}

	// 6. tblStyleColBandSize
	if t.RowCountInColBand_v != nil {
		if err = t.RowCountInColBand_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblStyleColBandSize"},
		}); err != nil {
			return err
		}
	}

	// 7. Width
	if t.Width_v != nil {
		if err = t.Width_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblW"},
		}); err != nil {
			return err
		}
	}

	// 8. jc
	if t.Justification_v != nil {
		if err = t.Justification_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:jc"},
		}); err != nil {
			return err
		}
	}

	// 9. blCellSpacing
	if t.CellSpacing_v != nil {
		if err = t.CellSpacing_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:blCellSpacing"},
		}); err != nil {
			return err
		}
	}

	// 10. tblInd
	if t.Indent_v != nil {
		if err = t.Indent_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblInd"},
		}); err != nil {
			return err
		}
	}

	// 11. tblBorders
	if t.Borders_v != nil {
		if err = t.Borders_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblBorders"},
		}); err != nil {
			return err
		}
	}

	// 12. shd
	if t.Shading_v != nil {
		if err = t.Shading_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:shd"},
		}); err != nil {
			return err
		}
	}

	// 13. tblLayout
	if t.Layout_v != nil {
		if err = t.Layout_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblLayout"},
		}); err != nil {
			return err
		}
	}

	// 14. CellMargin
	if t.CellMargin_v != nil {
		if err = t.CellMargin_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblCellMar"},
		}); err != nil {
			return err
		}
	}

	// 15. TableLook
	if t.Look_v != nil {
		if err = t.Look_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:tblLook"},
		}); err != nil {
			return err
		}
	}

	// 16. tblPrChange
	if t.PrChange_v != nil {
		if err = t.PrChange_v.MarshalXML(e, xml.StartElement{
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

// Style set the style of the table
//
// Parameters:
// - id: style id
// Returns:
// - the TableProperty
func (c *TableProp) Style(id string) *TableProp {
	c.Style_v = NewCTString(id)
	return c
}

// FloatPos set the Floating Table Positioning
//
// Parameters:
// - value: Floating Table Position
// Returns:
// - the TableProperty
func (c *TableProp) FloatPos(value *FloatPos) *TableProp {
	c.FloatPos_v = value
	return c
}

// Overlap set the table overlap
//
// Parameters:
// - value: overlap
// Returns:
// - the TableProperty
func (c *TableProp) Overlap(value string) *TableProp {
	v, err := TblOverlapFromStr(value)
	if err == nil {
		c.Overlap_v = NewGenSingleStrVal(v)
	}
	return c
}

// BidiVisual set/unset Visual bidirectional
//
// Parameters:
// - value: true/empty to activate or false otherwise
// Returns:
// - the TableProperty
func (c *TableProp) BidiVisual(value ...bool) *TableProp {
	if len(value) == 0 || value[0] {
		c.BidiVisual_v = &OnOff{}
	} else {
		c.BidiVisual_v = nil
	}
	return c
}

// RowCountInColBand set the number of rows of the band (for table styles)
//
// Parameters:
// - n: number of rows
// Returns:
// - the TableProperty
func (c *TableProp) RowCountInRowBand(n int) *TableProp {
	if n > 0 {
		c.RowCountInRowBand_v = NewDecimalNum(n)
	} else {
		c.RowCountInRowBand_v = nil
	}
	return c
}

// RowCountInColBand set the number of columns of the band (for table styles)
//
// Parameters:
// - n: number of columns
// Returns:
// - the TableProperty
func (c *TableProp) RowCountInColBand(n int) *TableProp {
	if n > 0 {
		c.RowCountInColBand_v = NewDecimalNum(n)
	} else {
		c.RowCountInColBand_v = nil
	}
	return c
}

// Width set the width of the table
//
// Parameters:
// - width: value of the width
// - widthType:  widthType
// Returns:
// - the TableProperty
func (c *TableProp) Width(width int, widthType TableWidthType) *TableProp {
	if width > 0 {
		c.Width_v = NewTableWidth(width, widthType)
	} else {
		c.Width_v = nil
	}
	return c
}

// Justification set the alignment of the table
//
// Parameters:
// - value: the alignement
// Returns:
// - the TableProperty
func (c *TableProp) Justification(value Justification) *TableProp {
	c.Justification_v = NewGenSingleStrVal(value)
	return c
}

// CellSpacing set the spacing of the cell
//
// Parameters:
// - width: value of the spacing
// - widthType:  width type
// Returns:
// - the TableProperty
func (c *TableProp) CellSpacing(width int, widthType TableWidthType) *TableProp {
	if width > 0 {
		c.CellSpacing_v = NewTableWidth(width, widthType)
	} else {
		c.CellSpacing_v = nil
	}
	return c
}

// Indent set the indentation of the cell
//
// Parameters:
// - width: value of the indentation
// - widthType:  width type
// Returns:
// - the TableProp
func (c *TableProp) Indent(width int, widthType TableWidthType) *TableProp {
	if width > 0 {
		c.Indent_v = NewTableWidth(width, widthType)
	} else {
		c.Indent_v = nil
	}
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
func (c *TableProp) Borders(which constants.BORDER, border BorderStyle, color, space string, size int) *TableProp {
	c.Borders_v = &TableBorders{}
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
		}
	}
	return c
}

// Shading set the shading of the table
//
// Parameters:
// - value: the shading
// Returns:
// - the TableProperty
func (c *TableProp) Shading(value *ShadingStruct) *TableProp {
	c.Shading_v = value
	return c
}

// Layout set the layout of the table
//
// Parameters:
// - value: the layout
// Returns:
// - the TableProperty
func (c *TableProp) Layout(value TableLayoutType) *TableProp {
	c.Layout_v = NewTableLayoutStruct(value)
	return c
}

// 14. Table Cell Margin Defaults
func (c *TableProp) CellMargin(which constants.MARGIN, width int, widthType TableWidthType) *TableProp {
	c.CellMargin_v = &CellMargins{}
	g := c.CellMargin_v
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
func (c *TableProp) Look(look *TableLook) *TableProp {
	c.Look_v = look
	return c
}
