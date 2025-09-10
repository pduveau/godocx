package ctypes

import (
	"encoding/xml"
	"fmt"
	"strconv"

	"github.com/pduveau/godocx/wml/stypes"
)

// Numbering Level Associated Paragraph Properties
type ParagraphProp struct {
	// 1. This element specifies the style ID of the paragraph style which shall be used to format the contents of this paragraph.
	Style *CTString `xml:"pStyle,omitempty"`

	// 2. Keep Paragraph With Next Paragraph
	KeepNext *OnOff `xml:"keepNext,omitempty"`

	// 3. Keep All Lines On One Page
	KeepLines *OnOff `xml:"keepLines,omitempty"`

	// 4. Start Paragraph on Next Page
	PageBreakBefore *OnOff `xml:"pageBreakBefore,omitempty"`

	// 5. Text Frame Properties
	FrameProp *FrameProp `xml:"framePr,omitempty"`

	// 6. Allow First/Last Line to Display on a Separate Page
	WindowControl *OnOff `xml:"widowControl,omitempty"`

	// 7. Numbering Definition Instance Reference
	NumProp *NumProp `xml:"numPr,omitempty"`

	// 8. Suppress Line Numbers for Paragraph
	SuppressLineNmbrs *OnOff `xml:"suppressLineNumbers,omitempty"`

	// 9. Paragraph Borders
	Border *ParaBorder `xml:"pBdr,omitempty"`

	// 10. This element specifies the shading applied to the contents of the paragraph.
	Shading *Shading `xml:"shd,omitempty"`

	// 11. Set of Custom Tab Stops
	Tabs Tabs `xml:"tabs,omitempty"`

	// 12. Suppress Hyphenation for Paragraph
	SuppressAutoHyphens *OnOff `xml:"suppressAutoHyphens,omitempty"`

	// 13. Use East Asian Typography Rules for First and Last Character per Line
	Kinsoku *OnOff `xml:"kinsoku,omitempty"`

	// 14. Allow Line Breaking At Character Level
	WordWrap *OnOff `xml:"wordWrap,omitempty"`

	// 15. Allow Punctuation to Extent Past Text Extents
	OverflowPunct *OnOff `xml:"overflowPunct,omitempty"`

	// 16. Compress Punctuation at Start of a Line
	TopLinePunct *OnOff `xml:"topLinePunct,omitempty"`

	// 17. Automatically Adjust Spacing of Latin and East Asian Text
	AutoSpaceDE *OnOff `xml:"autoSpaceDE,omitempty"`

	// 18. Automatically Adjust Spacing of East Asian Text and Numbers
	AutoSpaceDN *OnOff `xml:"autoSpaceDN,omitempty"`

	// 19. Right to Left Paragraph Layout
	Bidi *OnOff `xml:"bidi,omitempty"`

	// 20. Automatically Adjust Right Indent When Using Document Grid
	AdjustRightInd *OnOff `xml:"adjustRightInd,omitempty"`

	// 21. Use Document Grid Settings for Inter-Line Paragraph Spacing
	SnapToGrid *OnOff `xml:"snapToGrid,omitempty"`

	// 22. Spacing Between Lines and Above/Below Paragraph
	Spacing *Spacing `xml:"spacing,omitempty"`

	// 23. Paragraph Indentation
	Indent *Indent `xml:"ind,omitempty"`

	// 24. Ignore Spacing Above and Below When Using Identical Styles
	CtxlSpacing *OnOff `xml:"contextualSpacing,omitempty"`

	// 25. Use Left/Right Indents as Inside/Outside Indents
	MirrorIndents *OnOff `xml:"mirrorIndents,omitempty"`

	// 26. Prevent Text Frames From Overlapping
	SuppressOverlap *OnOff `xml:"suppressOverlap,omitempty"`

	// 27. Paragraph Alignment
	Justification *GenSingleStrVal[stypes.Justification] `xml:"jc,omitempty"`

	// 28. Paragraph Text Flow Direction
	TextDirection *GenSingleStrVal[stypes.TextDirection] `xml:"textDirection,omitempty"`

	// 29. Vertical Character Alignment on Line
	TextAlignment *GenSingleStrVal[stypes.TextAlign] `xml:"textAlignment,omitempty"`

	// 30.Allow Surrounding Paragraphs to Tight Wrap to Text Box Contents
	TextboxTightWrap *GenSingleStrVal[stypes.TextboxTightWrap] `xml:"textboxTightWrap,omitempty"`

	// 31. Associated Outline Level
	OutlineLvl *DecimalNum `xml:"outlineLvl,omitempty"`

	// 32. Associated HTML div ID
	DivID *DecimalNum `xml:"divId,omitempty"`

	// 34. Paragraph Conditional Formatting
	ConfStyle *ConfStyle `xml:"cnfStyle,omitempty"`

	// 34. Run Properties for the Paragraph Mark
	RunProperty *RunProperty `xml:"rPr,omitempty"`

	// 35. Section Properties
	SectPr *SectionProp `xml:"sectPr,omitempty"`

	// 36. Revision Information for Paragraph Properties
	PPrChange *PPrChange `xml:"pPrChange,omitempty"`
}

