package wml

import (
	"encoding/xml"
	"fmt"
)

// RunProperty represents the properties of a run of text within a paragraph.
type RunProperty struct {
	//1. Referenced Character Style
	Style_v *CTString `xml:"rStyle,omitempty"`

	//2. Run Fonts
	Fonts_v *RunFonts `xml:"rFonts,omitempty"`

	//3. Bold
	Bold_v *OnOff `xml:"b,omitempty"`

	//4.Complex Script Bold
	BoldCS_v *OnOff `xml:"bCs,omitempty"`

	// 5.Italics
	Italic_v *OnOff `xml:"i,omitempty"`

	//6.Complex Script Italics
	ItalicCS_v *OnOff `xml:"iCs,omitempty"`

	//7.Display All Characters As Capital Letters
	Caps_v *OnOff `xml:"caps,omitempty"`

	//8.Small Caps
	SmallCaps_v *OnOff `xml:"smallCaps,omitempty"`

	//9.Single Strikethrough
	Strike_v *OnOff `xml:"strike,omitempty"`

	//10.Double Strikethrough
	DoubleStrike_v *OnOff `xml:"dstrike,omitempty"`

	//11.Display Character Outline
	Outline_v *OnOff `xml:"outline,omitempty"`

	//12.Shadow
	Shadow_v *OnOff `xml:"shadow,omitempty"`

	//13.Embossing
	Emboss_v *OnOff `xml:"emboss,omitempty"`

	//14.Imprinting
	Imprint_v *OnOff `xml:"imprint,omitempty"`

	//15.Do Not Check Spelling or Grammar
	NoGrammar_v *OnOff `xml:"noProof,omitempty"`

	//16.Use Document Grid Settings For Inter-Character Spacing
	SnapToGrid_v *OnOff `xml:"snapToGrid,omitempty"`

	//17.Hidden Text
	Vanish_v *OnOff `xml:"vanish,omitempty"`

	//18.Web Hidden Text
	WebHidden_v *OnOff `xml:"webHidden,omitempty"`

	//19.Run Content Color
	Color_v *Color `xml:"color,omitempty"`

	//20. Character Spacing Adjustment
	Spacing_v *DecimalNum `xml:"spacing,omitempty"`

	//21.Expanded/Compressed Text
	ExpaComp_v *ExpaComp `xml:"w,omitempty"`

	//22.Font Kerning
	Kern_v *Uint64Elem `xml:"kern,omitempty"`

	//23. Vertically Raised or Lowered Text
	Position_v *DecimalNum `xml:"position,omitempty"`

	//24.Font Size
	Size_v *FontSize `xml:"sz,omitempty"`

	//25.Complex Script Font Size
	SizeCs_v *FontSizeCS `xml:"szCs,omitempty"`

	//26.Text Highlighting
	Highlight_v *CTString `xml:"highlight,omitempty"`

	//27.Underline
	Underline_v *GenSingleStrVal[Underline] `xml:"u,omitempty"`

	//28.Animated Text Effect
	Effect_v *Effect `xml:"effect,omitempty"`

	//29.Text Border
	Border_v *Border `xml:"bdr,omitempty"`

	//30.Run Shading
	Shading_v *ShadingStruct `xml:"shd,omitempty"`

	//31.Manual Run Width
	FitText_v *FitText `xml:"fitText,omitempty"`

	//32.Subscript/Superscript Text
	VertAlign_v *GenSingleStrVal[VerticalAlignRun] `xml:"vertAlign,omitempty"`

	//33.Right To Left Text
	RightToLeft_v *OnOff `xml:"rtl,omitempty"`

	//34.Use Complex Script Formatting on Run
	CSFormat_v *OnOff `xml:"cs,omitempty"`

	//35.Emphasis Mark
	Em_v *GenSingleStrVal[Em] `xml:"em,omitempty"`

	//36.Languages for Run Content
	Lang_v *Lang `xml:"lang,omitempty"`

	//37.East Asian Typography Settings
	EALayout_v *EALayout `xml:"eastAsianLayout,omitempty"`

	//38.Paragraph Mark Is Always Hidden
	SpecVanish_v *OnOff `xml:"specVanish,omitempty"`

	//39.Office Open XML Math
	OMath_v *OnOff `xml:"oMath,omitempty"`
}

// NewRunProperty creates a new RunProperty with default values.
func NewRunProperty() RunProperty {
	return RunProperty{}
}

type optBoolElems struct {
	elem    *OnOff
	XMLName string
}

