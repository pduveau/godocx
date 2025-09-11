package wml

import (
	"encoding/xml"
	"fmt"

	"github.com/pduveau/godocx/common/constants"
)

var defaultStyleNSAttrs = []string{
	"xmlns:mc", "http://schemas.openxmlformats.org/markup-compatibility/2006",
	"xmlns:r", "http://schemas.openxmlformats.org/officeDocument/2006/relationships",
	"xmlns:w", "http://schemas.openxmlformats.org/wordprocessingml/2006/main",
	"xmlns:w14", "http://schemas.microsoft.com/office/word/2010/wordml",
	"xmlns:w15", "http://schemas.microsoft.com/office/word/2012/wordml",
	"xmlns:w16cex", "http://schemas.microsoft.com/office/word/2018/wordml/cex",
	"xmlns:w16cid", "http://schemas.microsoft.com/office/word/2016/wordml/cid",
	"xmlns:w16", "http://schemas.microsoft.com/office/word/2018/wordml",
	"xmlns:w16du", "http://schemas.microsoft.com/office/word/2023/wordml/word16du",
	"xmlns:w16sdtdh", "http://schemas.microsoft.com/office/word/2020/wordml/sdtdatahash",
	"xmlns:w16sdtfl", "http://schemas.microsoft.com/office/word/2024/wordml/sdtformatlock",
	"xmlns:w16se", "http://schemas.microsoft.com/office/word/2015/wordml/symex",
	"mc:Ignorable", "w14 w15 w16se w16cid w16 w16cex w16sdtdh w16sdtfl w16du",
}

// Style Definitions
type Styles struct {
	Attr []xml.Attr
	// Sequence

	//1. Document Default Paragraph and Run Properties
	DocDefaults *DocDefault `xml:"docDefaults,omitempty"`

	//2. Latent Style Information
	LatentStyle *LatentStyle `xml:"latentStyles,omitempty"`

	//3. Style Definition
	StyleList []Style `xml:",any"`
}

func (s *Styles) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:styles"

	if len(s.Attr) == 0 {
		for i := 0; i < len(defaultStyleNSAttrs); {
			attr := xml.Attr{Name: xml.Name{Local: defaultStyleNSAttrs[i]}, Value: defaultStyleNSAttrs[i+1]}
			start.Attr = append(start.Attr, attr)
			i += 2
		}
	} else {
		start.Attr = s.Attr
	}

	if err := e.EncodeToken(start); err != nil {
		return err
	}

	// 1. Document Default Paragraph and Run Properties
	if s.DocDefaults != nil {
		if err := s.DocDefaults.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:docDefaults"}}); err != nil {
			return fmt.Errorf("docDefaults: %w", err)
		}
	}

	// 2. Latent Style Information
	if s.LatentStyle != nil {
		if err := s.LatentStyle.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:latentStyles"}}); err != nil {
			return fmt.Errorf("latentStyle: %w", err)
		}
	}

	//3. Style Definition
	for _, elem := range s.StyleList {
		if err := elem.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:style"}}); err != nil {
			return fmt.Errorf("style: %w", err)
		}
	}

	return e.EncodeToken(start.End())
}

