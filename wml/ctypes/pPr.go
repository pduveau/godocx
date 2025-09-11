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
	Style_v *CTString `xml:"pStyle,omitempty"`

	// 2. Keep Paragraph With Next Paragraph
	KeepNext_v *OnOff `xml:"keepNext,omitempty"`

	// 3. Keep All Lines On One Page
	KeepLines_v *OnOff `xml:"keepLines,omitempty"`

	// 4. Start Paragraph on Next Page
	PageBreakBefore_v *OnOff `xml:"pageBreakBefore,omitempty"`

	// 5. Text Frame Properties
	FrameProp_v *FrameProp `xml:"framePr,omitempty"`

	// 6. Allow First/Last Line to Display on a Separate Page
	WindowControl_v *OnOff `xml:"widowControl,omitempty"`

	// 7. Numbering Definition Instance Reference
	NumProp_v *NumProp `xml:"numPr,omitempty"`

	// 8. Suppress Line Numbers for Paragraph
	SuppressLineNmbrs_v *OnOff `xml:"suppressLineNumbers,omitempty"`

	// 9. Paragraph Borders
	Border_v *ParaBorder `xml:"pBdr,omitempty"`

	// 10. This element specifies the shading applied to the contents of the paragraph.
	Shading_v *Shading `xml:"shd,omitempty"`

	// 11. Set of Custom Tab Stops
	Tabs_v Tabs `xml:"tabs,omitempty"`

	// 12. Suppress Hyphenation for Paragraph
	SuppressAutoHyphens_v *OnOff `xml:"suppressAutoHyphens,omitempty"`

	// 13. Use East Asian Typography Rules for First and Last Character per Line
	Kinsoku_v *OnOff `xml:"kinsoku,omitempty"`

	// 14. Allow Line Breaking At Character Level
	WordWrap_v *OnOff `xml:"wordWrap,omitempty"`

	// 15. Allow Punctuation to Extent Past Text Extents
	OverflowPunct_v *OnOff `xml:"overflowPunct,omitempty"`

	// 16. Compress Punctuation at Start of a Line
	TopLinePunct_v *OnOff `xml:"topLinePunct,omitempty"`

	// 17. Automatically Adjust Spacing of Latin and East Asian Text
	AutoSpaceDE_v *OnOff `xml:"autoSpaceDE,omitempty"`

	// 18. Automatically Adjust Spacing of East Asian Text and Numbers
	AutoSpaceDN_v *OnOff `xml:"autoSpaceDN,omitempty"`

	// 19. Right to Left Paragraph Layout
	Bidi_v *OnOff `xml:"bidi,omitempty"`

	// 20. Automatically Adjust Right Indent When Using Document Grid
	AdjustRightInd_v *OnOff `xml:"adjustRightInd,omitempty"`

	// 21. Use Document Grid Settings for Inter-Line Paragraph Spacing
	SnapToGrid_v *OnOff `xml:"snapToGrid,omitempty"`

	// 22. Spacing Between Lines and Above/Below Paragraph
	Spacing_v *Spacing `xml:"spacing,omitempty"`

	// 23. Paragraph Indentation
	Indent_v *Indent `xml:"ind,omitempty"`

	// 24. Ignore Spacing Above and Below When Using Identical Styles
	CtxlSpacing_v *OnOff `xml:"contextualSpacing,omitempty"`

	// 25. Use Left/Right Indents as Inside/Outside Indents
	MirrorIndents_v *OnOff `xml:"mirrorIndents,omitempty"`

	// 26. Prevent Text Frames From Overlapping
	SuppressOverlap_v *OnOff `xml:"suppressOverlap,omitempty"`

	// 27. Paragraph Alignment
	Justification_v *GenSingleStrVal[stypes.Justification] `xml:"jc,omitempty"`

	// 28. Paragraph Text Flow Direction
	TextDirection_v *GenSingleStrVal[stypes.TextDirection] `xml:"textDirection,omitempty"`

	// 29. Vertical Character Alignment on Line
	TextAlignment_v *GenSingleStrVal[stypes.TextAlign] `xml:"textAlignment,omitempty"`

	// 30.Allow Surrounding Paragraphs to Tight Wrap to Text Box Contents
	TextboxTightWrap_v *GenSingleStrVal[stypes.TextboxTightWrap] `xml:"textboxTightWrap,omitempty"`

	// 31. Associated Outline Level
	OutlineLvl_v *DecimalNum `xml:"outlineLvl,omitempty"`

	// 32. Associated HTML div ID
	DivID_v *DecimalNum `xml:"divId,omitempty"`

	// 34. Paragraph Conditional Formatting
	ConfStyle_v *ConfStyle `xml:"cnfStyle,omitempty"`

	// 34. Run Properties for the Paragraph Mark
	RunProperty *RunProperty `xml:"rPr,omitempty"`

	// 35. Section Properties
	SectPr *SectionProp `xml:"sectPr,omitempty"`

	// 36. Revision Information for Paragraph Properties
	PPrChange_v *PPrChange `xml:"pPrChange,omitempty"`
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
	if pp.Style_v != nil {
		if err = pp.Style_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:pStyle"},
		}); err != nil {
			return fmt.Errorf("style: %w", err)
		}
	}

	bElems1 := []binElems{
		{pp.KeepNext_v, "w:keepNext"},               //2
		{pp.KeepLines_v, "w:keepLines"},             //3
		{pp.PageBreakBefore_v, "w:pageBreakBefore"}, //4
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
	if pp.FrameProp_v != nil {
		if err = pp.FrameProp_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("FrameProp: %w", err)
		}
	}

	// 6. WindowControl
	if pp.WindowControl_v != nil {
		if err = pp.WindowControl_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:widowControl"},
		}); err != nil {
			return fmt.Errorf("WindowControl: %w", err)
		}
	}

	// 7. NumProp
	if pp.NumProp_v != nil {
		if err = pp.NumProp_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("NumberingProperty: %w", err)
		}
	}

	// 8. SuppressLineNmbrs
	if pp.SuppressLineNmbrs_v != nil {
		if err = pp.SuppressLineNmbrs_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:suppressLineNumbers"},
		}); err != nil {
			return fmt.Errorf("SuppressLineNmbrs: %w", err)
		}
	}

	// 9.Border
	if pp.Border_v != nil {
		if err = pp.Border_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("Border: %w", err)
		}
	}

	// 10. Shading
	if pp.Shading_v != nil {
		if err = pp.Shading_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:shd"},
		}); err != nil {
			return fmt.Errorf("Shading: %w", err)
		}
	}

	// 11. Tabs
	if err = pp.Tabs_v.MarshalXML(e, xml.StartElement{}); err != nil {
		return fmt.Errorf("Tabs: %w", err)
	}

	bElems2 := []binElems{
		{pp.SuppressAutoHyphens_v, "w:suppressAutoHyphens"}, //12
		{pp.Kinsoku_v, "w:kinsoku"},                         //13
		{pp.WordWrap_v, "w:wordWrap"},                       //4
		{pp.OverflowPunct_v, "w:overflowPunct"},             //15
		{pp.TopLinePunct_v, "w:topLinePunct"},               //16
		{pp.AutoSpaceDE_v, "w:autoSpaceDE"},                 //17
		{pp.AutoSpaceDN_v, "w:autoSpaceDN"},                 //18
		{pp.Bidi_v, "w:bidi"},                               //19
		{pp.AdjustRightInd_v, "w:adjustRightInd"},           //20
		{pp.SnapToGrid_v, "w:snapToGrid"},                   //21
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
	if pp.Spacing_v != nil {
		if err = pp.Spacing_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("Spacing: %w", err)
		}
	}

	// 23. Indent
	if pp.Indent_v != nil {
		if err = pp.Indent_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("Indent: %w", err)
		}
	}

	bElems3 := []binElems{
		{pp.CtxlSpacing_v, "w:contextualSpacing"},   //24
		{pp.MirrorIndents_v, "w:mirrorIndents"},     //25
		{pp.SuppressOverlap_v, "w:suppressOverlap"}, //26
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
	if pp.Justification_v != nil {
		if err = pp.Justification_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:jc"},
		}); err != nil {
			return fmt.Errorf("justification: %w", err)
		}
	}

	// 28. TextDirection
	if pp.TextDirection_v != nil {
		if err = pp.TextDirection_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:textDirection"},
		}); err != nil {
			return fmt.Errorf("textDirection: %w", err)
		}
	}

	// 29. TextAlignment
	if pp.TextAlignment_v != nil {
		if err = pp.TextAlignment_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:textAlignment"},
		}); err != nil {
			return fmt.Errorf("textAlignment: %w", err)
		}
	}

	// 30. TextboxTightWrap
	if pp.TextboxTightWrap_v != nil {
		if err = pp.TextboxTightWrap_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:textboxTightWrap"},
		}); err != nil {
			return fmt.Errorf("textboxTightWrap: %w", err)
		}
	}

	// 31. OutlineLvl
	if pp.OutlineLvl_v != nil {
		if err = pp.OutlineLvl_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:outlineLvl"},
		}); err != nil {
			return fmt.Errorf("outlineLvl: %w", err)
		}
	}

	// 32. DivID
	if pp.DivID_v != nil {
		if err = pp.DivID_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:divId"},
		}); err != nil {
			return fmt.Errorf("divID: %w", err)
		}
	}

	//33. confStyle
	if pp.ConfStyle_v != nil {
		if err = pp.ConfStyle_v.MarshalXML(e, xml.StartElement{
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
	if pp.PPrChange_v != nil {
		if err = pp.PPrChange_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:pPrChange"},
		}); err != nil {
			return fmt.Errorf("pPrChange: %w", err)
		}
	}

	return e.EncodeToken(elem.End())
}

