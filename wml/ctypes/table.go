package ctypes

import (
	"encoding/xml"
)

// Table
type Table struct {
	//1.Choice: RangeMarkupElements
	RngMarkupElems []RngMarkupElem

	//2. Table Properties
	TableProp TableProp `xml:"tblPr,omitempty"`

	//3. Table Grid
	Grid Grid `xml:"tblGrid,omitempty"`

	//4.1 Choice:
	RowContents []RowContent

	//4.2 TODO: Remaining choices
	confStyle struct {
		firstRow *ConfStyle
		firstCol *ConfStyle
		lastRow  *ConfStyle
		lastCol  *ConfStyle
		oddHBand *ConfStyle
		oddVBand *ConfStyle
		none     *ConfStyle
	}
}

func DefaultTable() *Table {
	return &Table{}
}

func (t Table) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {

	oddH := 0
	if t.confStyle.firstRow != nil {
		oddH = 1
	}
	oddV := 0
	if t.confStyle.firstCol != nil {
		oddV = 1
	}

	for i, r := range t.RowContents {
		if t.confStyle.oddHBand != nil {
			if i%2 == oddH {
				r.Row.Property.ConfStyle = t.confStyle.oddHBand
			}
		}

		if len(r.Row.Contents) > 0 {
			ov := 0

			for j, c := range r.Row.Contents {

				var cs *ConfStyle = nil

				// vertical band management first in order to be overwritten later
				// ov is the odd vertical position with span applied
				if t.confStyle.oddVBand != nil && ov%2 == oddV {
					cs = t.confStyle.oddVBand
				}
				if c.Cell.Property.GridSpan_v != nil {
					ov += c.Cell.Property.GridSpan_v.Val
				} else {
					ov++
				}

				fc_lc := false

				lc := len(r.Row.Contents)
				if t.confStyle.lastCol != nil {
					lc--
					fc_lc = true
				}

				fc := -1
				if t.confStyle.firstCol != nil {
					fc = 0
					fc_lc = true
				}

				if j == fc {
					cs = t.confStyle.firstCol
				} else {
					if j < lc {
						if fc_lc {
							for _, p := range c.Cell.Contents {
								if p.Paragraph != nil {
									if p.Paragraph.Property == nil {
										p.Paragraph.Property = &ParagraphProp{}
									}
									if i%2 == oddH {
										p.Paragraph.Property.ConfStyle_v = t.confStyle.oddHBand
									} else {
										p.Paragraph.Property.ConfStyle_v = t.confStyle.none
									}
								}
							}
						}
					} else {
						cs = t.confStyle.lastCol
					}
				}

				if cs != nil {
					if c.Cell.Property == nil {
						c.Cell.Property = &CellProperty{}
					}
					c.Cell.Property.ConfStyle_v = cs
				}
			}
		}
		if t.confStyle.lastRow != nil {
			lr := len(t.RowContents) - 1
			if t.RowContents[lr].Row.Property == nil {
				t.RowContents[lr].Row.Property = &RowProperty{}
			}
			t.RowContents[lr].Row.Property.ConfStyle = t.confStyle.lastRow
		}
		if t.confStyle.firstRow != nil {
			if t.RowContents[0].Row.Property == nil {
				t.RowContents[0].Row.Property = &RowProperty{}
			}
			t.RowContents[0].Row.Property.ConfStyle = t.confStyle.firstRow
		}
	}

	start.Name.Local = "w:tbl"

	err = e.EncodeToken(start)
	if err != nil {
		return err
	}

	//1.Choice: RangeMarkupElements
	for _, rme := range t.RngMarkupElems {
		err := rme.MarshalXML(e, xml.StartElement{})
		if err != nil {
			return err
		}
	}

	//2. Table Properties
	if err = t.TableProp.MarshalXML(e, xml.StartElement{}); err != nil {
		return err
	}

	//3. Table Grid
	if err = t.Grid.MarshalXML(e, xml.StartElement{}); err != nil {
		return err
	}

	// 4. Choice: RowContents
	for _, rc := range t.RowContents {
		err := rc.MarshalXML(e, xml.StartElement{})
		if err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

func (t *Table) UnmarshalXML(d *xml.Decoder, start xml.StartElement) (err error) {
loop:
	for {
		currentToken, err := d.Token()
		if err != nil {
			return err
		}

		switch elem := currentToken.(type) {
		case xml.StartElement:
			switch elem.Name.Local {
			case "tblPr":
				prop := TableProp{}
				if err = d.DecodeElement(&prop, &elem); err != nil {
					return err
				}

				t.TableProp = prop
			case "tblGrid":
				grid := Grid{}
				if err = d.DecodeElement(&grid, &elem); err != nil {
					return err
				}

				t.Grid = grid
			case "tr":
				row := Row{}
				if err = d.DecodeElement(&row, &elem); err != nil {
					return err
				}

				t.RowContents = append(t.RowContents, RowContent{
					Row: &row,
				})

			default:
				if err = d.Skip(); err != nil {
					return err
				}
			}
		case xml.EndElement:
			break loop
		}
	}

	return nil
}

func (t *Table) SetConfStyle() {
	g := t.TableProp.Look_v
	if g.FirstRow == 1 {
		t.confStyle.firstRow = &ConfStyle{
			Val:      "100000000000",
			FirstRow: 1,
		}
	}
	if g.LastRow == 1 {
		t.confStyle.lastRow = &ConfStyle{
			Val:     "010000000000",
			LastRow: 1,
		}
	}
	if g.FirstCol == 1 {
		t.confStyle.firstCol = &ConfStyle{
			Val:      "001000000000",
			FirstCol: 1,
		}
	}
	if g.LastCol == 1 {
		t.confStyle.lastCol = &ConfStyle{
			Val:     "000100000000",
			LastCol: 1,
		}
	}
	if g.NoHBand == 0 {
		t.confStyle.oddHBand = &ConfStyle{
			Val:      "000000100000",
			OddHBand: 1,
		}
	}
	if g.NoVBand == 0 {
		t.confStyle.oddVBand = &ConfStyle{
			Val:      "000010000000",
			OddVBand: 1,
		}
	}
	t.confStyle.none = &ConfStyle{
		Val: "000000000000",
	}
}