func (s *Styles) UnmarshalXML(d *xml.Decoder, start xml.StartElement) (err error) {
	s.Attr = make([]xml.Attr, len(start.Attr))

	for _, attr := range start.Attr {
		// Broken Go xml - Handling the Docx namespace
		//TODO: Centralize, generic function for document also
		ns := attr.Name.Space
		if ns != "xmlns" {
			// Convert if it is namespace with http:// not the xmlns attribute
			local, ok := constants.NSToLocal[ns]
			ns = local
			if !ok {
				continue
			}
		}

		s.Attr = append(s.Attr, xml.Attr{
			Name: xml.Name{
				Local: fmt.Sprintf("%s:%s", ns, attr.Name.Local),
			},
			Value: attr.Value,
		})
	}
loop:
	for {
		currentToken, err := d.Token()
		if err != nil {
			return err
		}

		switch elem := currentToken.(type) {
		case xml.StartElement:
			switch elem.Name.Local {
			case "docDefaults":
				dd := DocDefault{}
				if err = d.DecodeElement(&dd, &elem); err != nil {
					return err
				}
				s.DocDefaults = &dd
			case "latentStyles":
				ls := LatentStyle{}
				if err = d.DecodeElement(&ls, &elem); err != nil {
					return err
				}
				s.LatentStyle = &ls
			case "style":
				style := Style{}
				if err = d.DecodeElement(&style, &elem); err != nil {
					return err
				}
				s.StyleList = append(s.StyleList, style)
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

type Style struct {
	//Sequence:

	//1. Primary Style Name
	Name *CTString `xml:"name,omitempty"`

	//2. Alternate Style Names
	Alias *CTString `xml:"alias,omitempty"`

	//3. Parent Style ID
	BasedOn *CTString `xml:"basedOn,omitempty"`

	//4. Style For Next Paragraph
	Next *CTString `xml:"next,omitempty"`

	//5. Linked Style Reference
	Link_v *CTString `xml:"link,omitempty"`

	//6.Automatically Merge User Formatting Into Style Definition
	AutoRedefine_v *OnOff `xml:"autoRedefine,omitempty"`

	//7.Hide Style From User Interface
	Hidden_v *OnOff `xml:"hidden,omitempty"`

	//8.Optional User Interface Sorting Order
	UIPriority_v *DecimalNum `xml:"uiPriority,omitempty"`

	// 9. Hide Style From Main User Interface
	SemiHidden_v *OnOff `xml:"semiHidden,omitempty"`

	// 10. Remove Semi-Hidden Property When Style Is Used
	UnhideWhenUsed_v *OnOff `xml:"unhideWhenUsed,omitempty"`

	// 11. Primary Style
	QFormat_v *OnOff `xml:"qFormat,omitempty"`

	// 12. Style Cannot Be Applied
	Locked_v *OnOff `xml:"locked,omitempty"`

	// 13. E-Mail Message Text Style
	Personal *OnOff `xml:"personal,omitempty"`

	// 14. E-Mail Message Composition Style
	PersonalCompose *OnOff `xml:"personalCompose,omitempty"`

	// 15. E-Mail Message Reply Style
	PersonalReply *OnOff `xml:"personalReply,omitempty"`

	//16. Revision Identifier for Style Definition
	RevID *GenSingleStrVal[LongHexNum] `xml:"rsid,omitempty"`

	//17. Style Paragraph Properties
	ParaProp *ParagraphProp `xml:"pPr,omitempty"`

	//18. Run Properties
	RunProp *RunProperty `xml:"rPr,omitempty"`

	//19. Style Table Properties
	TableProp *TableProp `xml:"tblPr,omitempty"`

	//20. Style Table Row Properties
	TableRowProp *RowProperty `xml:"trPr,omitempty"`

	//21. Style Table Cell Properties
	TableCellProp *CellProperty `xml:"tcPr,omitempty"`

	//22.Style Conditional Table Formatting Properties
	TableStylePr []*TableStyleProp `xml:",any"`

	// Attributes

	//Style Type
	Type *StyleType `xml:"type,attr,omitempty"`

	//Style ID
	ID *string `xml:"styleId,attr,omitempty"`

	//Default Style
	Default *OnOffAttr `xml:"default,attr,omitempty"`

	//User-Defined Style
	CustomStyle *OnOffAttr `xml:"customStyle,attr,omitempty"`
}

func (s *Style) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:style"

	// Add attributes
	if s.Type != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:type"}, Value: string(*s.Type)})
	}
	if s.Default != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:default"}, Value: string(*s.Default)})
	}
	if s.CustomStyle != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:customStyle"}, Value: string(*s.CustomStyle)})
	}
	if s.ID != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:styleId"}, Value: *s.ID})
	}

	if err := e.EncodeToken(start); err != nil {
		return err
	}

	// 1. Name: Primary Style Name
	if s.Name != nil {
		if err := s.Name.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:name"}}); err != nil {
			return fmt.Errorf("Style Name: %w", err)
		}
	}

	// 2. Alias: Alternate Style Names
	if s.Alias != nil {
		if err := s.Alias.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:alias"}}); err != nil {
			return fmt.Errorf("Style Alias: %w", err)
		}
	}

	// 3. BasedOn: Parent Style ID
	if s.BasedOn != nil {
		if err := s.BasedOn.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:basedOn"}}); err != nil {
			return fmt.Errorf("Style BasedOn: %w", err)
		}
	}

	// 4. Next: Style For Next Paragraph
	if s.Next != nil {
		if err := s.Next.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:next"}}); err != nil {
			return fmt.Errorf("Style Next: %w", err)
		}
	}

	// 5. Link: Linked Style Reference
	if s.Link_v != nil {
		if err := s.Link_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:link"}}); err != nil {
			return fmt.Errorf("Style Link: %w", err)
		}
	}

	// 6. AutoRedefine: Automatically Merge User Formatting Into Style Definition
	if s.AutoRedefine_v != nil {
		if err := s.AutoRedefine_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:autoRedefine"}}); err != nil {
			return fmt.Errorf("Style AutoRedefine: %w", err)
		}
	}

	// 7. Hidden: Hide Style From User Interface
	if s.Hidden_v != nil {
		if err := s.Hidden_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:hidden"}}); err != nil {
			return fmt.Errorf("Style Hidden: %w", err)
		}
	}

	// 8. UIPriority: Optional User Interface Sorting Order
	if s.UIPriority_v != nil {
		if err := s.UIPriority_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:uiPriority"}}); err != nil {
			return fmt.Errorf("Style UIPriority: %w", err)
		}
	}

	// 9. SemiHidden: Hide Style From Main User Interface
	if s.SemiHidden_v != nil {
		if err := s.SemiHidden_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:semiHidden"}}); err != nil {
			return fmt.Errorf("Style SemiHidden: %w", err)
		}
	}

	// 10. UnhideWhenUsed: Remove Semi-Hidden Property When Style Is Used
	if s.UnhideWhenUsed_v != nil {
		if err := s.UnhideWhenUsed_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:unhideWhenUsed"}}); err != nil {
			return fmt.Errorf("Style UnhideWhenUsed: %w", err)
		}
	}

	// 11. QFormat: Primary Style
	if s.QFormat_v != nil {
		if err := s.QFormat_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:qFormat"}}); err != nil {
			return fmt.Errorf("Style QFormat: %w", err)
		}
	}

	// 12. Locked: Style Cannot Be Applied
	if s.Locked_v != nil {
		if err := s.Locked_v.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:locked"}}); err != nil {
			return fmt.Errorf("Style Locked: %w", err)
		}
	}

	// 13. Personal: E-Mail Message Text Style
	if s.Personal != nil {
		if err := s.Personal.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:personal"}}); err != nil {
			return fmt.Errorf("Style Personal: %w", err)
		}
	}

	// 14. PersonalCompose: E-Mail Message Composition Style
	if s.PersonalCompose != nil {
		if err := s.PersonalCompose.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:personalCompose"}}); err != nil {
			return fmt.Errorf("Style PersonalCompose: %w", err)
		}
	}

	// 15. PersonalReply: E-Mail Message Reply Style
	if s.PersonalReply != nil {
		if err := s.PersonalReply.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:personalReply"}}); err != nil {
			return fmt.Errorf("Style PersonalReply: %w", err)
		}
	}

	// 16. RevID: Revision Identifier for Style Definition
	if s.RevID != nil {
		if err := s.RevID.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:rsid"}}); err != nil {
			return fmt.Errorf("Style RevID: %w", err)
		}
	}

	// 17. ParaProp: Style Paragraph Properties
	if s.ParaProp != nil {
		if err := s.ParaProp.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:pPr"}}); err != nil {
			return fmt.Errorf("Style ParaProp: %w", err)
		}
	}

	// 18. RunProp: Run Properties
	if s.RunProp != nil {
		if err := s.RunProp.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:rPr"}}); err != nil {
			return fmt.Errorf("Style RunProp: %w", err)
		}
	}

	// 19. TableProp: Style Table Properties
	if s.TableProp != nil {
		if err := s.TableProp.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tblPr"}}); err != nil {
			return fmt.Errorf("Style TableProp: %w", err)
		}
	}

	// 20. TableRowProp: Style Table Row Properties
	if s.TableRowProp != nil {
		if err := s.TableRowProp.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:trPr"}}); err != nil {
			return fmt.Errorf("Style TableRowProp: %w", err)
		}
	}

	// 21. TableCellProp: Style Table Cell Properties
	if s.TableCellProp != nil {
		if err := s.TableCellProp.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tcPr"}}); err != nil {
			return fmt.Errorf("Style TableCellProp: %w", err)
		}
	}

	// 22. TableStylePr: Style Conditional Table Formatting Properties
	for _, tsPr := range s.TableStylePr {
		if err := tsPr.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:tblStylePr"}}); err != nil {
			return fmt.Errorf("Style TableStylePr: %w", err)
		}
	}

	return e.EncodeToken(start.End())
}

