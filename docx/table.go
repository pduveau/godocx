package docx

import (
	"encoding/xml"
	"fmt"

	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml"
)

type Table struct {
	// Reverse inheriting the Rootdoc into paragraph to access other elements
	root *RootDoc

	// Table Complex Type
	ct wml.Table
}

func (t *Table) unmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return t.ct.UnmarshalXML(d, start)
}

// AddTable adds a new table to the root document.
//
// It creates and initializes a new table, appends it to the root document's body, and returns a pointer to the created table.
// The table is initially empty, with no rows or cells. To add content to the table, use the provided methods on the returned
// table instance.
//
// Example usage:
//   document := godocx.NewDocument()
//   table := document.AddTable()
//   table.Style("LightList-Accent2")
//
//   // Add rows and cells to the table
//   row := table.AddRow()
//   cell := row.AddCell()
//   cell.AddParagraph("Hello, World!")
//
// Returns:
// - Table: A pointer to the newly added table.

func (rd *RootDoc) AddTable() *Table {
	tbl := Table{
		root: rd,
		ct:   *wml.DefaultTable(),
	}

	rd.document.Body.Children = append(rd.document.Body.Children, DocumentChild{
		Table: &tbl,
	})

	return &tbl
}

// Width sets the table width
//
// Parameters:
// - width: value of the width
// - widthType:  widthType
//
// Returns:
// - Table: A pointer to the Table.
func (t *Table) Width(v int, u wml.TableWidthType) *Table {
	t.ct.TableProp.Width(v, u)
	return t
}

// Grid sets the width of the table
//
// The table grid is a definition of the set of grid columns which define all of the shared vertical edges of the table,
// as well as default widths for each of these grid columns.
// These grid column widths are then used to determine the size of the table based on the table layout algorithm used
// Parameters:
// - widths: values of the width
//
// Returns:
// - Table: A pointer to the Table.
func (t *Table) Grid(widths ...uint64) *Table {
	for _, w := range widths {
		tw := w
		col := wml.Column{Width: &tw}
		t.ct.Grid.Col = append(t.ct.Grid.Col, col)
	}
	return t
}

// CellMargin sets the table margin of cells
//
// Parameters:
// - which: defines the list of side(s) to apply the margin to
// - width: value of the width
// - widthType:  widthType
//
// Returns:
// - Table: A pointer to the Table.
func (t *Table) CellMargin(which constants.MARGIN, width int, widthType wml.TableWidthType) *Table {
	t.ct.TableProp.CellMargin(which, width, widthType)
	return t
}

// Borders set the Borders
//
// Parameters:
// - which: defines the list of borders to set
// - style: border style
// - color: border color; @see github.com/pduveau/godocx/wml/color
// - space: the gap between the border and the cell content
// - size:  border size
//
// Returns:
// - Table: A pointer to the Table.
func (t *Table) Borders(which constants.BORDER, border wml.BorderStyle, color, space string, size int) *Table {
	t.ct.TableProp.Borders(which, border, color, space, size)
	return t
}

// Layout set the layout of the table
//
// Parameters:
// - value: the layout
//
// Returns:
// - Table: A pointer to the Table.
func (t *Table) Layout(value wml.TableLayoutType) *Table {
	t.ct.TableProp.Layout(value)
	return t
}

// Indent sets the indentation width for the table.
//
// Parameters:
// - indent: An integer specifying the indentation width
//
// Returns:
// - Table: A pointer to the Table.
func (t *Table) Indent(indent int) *Table {
	t.ct.TableProp.Indent(indent, wml.TableWidthAuto)
	return t
}

type t_TABLE_STYLE_OPTION int

const (
	TABLE_STYLE_OPTION_FIRST_ROW       t_TABLE_STYLE_OPTION = 0x0020
	TABLE_STYLE_OPTION_LAST_ROW        t_TABLE_STYLE_OPTION = 0x0040
	TABLE_STYLE_OPTION_FIRST_COLUMN    t_TABLE_STYLE_OPTION = 0x0080
	TABLE_STYLE_OPTION_LAST_COLUMN     t_TABLE_STYLE_OPTION = 0x0100
	TABLE_STYLE_OPTION_HORIZONTAL_BAND t_TABLE_STYLE_OPTION = 0x0200
	TABLE_STYLE_OPTION_VERTICAL_BAND   t_TABLE_STYLE_OPTION = 0x0400
)