type binElems struct {
	elem    *OnOff
	XMLName string
}

func (pp *ParagraphProp) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	if pp.NoMarshalling() {
		return nil
	}

	elem := xml.StartElement{Name: xml.Name{Local: "w:pPr"}}

	// Opening <w:pPr> element
	if err = e.EncodeToken(elem); err != nil {
		return err
	}

	// 1. PStyle
	if pp.Style != nil {
		if err = pp.Style.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:pStyle"},
		}); err != nil {
			return fmt.Errorf("style: %w", err)
		}
	}

	bElems1 := []binElems{
		{pp.KeepNext, "w:keepNext"},               //2
		{pp.KeepLines, "w:keepLines"},             //3
		{pp.PageBreakBefore, "w:pageBreakBefore"}, //4
	}

	for _, entry := range bElems1 {
		if entry.elem == nil {
			continue
		}
		if err = entry.elem.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: entry.XMLName},
		}); err != nil {
			return fmt.Errorf("error in marshaling paragraph property `%s`: %w", entry.XMLName, err)
		}
	}

	// 5. FrameProp
	if pp.FrameProp != nil {
		if err = pp.FrameProp.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("FrameProp: %w", err)
		}
	}

	// 6. WindowControl
	if pp.WindowControl != nil {
		if err = pp.WindowControl.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:widowControl"},
		}); err != nil {
			return fmt.Errorf("WindowControl: %w", err)
		}
	}

	// 7. NumProp
	if pp.NumProp != nil {
		if err = pp.NumProp.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("NumberingProperty: %w", err)
		}
	}

	// 8. SuppressLineNmbrs
	if pp.SuppressLineNmbrs != nil {
		if err = pp.SuppressLineNmbrs.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:suppressLineNumbers"},
		}); err != nil {
			return fmt.Errorf("SuppressLineNmbrs: %w", err)
		}
	}

	// 9.Border
	if pp.Border != nil {
		if err = pp.Border.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("Border: %w", err)
		}
	}

	// 10. Shading
	if pp.Shading != nil {
		if err = pp.Shading.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:shd"},
		}); err != nil {
			return fmt.Errorf("Shading: %w", err)
		}
	}

	// 11. Tabs
	if err = pp.Tabs.MarshalXML(e, xml.StartElement{}); err != nil {
		return fmt.Errorf("Tabs: %w", err)
	}

	bElems2 := []binElems{
		{pp.SuppressAutoHyphens, "w:suppressAutoHyphens"}, //12
		{pp.Kinsoku, "w:kinsoku"},                         //13
		{pp.WordWrap, "w:wordWrap"},                       //4
		{pp.OverflowPunct, "w:overflowPunct"},             //15
		{pp.TopLinePunct, "w:topLinePunct"},               //16
		{pp.AutoSpaceDE, "w:autoSpaceDE"},                 //17
		{pp.AutoSpaceDN, "w:autoSpaceDN"},                 //18
		{pp.Bidi, "w:bidi"},                               //19
		{pp.AdjustRightInd, "w:adjustRightInd"},           //20
		{pp.SnapToGrid, "w:snapToGrid"},                   //21
	}

	for _, entry := range bElems2 {
		if entry.elem == nil {
			continue
		}
		if err = entry.elem.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: entry.XMLName},
		}); err != nil {
			return fmt.Errorf("error in marshaling paragraph property `%s`: %w", entry.XMLName, err)
		}
	}

	// 22. Spacing
	if pp.Spacing != nil {
		if err = pp.Spacing.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("Spacing: %w", err)
		}
	}

	// 23. Indent
	if pp.Indent != nil {
		if err = pp.Indent.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("Indent: %w", err)
		}
	}

	bElems3 := []binElems{
		{pp.CtxlSpacing, "w:contextualSpacing"},   //24
		{pp.MirrorIndents, "w:mirrorIndents"},     //25
		{pp.SuppressOverlap, "w:suppressOverlap"}, //26
	}

	for _, entry := range bElems3 {
		if entry.elem == nil {
			continue
		}
		if err = entry.elem.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: entry.XMLName},
		}); err != nil {
			return fmt.Errorf("error in marshaling paragraph property `%s`: %w", entry.XMLName, err)
		}
	}

	// 27. Justification
	if pp.Justification != nil {
		if err = pp.Justification.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:jc"},
		}); err != nil {
			return fmt.Errorf("justification: %w", err)
		}
	}

	// 28. TextDirection
	if pp.TextDirection != nil {
		if err = pp.TextDirection.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:textDirection"},
		}); err != nil {
			return fmt.Errorf("textDirection: %w", err)
		}
	}

	// 29. TextAlignment
	if pp.TextAlignment != nil {
		if err = pp.TextAlignment.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:textAlignment"},
		}); err != nil {
			return fmt.Errorf("textAlignment: %w", err)
		}
	}

	// 30. TextboxTightWrap
	if pp.TextboxTightWrap != nil {
		if err = pp.TextboxTightWrap.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:textboxTightWrap"},
		}); err != nil {
			return fmt.Errorf("textboxTightWrap: %w", err)
		}
	}

	// 31. OutlineLvl
	if pp.OutlineLvl != nil {
		if err = pp.OutlineLvl.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:outlineLvl"},
		}); err != nil {
			return fmt.Errorf("outlineLvl: %w", err)
		}
	}

	// 32. DivID
	if pp.DivID != nil {
		if err = pp.DivID.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:divId"},
		}); err != nil {
			return fmt.Errorf("divID: %w", err)
		}
	}

	//33. confStyle
	if pp.ConfStyle != nil {
		if err = pp.ConfStyle.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cnfStyle"},
		}); err != nil {
			return fmt.Errorf("pPrChange: %w", err)
		}
	}

	// 34. RunProperty
	if pp.RunProperty != nil {
		propsElement := xml.StartElement{Name: xml.Name{Local: "w:rPr"}}
		if err = e.EncodeElement(pp.RunProperty, propsElement); err != nil {
			return err
		}
	}

	//35. SectPr
	if pp.SectPr != nil {
		if err = pp.SectPr.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:sectPr"},
		}); err != nil {
			return fmt.Errorf("pPrChange: %w", err)
		}
	}

	//36. PPrChange
	if pp.PPrChange != nil {
		if err = pp.PPrChange.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:pPrChange"},
		}); err != nil {
			return fmt.Errorf("pPrChange: %w", err)
		}
	}

	return e.EncodeToken(elem.End())
}