// 5. Linked Style Reference
func (t *Style) Link(value string) *Style {
	if value != "" {
		t.Link_v = NewCTString(value)
	} else {
		t.Link_v = nil
	}
	return t
}

// 6.Automatically Merge User Formatting Into Style Definition
func (t *Style) AutoRedefine(value ...bool) *Style {
	if len(value) == 0 || value[0] {
		t.AutoRedefine_v = &OnOff{}
	} else {
		t.AutoRedefine_v = nil
	}
	return t
}

// 7.Hide Style From User Interface
func (t *Style) Hidden(value ...bool) *Style {
	if len(value) == 0 || value[0] {
		t.Hidden_v = &OnOff{}
	} else {
		t.Hidden_v = nil
	}
	return t
}

// 8.Optional User Interface Sorting Order
func (t *Style) UIPriority(value int) *Style {
	t.UIPriority_v = NewDecimalNum(value)
	return t
}

// 9. Hide Style From Main User Interface
func (t *Style) SemiHidden(value ...bool) *Style {
	if len(value) == 0 || value[0] {
		t.SemiHidden_v = &OnOff{}
	} else {
		t.SemiHidden_v = nil
	}
	return t
}

// 10. Remove Semi-Hidden Property When Style Is Used
func (t *Style) UnhideWhenUsed(value ...bool) *Style {
	if len(value) == 0 || value[0] {
		t.UnhideWhenUsed_v = &OnOff{}
	} else {
		t.UnhideWhenUsed_v = nil
	}
	return t
}