var v_TABLE_STYLE_OPT []t_TABLE_STYLE_OPTION = []t_TABLE_STYLE_OPTION{
	TABLE_STYLE_OPTION_FIRST_ROW, TABLE_STYLE_OPTION_LAST_ROW, TABLE_STYLE_OPTION_FIRST_COLUMN,
	TABLE_STYLE_OPTION_LAST_COLUMN, TABLE_STYLE_OPTION_HORIZONTAL_BAND, TABLE_STYLE_OPTION_VERTICAL_BAND,
}

// Style sets the style for the table.
//
// TableStyle represents the style of a table in a document.
// This is applicable when creating a new document. When using this style in a new document, you need to ensure
// that the specified style ID exists in your document's style base or is manually created through the library.
//
// Some examples of predefined style IDs in the docx template that can be used are:
//
// - "LightShading"
// - "LightShading-Accent1"
// - "LightShading-Accent2"
// - "LightShading-Accent3"
// - "LightShading-Accent4"
// - "LightShading-Accent5"
// - "LightShading-Accent6"
// - "LightList"
// - "LightList-Accent1"..."LightList-Accent6"
// - "LightGrid"
// - "LightGrid-Accent1"..."LightGrid-Accent6"
// - "MediumShading"
// - "MediumShading-Accent1"..."MediumShading-Accent6"
// - "MediumShading2"
// - "MediumShading2-Accent1"..."MediumShading2-Accent6"
// - "MediumList1"
// - "MediumList1-Accent1"..."MediumList1-Accent6"
// - "MediumList2"
// - "MediumList2-Accent1"..."MediumList2-Accent6"
// - "TableGrid"
// - "MediumGrid1"
// - "MediumGrid1-Accent1"..."MediumGrid1-Accent6"
// - "MediumGrid2"
// - "MediumGrid2-Accent1"..."MediumGrid2-Accent6"
// - "MediumGrid3"
// - "MediumGrid3-Accent1"..."MediumGrid3-Accent6"
// - "DarkList"
// - "DarkList-Accent1"..."DarkList-Accent6"
// - "ColorfulShading"
// - "ColorfulShading-Accent1"..."ColorfulShading-Accent6"
// - "ColorfulList"
// - "ColorfulList-Accent1"..."ColorfulList-Accent6"
// - "ColorfulGrid"
// - "ColorfulGrid-Accent1"..."ColorfulGrid-Accent6"
// - Any style added by the code
//
// Parameters:
// - value: A string representing the style value. It should match a valid table style defined in the WordprocessingML specification.
func (t *Table) Style(value string, option t_TABLE_STYLE_OPTION) *Table {
	t.ct.TableProp.Style(value)
	b := option ^ (TABLE_STYLE_OPTION_HORIZONTAL_BAND | TABLE_STYLE_OPTION_VERTICAL_BAND)

	look := wml.DefaultTableLook()
	look.Val = fmt.Sprintf("%04X", b)
	for _, opt := range v_TABLE_STYLE_OPT {
		switch option & opt {
		case TABLE_STYLE_OPTION_FIRST_ROW:
			look.FirstRow = 1
		case TABLE_STYLE_OPTION_FIRST_COLUMN:
			look.FirstCol = 1
		case TABLE_STYLE_OPTION_LAST_ROW:
			look.LastRow = 1
		case TABLE_STYLE_OPTION_LAST_COLUMN:
			look.LastCol = 1
		case TABLE_STYLE_OPTION_HORIZONTAL_BAND:
			look.NoHBand = 0
		case TABLE_STYLE_OPTION_VERTICAL_BAND:
			look.NoVBand = 0
		}
	}

	t.ct.TableProp.Look(look)
	t.ct.SetConfStyle()
	return t
}

// Row Wrapper
type Row struct {
	// Reverse inheriting the Rootdoc into paragraph to access other elements
	root *RootDoc

	// Row Complex Type
	ct wml.Row
}

// AddRow adds a new row to the table.
//
// It creates a new row and appends it to the table's row contents. Use this method to construct the structure
// of the table by sequentially adding rows and cells.
//
// Returns:
// - Row: A pointer to the newly added row.
func (t *Table) AddRow() *Row {
	row := Row{
		root: t.root,
		ct:   *wml.DefaultRow(),
	}

	t.ct.RowContents = append(t.ct.RowContents, wml.RowContent{
		Row: &row.ct,
	})

	return &row
}

