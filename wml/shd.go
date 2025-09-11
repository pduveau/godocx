package wml

import (
	"encoding/xml"
	"errors"
)

// ShadingType represents the possible values for ShadingType Pattern in WordprocessingML.
type ShadingType string

// List of valid ShadingType values.
const (
	ShdRemove                ShadingType = ""
	ShdNil                   ShadingType = "nil"
	ShdClear                 ShadingType = "clear"
	ShdSolid                 ShadingType = "solid"
	ShdHorzStripe            ShadingType = "horzStripe"
	ShdVertStripe            ShadingType = "vertStripe"
	ShdReverseDiagStripe     ShadingType = "reverseDiagStripe"
	ShdDiagStripe            ShadingType = "diagStripe"
	ShdHorzCross             ShadingType = "horzCross"
	ShdDiagCross             ShadingType = "diagCross"
	ShdThinHorzStripe        ShadingType = "thinHorzStripe"
	ShdThinVertStripe        ShadingType = "thinVertStripe"
	ShdThinReverseDiagStripe ShadingType = "thinReverseDiagStripe"
	ShdThinDiagStripe        ShadingType = "thinDiagStripe"
	ShdThinHorzCross         ShadingType = "thinHorzCross"
	ShdThinDiagCross         ShadingType = "thinDiagCross"
	ShdPct5                  ShadingType = "pct5"
	ShdPct10                 ShadingType = "pct10"
	ShdPct12                 ShadingType = "pct12"
	ShdPct15                 ShadingType = "pct15"
	ShdPct20                 ShadingType = "pct20"
	ShdPct25                 ShadingType = "pct25"
	ShdPct30                 ShadingType = "pct30"
	ShdPct35                 ShadingType = "pct35"
	ShdPct37                 ShadingType = "pct37"
	ShdPct40                 ShadingType = "pct40"
	ShdPct45                 ShadingType = "pct45"
	ShdPct50                 ShadingType = "pct50"
	ShdPct55                 ShadingType = "pct55"
	ShdPct60                 ShadingType = "pct60"
	ShdPct62                 ShadingType = "pct62"
	ShdPct65                 ShadingType = "pct65"
	ShdPct70                 ShadingType = "pct70"
	ShdPct75                 ShadingType = "pct75"
	ShdPct80                 ShadingType = "pct80"
	ShdPct85                 ShadingType = "pct85"
	ShdPct87                 ShadingType = "pct87"
	ShdPct90                 ShadingType = "pct90"
	ShdPct95                 ShadingType = "pct95"
)

// ShdFromStr converts a string value to Shd.
func ShadingTypeFromStr(value string) (ShadingType, error) {
	switch value {
	case "nil":
		return ShdNil, nil
	case "clear":
		return ShdClear, nil
	case "solid":
		return ShdSolid, nil
	case "horzStripe":
		return ShdHorzStripe, nil
	case "vertStripe":
		return ShdVertStripe, nil
	case "reverseDiagStripe":
		return ShdReverseDiagStripe, nil
	case "diagStripe":
		return ShdDiagStripe, nil
	case "horzCross":
		return ShdHorzCross, nil
	case "diagCross":
		return ShdDiagCross, nil
	case "thinHorzStripe":
		return ShdThinHorzStripe, nil
	case "thinVertStripe":
		return ShdThinVertStripe, nil
	case "thinReverseDiagStripe":
		return ShdThinReverseDiagStripe, nil
	case "thinDiagStripe":
		return ShdThinDiagStripe, nil
	case "thinHorzCross":
		return ShdThinHorzCross, nil
	case "thinDiagCross":
		return ShdThinDiagCross, nil
	case "pct5":
		return ShdPct5, nil
	case "pct10":
		return ShdPct10, nil
	case "pct12":
		return ShdPct12, nil
	case "pct15":
		return ShdPct15, nil
	case "pct20":
		return ShdPct20, nil
	case "pct25":
		return ShdPct25, nil
	case "pct30":
		return ShdPct30, nil
	case "pct35":
		return ShdPct35, nil
	case "pct37":
		return ShdPct37, nil
	case "pct40":
		return ShdPct40, nil
	case "pct45":
		return ShdPct45, nil
	case "pct50":
		return ShdPct50, nil
	case "pct55":
		return ShdPct55, nil
	case "pct60":
		return ShdPct60, nil
	case "pct62":
		return ShdPct62, nil
	case "pct65":
		return ShdPct65, nil
	case "pct70":
		return ShdPct70, nil
	case "pct75":
		return ShdPct75, nil
	case "pct80":
		return ShdPct80, nil
	case "pct85":
		return ShdPct85, nil
	case "pct87":
		return ShdPct87, nil
	case "pct90":
		return ShdPct90, nil
	case "pct95":
		return ShdPct95, nil
	default:
		return "", errors.New("invalid shading value")
	}
}