func (pp *ParagraphProp) NoMarshalling() bool {

	if pp.Style_v != nil || pp.KeepNext_v != nil || pp.KeepLines_v != nil || pp.PageBreakBefore_v != nil || pp.FrameProp_v != nil || pp.WindowControl_v != nil || pp.NumProp_v != nil ||
		pp.SuppressLineNmbrs_v != nil || pp.Border_v != nil || pp.Shading_v != nil || len(pp.Tabs_v.Tab) > 0 || pp.SuppressAutoHyphens_v != nil || pp.Kinsoku_v != nil ||
		pp.WordWrap_v != nil || pp.OverflowPunct_v != nil || pp.TopLinePunct_v != nil || pp.AutoSpaceDE_v != nil || pp.AutoSpaceDN_v != nil || pp.Bidi_v != nil ||
		pp.AdjustRightInd_v != nil || pp.SnapToGrid_v != nil || pp.Spacing_v != nil || pp.Indent_v != nil || pp.CtxlSpacing_v != nil || pp.MirrorIndents_v != nil ||
		pp.SuppressOverlap_v != nil || pp.Justification_v != nil || pp.TextDirection_v != nil || pp.TextAlignment_v != nil || pp.TextboxTightWrap_v != nil ||
		pp.OutlineLvl_v != nil || pp.DivID_v != nil || pp.RunProperty != nil || pp.SectPr != nil || pp.PPrChange_v != nil || pp.ConfStyle_v != nil {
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
func (pp *ParagraphProp) Spacing(before, after int64, line int, lineRule stypes.LineSpacingRule) *ParagraphProp {
	pp.Spacing_v = NewParagraphSpacing(before, after, line, lineRule)
	return pp
}

// Style sets the paragraph style.
//
// Parameters:
//   - value: A string representing the style value. It can be any valid style defined in the WordprocessingML specification.
func (pp *ParagraphProp) Style(value string) *ParagraphProp {
	pp.Style_v = NewCTString(value)
	return pp
}

// Justification sets the paragraph justification type.
//
// Parameters:
//   - value: A value of type stypes.Justification representing the justification type.
//     It can be one of the Justification type values defined in the stypes package.
func (pp *ParagraphProp) Justification(value stypes.Justification) *ParagraphProp {

	pp.Justification_v = NewGenSingleStrVal(value)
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
func (pp *ParagraphProp) Numbering(id int, level int) *ParagraphProp {
	if pp.NumProp_v == nil {
		pp.NumProp_v = &NumProp{}
	}
	pp.NumProp_v.NumID = NewDecimalNum(id)
	pp.NumProp_v.ILvl = NewDecimalNum(level)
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
func (pp *ParagraphProp) Indent(indentProp *Indent) *ParagraphProp {

	pp.Indent_v = indentProp
	return pp
}

// LangCheck set the language parameter
//
// Parameter:
//   - if a parameter is a string it will be used as the language
//   - if a parameter is a boolean it will be used to set the check (true) or nocheck (false)
//
// The two type parameters can be provide together only the last value of each type is keept
func (pp *ParagraphProp) LangCheck(check ...any) *ParagraphProp {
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
// - val: none or true set
// - val: false Unset

func (pp *ParagraphProp) KeepLines(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.KeepLines_v = &OnOff{}
	} else {
		if pp != nil {
			pp.KeepLines_v = nil
		}
	}
	return pp
}

// KeepNext set/unset the KeepNext parameter
//
// Paramter:
// - val: none or true set
// - val: false Unset

func (pp *ParagraphProp) KeepNext(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.KeepNext_v = &OnOff{}
	} else {
		if pp != nil {
			pp.KeepNext_v = nil
		}
	}
	return pp
}

// PageBreakBefore set/unset the PageBreakBefore parameter
//
// Paramter:
// - val: none or true set
// - val: false Unset

func (pp *ParagraphProp) PageBreakBefore(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.PageBreakBefore_v = &OnOff{}
	} else {
		if pp != nil {
			pp.PageBreakBefore_v = nil
		}
	}
	return pp
}

// SuppressAutoHyphens set/unset the SuppressAutoHyphens parameter
//
// Paramter:
// - val: none or true set
// - val: false Unset

func (pp *ParagraphProp) SuppressAutoHyphens(val ...bool) *ParagraphProp {
	if len(val) == 0 || val[0] {
		pp.SuppressAutoHyphens_v = &OnOff{}
	} else {
		if pp != nil {
			pp.SuppressAutoHyphens_v = nil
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
	pp.Tabs_v.Tab = append(pp.Tabs_v.Tab, Tab{
		Val:        val,
		Position:   position,
		LeaderChar: &leaderChar,
	})
	return pp
}

// <== PPrChange ends here ==>