// Cell Wrapper
type Cell struct {
	// Reverse inheriting the Rootdoc into paragraph to access other elements
	root *RootDoc

	// Cell Complex Type
	ct wml.Cell
}

// Add Cell to row and returns Cell
//
// Returns:
// - Cell: A pointer to the Cell.
func (r *Row) AddCell() *Cell {
	cell := Cell{
		root: r.root,
		ct:   *wml.DefaultCell(),
	}

	r.ct.Contents = append(r.ct.Contents, wml.TRCellContent{
		Cell: &cell.ct,
	})

	return &cell
}

// Adds paragraph with text and returns Paragraph
//
// Parameters:
// - text: The text to add as a first run of the paragraph.
//
// Returns:
// - Paragraph: A pointer to the Paragraph.
func (c *Cell) AddParagraphText(text string) *Paragraph {
	p := newParagraph(c.root)
	p.AddText(text)
	tblContent := wml.TCBlockContent{
		Paragraph: &p.ct,
	}

	c.ct.Contents = append(c.ct.Contents, tblContent)

	return p
}

// Add empty paragraph without any text and returns Paragraph
//
// Returns:
// - Paragraph: A pointer to the Paragraph.
func (c *Cell) AddParagraph() *Paragraph {
	p := newParagraph(c.root)
	tblContent := wml.TCBlockContent{
		Paragraph: &p.ct,
	}

	c.ct.Contents = append(c.ct.Contents, tblContent)

	return p
}

// ColSpan sets the number of columns a cell should span across in a table.
//
// Parameters:
// - cols: The number of column to span.
//
// Returns:
// - Cell: A pointer to the Cell.
func (c *Cell) ColSpan(cols int) *Cell {
	c.ct.Property.GridSpan_v = &wml.DecimalNum{Val: cols}
	return c
}

// RowSpan sets the cell to span vertically in a table, indicating it is part of a vertically merged group of cells.
//
// Returns:
// - Cell: A pointer to the Cell.
func (c *Cell) RowSpan() *Cell {
	vMerge := wml.VMergeRest
	c.ct.Property.CellMerge_v = &wml.CellMerge{
		VMerge: &vMerge,
	}
	return c
}

// VerticalAlign sets the vertical alignment of a cell based on the provided string: "top", "center", "middle", or "bottom".
//
// Parameters:
// - valign: The vertical alignment of the content.
//
// Returns:
// - Cell: A pointer to the Cell.
func (c *Cell) VerticalAlignStr(valign string) *Cell {
	switch valign {
	case "top":
		c.ct.Property.VAlign(wml.VerticalJcTop)
	case "center", "middle":
		c.ct.Property.VAlign(wml.VerticalJcCenter)
	case "bottom":
		c.ct.Property.VAlign(wml.VerticalJcBottom)
	}
	return c
}

// VerticalAlign sets the vertical alignment of a cell.
//
// Parameters:
// - valign: The vertical alignment of the content.
//
// Returns:
// - Cell: A pointer to the Cell.
func (c *Cell) VerticalAlign(valign wml.VerticalJc) *Cell {
	c.ct.Property.VAlign(valign)
	return c
}

func (c *Cell) BackgroundColor(color string) *Cell {
	c.ct.Property.Shading_v.Fill_v = &color
	return c
}

// Width sets the width of the cell
//
// Parameters:
// - width: value of the width
// - widthType:  widthType
// Returns:
// - Cell: A pointer to the Cell.
func (c *Cell) Width(width int, widthType wml.TableWidthType) *Cell {
	c.ct.Property.Width(width, widthType)
	return c
}

// TextDirection set the text direction in the cell
//
// Parameters:
// - value: text direction
// Returns:
// - Cell: A pointer to the Cell.
func (c *Cell) TextDirection(value wml.TextDirection) *Cell {
	c.ct.Property.TextDirection(value)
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
//
// Returns:
// - Cell: A pointer to the Cell.
func (c *Cell) Borders(which constants.BORDER, style wml.BorderStyle, color, space string, size int) *Cell {
	c.ct.Property.Borders(which, style, color, space, size)
	return c
}