// MarshalXML marshals RunProperty to XML.
func (rp RunProperty) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if rp.NoMarshalling() {
		return nil
	}

	start.Name.Local = "w:rPr"
	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	// 1. Referenced Character Style
	if rp.Style_v != nil {
		if err = rp.Style_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:rStyle"},
		}); err != nil {
			return fmt.Errorf("style: %w", err)
		}
	}

	//2.Run Fonts
	if rp.Fonts_v != nil {
		if err = rp.Fonts_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("fonts: %w", err)
		}
	}

	set1 := []optBoolElems{
		{rp.Bold_v, "w:b"},                //3.Bold
		{rp.BoldCS_v, "w:bCs"},            //4.Complex Script Bold
		{rp.Italic_v, "w:i"},              //5.Italics
		{rp.ItalicCS_v, "w:iCs"},          //6.Complex Script Italics
		{rp.Caps_v, "w:caps"},             //7.Display All Characters As Capital Letters
		{rp.SmallCaps_v, "w:smallCaps"},   //8.Small Caps
		{rp.Strike_v, "w:strike"},         //9.Single Strikethrough
		{rp.DoubleStrike_v, "w:dstrike"},  //10.Double Strikethrough
		{rp.Outline_v, "w:outline"},       //11.Display Character Outline
		{rp.Shadow_v, "w:shadow"},         //12.Shadow
		{rp.Emboss_v, "w:emboss"},         //13.Embossing
		{rp.Imprint_v, "w:imprint"},       //14.Imprinting
		{rp.NoGrammar_v, "w:noProof"},     //15.Do Not Check Spelling or Grammar
		{rp.SnapToGrid_v, "w:snapToGrid"}, //16.Use Document Grid Settings For Inter-Character Spacing
		{rp.Vanish_v, "w:vanish"},         //17.Hidden Text
		{rp.WebHidden_v, "w:webHidden"},   //18.Web Hidden Text
	}

	for _, entry := range set1 {
		if entry.elem == nil {
			continue
		}
		if err = entry.elem.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: entry.XMLName},
		}); err != nil {
			return fmt.Errorf("error in marshaling run property `%s`: %w", entry.XMLName, err)
		}
	}

	//19.Run Content Color
	if rp.Color_v != nil {
		if err = rp.Color_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("color: %w", err)
		}
	}

	//20. Character Spacing Adjustment
	if rp.Spacing_v != nil {
		if err = rp.Spacing_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:spacing"},
		}); err != nil {
			return fmt.Errorf("spacing: %w", err)
		}
	}

	//21.Expanded/Compressed Text
	if rp.ExpaComp_v != nil {
		if err = rp.ExpaComp_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:w"},
		}); err != nil {
			return fmt.Errorf("expand/compression text: %w", err)
		}
	}

	//22.Font Kerning
	if rp.Kern_v != nil {
		if err = rp.Kern_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:kern"},
		}); err != nil {
			return fmt.Errorf("kern: %w", err)
		}
	}

	//23. Vertically Raised or Lowered Text
	if rp.Position_v != nil {
		if err = rp.Position_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:position"},
		}); err != nil {
			return fmt.Errorf("position: %w", err)
		}
	}

	//24.Font Size
	if rp.Size_v != nil {
		if err = rp.Size_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("size: %w", err)
		}
	}

	//25.Complex Script Font Size
	if rp.SizeCs_v != nil {
		if err = rp.SizeCs_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("size complex script: %w", err)
		}
	}

	//26.Text Highlighting
	if rp.Highlight_v != nil {
		if err = rp.Highlight_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:highlight"},
		}); err != nil {
			return fmt.Errorf("highlight: %w", err)
		}
	}

	//27.Underline
	if rp.Underline_v != nil {
		if err = rp.Underline_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:u"},
		}); err != nil {
			return fmt.Errorf("underline: %w", err)
		}
	}

	//28.Animated Text Effect
	if rp.Effect_v != nil {
		if err = rp.Effect_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:effect"},
		}); err != nil {
			return fmt.Errorf("effect: %w", err)
		}
	}

	//29.Text Border
	if rp.Border_v != nil {
		if err = rp.Border_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:bdr"},
		}); err != nil {
			return fmt.Errorf("border: %w", err)
		}
	}

	//30.Run Shading
	if rp.Shading_v != nil {
		if err = rp.Shading_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("shading: %w", err)
		}
	}

	//31.Manual Run Width
	if rp.FitText_v != nil {
		if err = rp.FitText_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("fit text: %w", err)
		}
	}

	//32.Subscript/Superscript Text
	if rp.VertAlign_v != nil {
		if err = rp.VertAlign_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:vertAlign"},
		}); err != nil {
			return fmt.Errorf("vertical align: %w", err)
		}
	}

	//33.Right To Left Text
	if rp.RightToLeft_v != nil {
		if err = rp.RightToLeft_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:rtl"},
		}); err != nil {
			return fmt.Errorf("error in marshaling run property `%s`: %w", "RightToLeft", err)
		}
	}

	//34.Use Complex Script Formatting on Run
	if rp.CSFormat_v != nil {
		if err = rp.CSFormat_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:cs"},
		}); err != nil {
			return fmt.Errorf("error in marshaling run property `%s`: %w", "CSFormat", err)
		}
	}

	//35.Emphasis Mark
	if rp.Em_v != nil {
		if err = rp.Em_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:em"},
		}); err != nil {
			return fmt.Errorf("emphasis mark: %w", err)
		}
	}

	//36.Languages for Run Content
	if rp.Lang_v != nil {
		if err = rp.Lang_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("languages for Run Content: %w", err)
		}
	}

	//37.East Asian Typography Settings
	if rp.EALayout_v != nil {
		if err = rp.EALayout_v.MarshalXML(e, xml.StartElement{}); err != nil {
			return fmt.Errorf("east Asian Typography Settings: %w", err)
		}
	}

	//38.Paragraph Mark Is Always Hidden
	if rp.SpecVanish_v != nil {
		if err = rp.SpecVanish_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:specVanish"},
		}); err != nil {
			return fmt.Errorf("error in marshaling run property `%s`: %w", "specVanish", err)
		}
	}

	//39.Office Open XML Math
	if rp.OMath_v != nil {
		if err = rp.OMath_v.MarshalXML(e, xml.StartElement{
			Name: xml.Name{Local: "w:oMath"},
		}); err != nil {
			return fmt.Errorf("error in marshaling run property `%s`: %w", "oMath", err)
		}
	}

	return e.EncodeToken(start.End())
}