func (pp *ParagraphProp) NoMarshalling() bool {

	if pp.Style != nil || pp.KeepNext != nil || pp.KeepLines != nil || pp.PageBreakBefore != nil || pp.FrameProp != nil || pp.WindowControl != nil || pp.NumProp != nil ||
		pp.SuppressLineNmbrs != nil || pp.Border != nil || pp.Shading != nil || len(pp.Tabs.Tab) > 0 || pp.SuppressAutoHyphens != nil || pp.Kinsoku != nil ||
		pp.WordWrap != nil || pp.OverflowPunct != nil || pp.TopLinePunct != nil || pp.AutoSpaceDE != nil || pp.AutoSpaceDN != nil || pp.Bidi != nil ||
		pp.AdjustRightInd != nil || pp.SnapToGrid != nil || pp.Spacing != nil || pp.Indent != nil || pp.CtxlSpacing != nil || pp.MirrorIndents != nil ||
		pp.SuppressOverlap != nil || pp.Justification != nil || pp.TextDirection != nil || pp.TextAlignment != nil || pp.TextboxTightWrap != nil ||
		pp.OutlineLvl != nil || pp.DivID != nil || pp.RunProperty != nil || pp.SectPr != nil || pp.PPrChange != nil || pp.ConfStyle != nil {
		return false
	}

	return true
}

// DefaultParagraphStyle creates the default ParagraphStyle with the value "Normal".
func DefaultParagraphStyle() *CTString {
	return &CTString{Val: "Normal"}
}

// <== ParaProp ends here ==>

// Revision Information for Paragraph Properties
type PPrChange struct {
	ID       int            `xml:"id,attr"`
	Author   string         `xml:"author,attr"`
	Date     *string        `xml:"date,attr,omitempty"`
	ParaProp *ParagraphProp `xml:"pPr"`
}

func (p PPrChange) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:pPrChange"

	start.Attr = []xml.Attr{
		{Name: xml.Name{Local: "id"}, Value: strconv.Itoa(p.ID)},
		{Name: xml.Name{Local: "author"}, Value: p.Author},
	}

	if p.Date != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "date"}, Value: *p.Date})
	}

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	if p.ParaProp != nil {
		if err := p.ParaProp.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:pPr"},
		}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})

}