// 11. Primary Style
func (t *Style) QFormat(value ...bool) *Style {
	if len(value) == 0 || value[0] {
		t.QFormat_v = &OnOff{}
	} else {
		t.QFormat_v = nil
	}
	return t
}

// 12. Style Cannot Be Applied
func (t *Style) Locked(value ...bool) *Style {
	if len(value) == 0 || value[0] {
		t.Locked_v = &OnOff{}
	} else {
		t.Locked_v = nil
	}
	return t
}

// Initialize Table Style Conditional Formatting Paragraph Properties
func (t *Style) InitParaProperty() *ParagraphProp {
	t.ParaProp = &ParagraphProp{}
	return t.ParaProp
}

// Initialize Table Style Conditional Formatting Run Properties
func (t *Style) InitRunProperty() *RunProperty {
	t.RunProp = &RunProperty{}
	return t.RunProp
}

// Initialize Table Style Conditional Formatting Table Properties
func (t *Style) InitTableProp() *TableProp {
	t.TableProp = &TableProp{}
	return t.TableProp
}

// Initialize Table Style Conditional Formatting Table Row Properties
func (t *Style) InitRowProperty() *RowProperty {
	t.TableRowProp = &RowProperty{}
	return t.TableRowProp
}

// Initialize Table Style Conditional Formatting Table Cell Properties
func (t *Style) InitCellProperty() *CellProperty {
	t.TableCellProp = &CellProperty{}
	return t.TableCellProp
}

func (t *Style) AddTableStyleProperty(typ TblStyleOverrideType) *TableStyleProp {
	tsp := &TableStyleProp{
		Type: typ,
	}
	t.TableStylePr = append(t.TableStylePr, tsp)

	return tsp
}