// MarshalXML marshals RunProperty to XML.
func (rp RunProperty) NoMarshalling() bool {

	if rp.Style_v != nil || rp.Fonts_v != nil || rp.Bold_v != nil || rp.BoldCS_v != nil || rp.Italic_v != nil || rp.ItalicCS_v != nil || rp.Caps_v != nil || rp.SmallCaps_v != nil ||
		rp.Strike_v != nil || rp.DoubleStrike_v != nil || rp.Outline_v != nil || rp.Shadow_v != nil || rp.Emboss_v != nil || rp.Imprint_v != nil || rp.NoGrammar_v != nil ||
		rp.SnapToGrid_v != nil || rp.Vanish_v != nil || rp.WebHidden_v != nil || rp.Color_v != nil || rp.Spacing_v != nil || rp.ExpaComp_v != nil || rp.Kern_v != nil ||
		rp.Position_v != nil || rp.Size_v != nil || rp.SizeCs_v != nil || rp.Highlight_v != nil || rp.Underline_v != nil || rp.Effect_v != nil || rp.Border_v != nil ||
		rp.Shading_v != nil || rp.FitText_v != nil || rp.VertAlign_v != nil || rp.RightToLeft_v != nil || rp.CSFormat_v != nil || rp.Em_v != nil || rp.Lang_v != nil ||
		rp.EALayout_v != nil || rp.SpecVanish_v != nil || rp.OMath_v != nil {
		return false
	}

	return true
}

// Sets the color of the Run.
// Parameters:
//   - colorCode: A string representing the color code (e.g., "FF0000" for red).
//
// Returns:
//   - *Run: The modified Run instance with the updated color.
//
// an empty string removes the parameter
func (rp *RunProperty) Color(colorCode string) *RunProperty {
	if colorCode != "" {
		rp.Color_v = NewColor(colorCode)
	} else {
		rp.Color_v = nil
	}
	return rp
}

// Sets the size of the Run.
// Parameters:
//   - size: An integer representing the font size.
//
// Returns:
//   - *Run: The modified Run instance with the updated size.
//
// a zero (0) removes the parameter
func (rp *RunProperty) Size(size uint64) *RunProperty {
	if size > 0 {
		rp.Size_v = NewFontSize(size)
	} else {
		rp.Size_v = nil
	}
	return rp
}

// Font sets the font for the run.
// an empty string removes the parameter
func (rp *RunProperty) Font(font string) *RunProperty {
	if font == "" {
		rp.Fonts_v = nil
		return rp
	}

	if rp.Fonts_v == nil {
		rp.Fonts_v = &RunFonts{}
	}

	rp.Fonts_v.Ascii = font
	rp.Fonts_v.HAnsi = font
	return rp
}

// Shading sets the shading properties (type, color, fill) for the run
// ShdRemove removes the parameter
func (rp *RunProperty) Shading(shdType ShadingType, color, fill string) *RunProperty {
	if shdType != ShdRemove {
		rp.Shading_v = NewShading().ShadingType(shdType).Color(color).Fill(fill)
	} else {
		rp.Shading_v = nil
	}
	return rp
}

