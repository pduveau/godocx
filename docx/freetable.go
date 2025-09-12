package docx

import (
	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml"
)

type FreeTable struct {
	_table *Table
}

// NewFreeTable create a new table out of the root document.
//
// It creates and initializes a new table, and returns a pointer to the created table.
// The table is initially empty, with no rows or cells. To add content to the table, use the provided methods on the returned
// table instance.
// The objective of this feature is to prepare tables without knowing in advance in which it will be inserted
// and insert it in the target document when identify the right and eventually insert it in the middle
//
// Example usage:
//   table := NewFreeTable()
//   table.Style("LightList-Accent2")
//
//   // Add rows and cells to the table
//   row := table.AddRow()
//   cell := row.AddCell()
//   cell.AddParagraph("Hello, World!")
//
//   document := godocx.NewDocument()
//   document.AppendFreeTable(table)
//
// Returns:
// - FreeTable: A pointer to the new free table.
//
// Warning:
//   As the table is not linked to a document inserting relations (images, hyperlinks...) are implemented

func NewFreeTable() *FreeTable {
	tbl := FreeTable{
		_table: &Table{
			ct: *wml.DefaultTable(),
		},
	}
	return &tbl
}

// AppendFreeTable append a free table at the end of the root document.
//
// Example usage:
//   table := NewFreeTable()
//   table.Style("LightList-Accent2")
//
//   // Add rows and cells to the table
//   row := table.AddRow()
//   cell := row.AddCell()
//   cell.AddParagraph("Hello, World!")
//
//   document := godocx.NewDocument()
//   document.AppendFreeTable(table)
//
// Returns:
// - Table: A pointer to the table appended.

func (rd *RootDoc) AppendFreeTable(tbl *FreeTable) *Table {
	tbl._table.root = rd

	rd.document.Body.Children = append(rd.document.Body.Children, DocumentChild{
		Table: tbl._table,
	})

	return tbl._table
}

// Width sets the table width
//
// Parameters:
// - width: value of the width
// - widthType:  widthType
//
// Returns:
// - FreeTable: A pointer to the FreeTable.
func (t *FreeTable) Width(width int, widthType wml.TableWidthType) *FreeTable {
	t._table.Width(width, widthType)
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
// - FreeTable: A pointer to the Table.
func (t *FreeTable) Grid(widths ...uint64) *FreeTable {
	t._table.Grid(widths...)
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
// - FreeTable: A pointer to the FreeTable.
func (t *FreeTable) CellMargin(which constants.MARGIN, width int, widthType wml.TableWidthType) *FreeTable {
	t._table.CellMargin(which, width, widthType)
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
// Returns:
// - FreeTable: A pointer to the FreeTable.
func (t *FreeTable) Borders(which constants.BORDER, border wml.BorderStyle, color, space string, size int) *FreeTable {
	t._table.Borders(which, border, color, space, size)
	return t
}

// Layout set the layout of the table
//
// Parameters:
// - value: the layout
// Returns:
// - FreeTable: A pointer to the FreeTable.
func (t *FreeTable) Layout(value wml.TableLayoutType) *FreeTable {
	t._table.Layout(value)
	return t
}

// Indent sets the indent width for the table.
//
// Parameters:
// - indent: An integer specifying the indent width
//
// Returns:
// - FreeTable: A pointer to the FreeTable.
func (t *FreeTable) Indent(indent int) *FreeTable {
	t._table.Indent(indent)
	return t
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
//
// Returns:
// - FreeTable: A pointer to the FreeTable.
func (t *FreeTable) Style(value string, option t_TABLE_STYLE_OPTION) *FreeTable {
	t._table.Style(value, option)
	return t
}

// Row Wrapper
type FreeRow struct {
	// Row Complex Type
	_row *Row
}

// AddRow adds a new row to the table.
//
// It creates a new row and appends it to the table's row contents. Use this method to construct the structure
// of the table by sequentially adding rows and cells.
//
// Returns:
// - FreeRow: A pointer to the newly added row.
func (t *FreeTable) AddRow() *FreeRow {
	row := FreeRow{
		_row: &Row{
			ct: *wml.DefaultRow(),
		},
	}

	t._table.ct.RowContents = append(t._table.ct.RowContents, wml.RowContent{
		Row: &row._row.ct,
	})

	return &row
}

// FreeCell Wrapper
type FreeCell struct {
	// Cell Complex Type
	_cell *Cell
}

// Add FreeCell to row and returns FreeCell
//
// Returns:
// - FreeCell: A pointer to the Cell.
func (r *FreeRow) AddCell() *FreeCell {
	cell := FreeCell{
		_cell: &Cell{
			ct: *wml.DefaultCell(),
		},
	}

	r._row.ct.Contents = append(r._row.ct.Contents, wml.TRCellContent{
		Cell: &cell._cell.ct,
	})

	return &cell
}

// Adds paragraph with text and returns Paragraph
//
// Parameters:
// - text: The text to add as a first run of the paragraph.
//
// Returns:
// - FreeParagraph: A pointer to the FreeParagraph.
func (c *FreeCell) AddParagraphText(text string) *FreeParagraph {
	p := NewFreeParagraphText(text)
	tblContent := wml.TCBlockContent{
		Paragraph: &p._paragraph.ct,
	}

	c._cell.ct.Contents = append(c._cell.ct.Contents, tblContent)

	return p
}

// Add empty paragraph without any text and returns Paragraph
//
// Returns:
// - FreeParagraph: A pointer to the FreeParagraph.
func (c *FreeCell) AddParagraph() *FreeParagraph {
	p := NewFreeParagraph()
	tblContent := wml.TCBlockContent{
		Paragraph: &p._paragraph.ct,
	}

	c._cell.ct.Contents = append(c._cell.ct.Contents, tblContent)

	return p
}

// ColSpan sets the number of columns a cell should span across in a table.
//
// Parameters:
// - cols: The number of column to span.
//
// Returns:
// - FreeCell: A pointer to the FreeCell.
func (c *FreeCell) ColSpan(cols int) *FreeCell {
	c._cell.ColSpan(cols)
	return c
}

// RowSpan sets the cell to span vertically in a table, indicating it is part of a vertically merged group of cells.
//
// Returns:
// - FreeCell: A pointer to the FreeCell.
func (c *FreeCell) RowSpan() *FreeCell {
	c._cell.RowSpan()
	return c
}

// VerticalAlignStr sets the vertical alignment of a cell based on the provided string: "top", "center", "middle", or "bottom".
//
// Parameters:
// - valign: The vertical alignment of the content.
//
// Returns:
// - FreeCell: A pointer to the FreeCell.
func (c *FreeCell) VerticalAlignStr(valign string) *FreeCell {
	c._cell.VerticalAlignStr(valign)
	return c
}

// VerticalAlign sets the vertical alignment of a cell.
//
// Parameters:
// - valign: The vertical alignment of the content.
//
// Returns:
// - FreeCell: A pointer to the FreeCell.
func (c *FreeCell) VerticalAlign(valign wml.VerticalJc) *FreeCell {
	c._cell.VerticalAlign(valign)
	return c
}

func (c *FreeCell) BackgroundColor(color string) *FreeCell {
	c._cell.BackgroundColor(color)
	return c
}

func (c *FreeCell) Width(width int, widthType wml.TableWidthType) *FreeCell {
	c._cell.Width(width, widthType)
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
// - FreeCell: A pointer to the FreeCell.
func (c *FreeCell) Borders(which constants.BORDER, style wml.BorderStyle, color, space string, size int) *FreeCell {
	c._cell.Borders(which, style, color, space, size)
	return c
}
