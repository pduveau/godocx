package docx

import (
	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

type FreeTable struct {
	_table *Table
}

func (t *FreeTable) Width(v int, u stypes.TableWidth) *FreeTable {
	t._table.Width(v, u)
	return t
}

/*
The table grid is a definition of the set of grid columns which define all of the shared vertical edges of the table,
as well as default widths for each of these grid columns.
These grid column widths are then used to determine the size of the table based on the table layout algorithm used
*/
func (t *FreeTable) Grid(widths ...uint64) *FreeTable {
	t._table.Grid(widths...)
	return t
}

func (t *FreeTable) CellMargin(top *ctypes.TableWidth, left *ctypes.TableWidth, bottom *ctypes.TableWidth, right *ctypes.TableWidth) *FreeTable {
	t._table.CellMargin(top, left, bottom, right)
	return t
}

func (t *FreeTable) Layout(layout stypes.TableLayout) *FreeTable {
	t._table.Layout(layout)
	return t
}

// GetCT returns a pointer to the underlying Table Complex Type.
func (t *FreeTable) GetCT() *ctypes.Table {
	return &t._table.ct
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
//   - *elements.Table: A pointer to the new table.
//
// Warning:
//   As the table is not linked to a document inserting relations (images, hyperlinks...) are implemented

func NewFreeTable() *FreeTable {
	tbl := FreeTable{
		_table: &Table{
			ct: *ctypes.DefaultTable(),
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
//   - *elements.Table: A pointer to the new table.

func (rd *RootDoc) AppendFreeTable(tbl *FreeTable) *Table {
	tbl._table.root = rd

	rd.document.Body.Children = append(rd.document.Body.Children, DocumentChild{
		Table: tbl._table,
	})

	return tbl._table
}

// AddRow adds a new row to the table.
//
// It creates a new row and appends it to the table's row contents. Use this method to construct the structure
// of the table by sequentially adding rows and cells.
//
// Returns:
//   - *ctypes.Row: A pointer to the newly added row.

func (t *FreeTable) AddRow() *FreeRow {
	row := FreeRow{
		_row: &Row{
			ct: *ctypes.DefaultRow(),
		},
	}

	t._table.ct.RowContents = append(t._table.ct.RowContents, ctypes.RowContent{
		Row: &row._row.ct,
	})

	return &row
}

//func (t *Table) ensureProp() {
//}

// Indent sets the indent width for the table.
//
// Parameters:
//   - indent: An integer specifying the indent width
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
//   - Any style added the code
//
// Parameters:
//   - value: A string representing the style value. It should match a valid table style defined in the WordprocessingML specification.
func (t *FreeTable) Style(value string, option t_TABLE_STYLE_OPTION) *FreeTable {
	t._table.Style(value, option)
	return t
}

// Row Wrapper
type FreeRow struct {
	// Row Complex Type
	_row *Row
}

// Add FreeCell to row and returns FreeCell
func (r *FreeRow) AddCell() *FreeCell {
	cell := FreeCell{
		_cell: &Cell{
			ct: *ctypes.DefaultCell(),
		},
	}

	r._row.ct.Contents = append(r._row.ct.Contents, ctypes.TRCellContent{
		Cell: &cell._cell.ct,
	})

	return &cell
}

// FreeCell Wrapper
type FreeCell struct {
	// Cell Complex Type
	_cell *Cell
}

// Adds paragraph with text and returns Paragraph
func (c *FreeCell) AddParagraphText(text string) *FreeParagraph {
	p := NewFreeParagraphText(text)
	tblContent := ctypes.TCBlockContent{
		Paragraph: &p._paragraph.ct,
	}

	c._cell.ct.Contents = append(c._cell.ct.Contents, tblContent)

	return p
}

// Add empty paragraph without any text and returns Paragraph
func (c *FreeCell) AddParagraph() *FreeParagraph {
	p := NewFreeParagraph()
	tblContent := ctypes.TCBlockContent{
		Paragraph: &p._paragraph.ct,
	}

	c._cell.ct.Contents = append(c._cell.ct.Contents, tblContent)

	return p
}

// ColSpan sets the number of columns a cell should span across in a table.
func (c *FreeCell) ColSpan(cols int) *FreeCell {
	c._cell.ColSpan(cols)
	return c
}

// RowSpan sets the cell to span vertically in a table, indicating it is part of a vertically merged group of cells.
func (c *FreeCell) RowSpan() *FreeCell {
	c._cell.RowSpan()
	return c
}

// VerticalAlign sets the vertical alignment of a cell based on the provided string: "top", "center", "middle", or "bottom".
func (c *FreeCell) VerticalAlign(valign string) *FreeCell {
	c._cell.VerticalAlign(valign)
	return c
}

func (c *FreeCell) BackgroundColor(color string) *FreeCell {
	c._cell.BackgroundColor(color)
	return c
}

func (c *FreeCell) Width(width int, widthType stypes.TableWidth) *FreeCell {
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
// Returns:
// - the Cell
func (c *FreeCell) Borders(which constants.BORDER, style stypes.BorderStyle, color, space string, size int) *FreeCell {
	c._cell.Borders(which, style, color, space, size)
	return c
}