// AddHighlight sets the highlight color for the run.
// false removes the parameter
func (rp *RunProperty) Highlight(color string) *RunProperty {
	if color != "" {
		rp.Highlight_v = NewCTString(color)
	} else {
		rp.Highlight_v = nil
	}
	return rp
}

// AddBold enables bold formatting for the run.
// false removes the parameter
func (rp *RunProperty) Bold(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Bold_v = NewOnOffStruct()
	} else {
		rp.Bold_v = nil
	}
	return rp
}

// Italic enables or disables italic formatting for the run.
// false removes the parameter
func (rp *RunProperty) Italic(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Italic_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Italic_v = nil
	}
	return rp
}

// Specifies that the contents of this run shall be displayed with a single horizontal line through the center of the line.
// false removes the parameter
func (rp *RunProperty) Strike(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Strike_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Strike_v = nil
	}
	return rp
}

// Specifies that the contents of this run shall be displayed with two horizontal lines through each character displayed on the line
// false removes the parameter
func (rp *RunProperty) DoubleStrike(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.DoubleStrike_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.DoubleStrike_v = nil
	}
	return rp
}

// Display All Characters As Capital Letters
// Any lowercase characters in this text run shall be formatted for display only as their capital letter character equivalents
// false removes the parameter
func (rp *RunProperty) Caps(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Caps_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Caps_v = nil
	}
	return rp
}

// Specifies that all small letter characters in this text run shall be formatted for display only as their capital letter character equivalents
// false removes the parameter
func (rp *RunProperty) SmallCaps(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.SmallCaps_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.SmallCaps_v = nil
	}
	return rp
}

// Outline enables or disables outline formatting for the run.
// false removes the parameter
func (rp *RunProperty) Outline(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Outline_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Outline_v = nil
	}
	return rp
}

// Shadow enables or disables shadow formatting for the run.
// false removes the parameter
func (rp *RunProperty) Shadow(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Shadow_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Shadow_v = nil
	}
	return rp
}

// Emboss enables or disables embossing formatting for the run.
// false removes the parameter
func (rp *RunProperty) Emboss(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Emboss_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Emboss_v = nil
	}
	return rp
}

// Imprint enables or disables imprint formatting for the run.
// false removes the parameter
func (rp *RunProperty) Imprint(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Imprint_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Imprint_v = nil
	}
	return rp
}

// Do Not Check Spelling or Grammar
// false removes the parameter
func (rp *RunProperty) NoGrammar(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.NoGrammar_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.NoGrammar_v = nil
	}
	return rp
}

// Use Document Grid Settings For Inter-Character Spacing
// false removes the parameter
func (rp *RunProperty) SnapToGrid(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.SnapToGrid_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.SnapToGrid_v = nil
	}
	return rp
}

// Hidden Text
// false removes the parameter
func (rp *RunProperty) HideText(value ...bool) *RunProperty {
	if len(value) == 0 || value[0] {
		rp.Vanish_v = NewOnOffStruct(OnOffTrue)
	} else {
		rp.Vanish_v = nil
	}
	return rp
}

// Spacing sets the spacing between characters in the run.
// a number less than 1 remove the parameter
func (rp *RunProperty) Spacing(value int) *RunProperty {
	if value > 0 {
		rp.Spacing_v = NewDecimalNum(value)
	} else {
		rp.Spacing_v = nil
	}
	return rp
}

// Underline sets the underline style for the run.
// UndelineRemove removes the parameter
func (rp *RunProperty) Underline(value Underline) *RunProperty {
	if value == UnderlineRemove {
		rp.Underline_v = nil
	} else {
		rp.Underline_v = NewGenSingleStrVal(value)
	}
	return rp
}

// Style sets the style of the run.
// An empty string removes the parameter
func (rp *RunProperty) Style(value string) *RunProperty {
	if value != "" {
		rp.Style_v = NewRunStyle(value)
	} else {
		rp.Style_v = nil
	}
	return rp
}

// SetVerticalAlign sets the vertical alignment for the run text.
//
// Parameter: A value from the VerticalAlignRun type indicating the desired vertical alignment. One of:
//
//		VerticalAlignRunBaseline, VerticalAlignRunSuperscript, VerticalAlignRunSubscript
//	 VerticalAlignRunRemove removes the parameter
//
// Returns: The modified Run instance with the updated vertical alignment.
func (rp *RunProperty) VerticalAlign(value VerticalAlignRun) *RunProperty {
	if value == VerticalAlignRunRemove {
		rp.VertAlign_v = nil
	} else {
		rp.VertAlign_v = NewGenSingleStrVal(value)
	}
	return rp
}