/*
@param before: Spacing Above Paragraph in twips
@param after: Spacing Below Paragraph in twips
*/
func (pp *ParagraphProp) SetSpacing(before, after int64, line int, lineRule stypes.LineSpacingRule) *ParagraphProp {
	pp.Spacing = NewParagraphSpacing(before, after, line, lineRule)
	return pp
}

// Style sets the paragraph style.
//
// Parameters:
//   - value: A string representing the style value. It can be any valid style defined in the WordprocessingML specification.
func (pp *ParagraphProp) SetStyle(value string) *ParagraphProp {
	pp.Style = NewCTString(value)
	return pp
}

// Justification sets the paragraph justification type.
//
// Parameters:
//   - value: A value of type stypes.Justification representing the justification type.
//     It can be one of the Justification type values defined in the stypes package.
func (pp *ParagraphProp) SetJustification(value stypes.Justification) *ParagraphProp {

	pp.Justification = NewGenSingleStrVal(value)
	return pp
}

// Numbering sets the paragraph numbering properties.
//
// This function assigns a numbering definition ID and a level to the paragraph,
// which affects how numbering is displayed in the document.
//
// Parameters:
//   - id: An integer representing the numbering definition ID.
//   - level: An integer representing the level within the numbering definition.
func (pp *ParagraphProp) SetNumbering(id int, level int) *ParagraphProp {
	if pp.NumProp == nil {
		pp.NumProp = &NumProp{}
	}
	pp.NumProp.NumID = NewDecimalNum(id)
	pp.NumProp.ILvl = NewDecimalNum(level)
	return pp
}

// Indent sets the paragraph indentation properties.
//
// This function assigns an indent definition to the paragraph,
// which affects how exactly the paragraph is going to be indented.
//
// Parameters:
//   - indentProp: A Indent instance pointer representing exact indentation
//     measurements to use.
func (pp *ParagraphProp) SetIndent(indentProp *Indent) *ParagraphProp {

	pp.Indent = indentProp
	return pp
}

// LangCheck set the language parameter
//
// Parameter:
//   - if a parameter is a string it will be used as the language
//   - if a parameter is a boolean it will be used to set the check (true) or nocheck (false)
//
// The two type parameters can be provide together only the last value of each type is keept
func (pp *ParagraphProp) SetLangCheck(check ...any) *ParagraphProp {
	if pp.RunProperty == nil {
		pp.RunProperty = &RunProperty{}
	}

	var lang *Lang
	var lang_set bool
	var nogrammar *OnOff = &OnOff{}

	for _, c := range check {
		switch v := c.(type) {
		case bool:
			if v {
				nogrammar = nil
			}
		case string:
			lang_set = true
			if v != "" {
				nogrammar = nil
				lang = &Lang{Val: stypes.NewString(v)}
			}
		}
	}

	if lang_set {
		pp.RunProperty.Lang = lang
	}
	pp.RunProperty.NoGrammar = nogrammar

	return pp
}

// KeepLines set/unset the KeepLines parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (pp *ParagraphProp) SetKeepLines(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.KeepLines = &OnOff{}
	} else {
		if pp != nil {
			pp.KeepLines = nil
		}
	}
	return pp
}

// KeepNext set/unset the KeepNext parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (pp *ParagraphProp) SetKeepNext(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.KeepNext = &OnOff{}
	} else {
		if pp != nil {
			pp.KeepNext = nil
		}
	}
	return pp
}

// PageBreakBefore set/unset the PageBreakBefore parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (pp *ParagraphProp) SetPageBreakBefore(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.PageBreakBefore = &OnOff{}
	} else {
		if pp != nil {
			pp.PageBreakBefore = nil
		}
	}
	return pp
}

// SuppressAutoHyphens set/unset the SuppressAutoHyphens parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (pp *ParagraphProp) SetSuppressAutoHyphens(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.SuppressAutoHyphens = &OnOff{}
	} else {
		if pp != nil {
			pp.SuppressAutoHyphens = nil
		}
	}
	return pp
}

// AddTab add the tabulations to the paragraph proprety
//
// Parameters:
// - tab is a tab definition
//
// Returns:
// - pointer to the paragraph
func (pp *ParagraphProp) AddTab(val stypes.CustTabStop, position int, leaderChar stypes.CustLeadChar) *ParagraphProp {
	pp.Tabs.Tab = append(pp.Tabs.Tab, Tab{
		Val:        val,
		Position:   position,
		LeaderChar: &leaderChar,
	})
	return pp
}

// <== PPrChange ends here ==>