// UnmarshalXMLAttr unmarshals an XML attribute into a Shd.
func (s *ShadingType) UnmarshalXMLAttr(attr xml.Attr) error {
	val, err := ShadingTypeFromStr(attr.Value)
	if err != nil {
		return err
	}

	*s = val

	return nil
}

// ShadingStruct represents the shading properties for a run in a WordprocessingML document.
type ShadingStruct struct {
	Val              ShadingType `xml:"val,attr"`
	Color_v          *string     `xml:"color,attr,omitempty"`
	ThemeColor_v     *ThemeColor `xml:"themeColor,attr,omitempty"`
	ThemeFill_v      *ThemeColor `xml:"themeFill,attr,omitempty"`
	ThemeTint_v      *string     `xml:"themeTint,attr,omitempty"`
	ThemeShade_v     *string     `xml:"themeShade,attr,omitempty"`
	Fill_v           *string     `xml:"fill,attr,omitempty"`
	ThemeFillTint_v  *string     `xml:"themeFillTint,attr,omitempty"`
	ThemeFillShade_v *string     `xml:"themeFillShade,attr,omitempty"`
}

func (s ShadingStruct) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:shd"
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:val"}, Value: string(s.Val)})

	if s.Color_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:color"}, Value: *s.Color_v})
	}
	if s.ThemeColor_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:themeColor"}, Value: string(*s.ThemeColor_v)})
	}
	if s.Fill_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:fill"}, Value: *s.Fill_v})
	}
	if s.ThemeFill_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:themeFill"}, Value: string(*s.ThemeFill_v)})
	}
	if s.ThemeTint_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:themeTint"}, Value: *s.ThemeTint_v})
	}
	if s.ThemeShade_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:themeShade"}, Value: *s.ThemeShade_v})
	}
	if s.ThemeFillTint_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:themeFillTint"}, Value: *s.ThemeFillTint_v})
	}
	if s.ThemeFillShade_v != nil {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:themeFillShade"}, Value: *s.ThemeFillShade_v})
	}

	return e.EncodeElement("", start)
}

// DefaultShading creates a new ShadingStruct with default values.
func DefaultShading() *ShadingStruct {
	color := "auto"
	fill := "FFFFFF"
	return &ShadingStruct{
		Val:     ShdClear,
		Color_v: &color,
		Fill_v:  &fill,
	}
}

// NewShading creates a new ShadingStruct.
func NewShading() *ShadingStruct {
	return DefaultShading()
}

// Color sets the color for the shading.
func (s *ShadingStruct) Color(color string) *ShadingStruct {
	s.Color_v = &color
	return s
}

// Fill sets the fill for the shading.
func (s *ShadingStruct) Fill(fill string) *ShadingStruct {
	s.Fill_v = &fill
	return s
}

// ShadingType sets the shading type for the shading.
func (s *ShadingStruct) ShadingType(shdType ShadingType) *ShadingStruct {
	s.Val = shdType
	return s
}

// ThemeColor sets the theme color for the shading.
func (s *ShadingStruct) ThemeColor(color ThemeColor) *ShadingStruct {
	s.ThemeColor_v = &color
	return s
}

// ThemeFill sets the theme fill for the shading.
func (s *ShadingStruct) ThemeFill(fill ThemeColor) *ShadingStruct {
	s.ThemeFill_v = &fill
	return s
}

// ThemeTint sets the theme tint for the shading.
func (s *ShadingStruct) ThemeTint(value string) *ShadingStruct {
	s.ThemeTint_v = &value
	return s
}

// ThemeShade sets the theme shade for the shading.
func (s *ShadingStruct) ThemeShade(value string) *ShadingStruct {
	s.ThemeShade_v = &value
	return s
}

// ThemeTint sets the theme tint for the shading.
func (s *ShadingStruct) ThemeFillTint(value string) *ShadingStruct {
	s.ThemeFillTint_v = &value
	return s
}

// ThemeShade sets the theme shade for the shading.
func (s *ShadingStruct) ThemeFillShade(value string) *ShadingStruct {
	s.ThemeFillShade_v = &value
	return s
}
