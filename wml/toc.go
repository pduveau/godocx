package wml

import (
	"encoding/xml"
	"fmt"
)

type SdtDocPartObj struct {
	DocPartGallery *CTString `xml:"docPartGallery,omitempty"`
	DocPartUnique  *Empty    `xml:"docPartUnique,omitempty"`
}

// UnmarshalXML ...
func (s *SdtDocPartObj) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:docPartObj"

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	if s.DocPartGallery != nil {
		if err = s.DocPartGallery.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:docPartGallery"}}); err != nil {
			return err
		}
	}
	if s.DocPartUnique != nil {
		if err = s.DocPartUnique.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:docPartUnique"}}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

type SdtProperties struct {
	RPr        *RunProperty   `xml:"rPr,omitempty"`
	ID         *CTString      `xml:"id,omitempty"`
	DocPartObj *SdtDocPartObj `xml:"docPartObj,omitempty"`
}

func (s *SdtProperties) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:sdtPr"

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	if s.RPr != nil {
		if err = s.RPr.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}
	if s.ID != nil {
		if err = s.ID.MarshalXML(e, xml.StartElement{Name: xml.Name{Local: "w:id"}}); err != nil {
			return err
		}
	}
	if s.DocPartObj != nil {
		if err = s.DocPartObj.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

type SdtEndProperties struct {
	RPr *RunProperty `xml:"rPr,omitempty"`
}

// UnmarshalXML ...
func (s *SdtEndProperties) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:sdtEndPr"

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	if s.RPr != nil {
		if err = s.RPr.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

type SdtContent struct {
	P []Paragraph `xml:"p,omitempty"`
}

// UnmarshalXML ...
func (s *SdtContent) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:sdtContent"

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	for _, p := range s.P {
		if err = p.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

type Sdt struct {
	SdtPr      *SdtProperties    `xml:"sdtPr,omitempty"`
	SdtEndPr   *SdtEndProperties `xml:"sdtEndPr,omitempty"`
	SdtContent *SdtContent       `xml:"sdtContent,omitempty"`
}

// UnmarshalXML ...
func (s *Sdt) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "w:sdt"

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}

	if s.SdtPr != nil {
		if err = s.SdtPr.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}
	if s.SdtEndPr != nil {
		if err = s.SdtEndPr.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}
	if s.SdtContent != nil {
		if err = s.SdtContent.MarshalXML(e, xml.StartElement{}); err != nil {
			return err
		}
	}

	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

func NewTableOfContents(title, style, font, help string, fontsz uint64, maxLevel int) *Sdt {
	tocdef := fmt.Sprintf(` TOC \o "1-%d" \h \z \u `, maxLevel)

	sdt := Sdt{
		SdtPr: &SdtProperties{
			DocPartObj: &SdtDocPartObj{
				DocPartGallery: NewCTString("Table of Contents"),
				DocPartUnique:  &Empty{},
			},
		},
		SdtEndPr: &SdtEndProperties{
			RPr: &RunProperty{
				Fonts_v: &RunFonts{
					Ascii: font,
					HAnsi: font,
				},
				Size_v: NewFontSize(fontsz),
			},
		},
		SdtContent: &SdtContent{
			P: []Paragraph{
				{
					Property: &ParagraphProp{},
					Children: []ParagraphChild{
						{
							Run: &Run{
								Property: &RunProperty{},
								Children: []RunChild{
									{
										Text: &Text{Text: title},
									},
								},
							},
						},
					},
				},
				{
					Property: &ParagraphProp{},
					Children: []ParagraphChild{
						{
							Run: &Run{
								Property: &RunProperty{},
								Children: []RunChild{
									{
										FldChar: &FldChar{FldCharType: "begin"},
									},
								},
							},
						},
						{
							Run: &Run{
								Property: &RunProperty{},
								Children: []RunChild{
									{
										InstrText: RawTextFromString(tocdef),
									},
								},
							},
						},
						{
							Run: &Run{
								Property: &RunProperty{},
								Children: []RunChild{
									{
										FldChar: &FldChar{FldCharType: "separate"},
									},
								},
							},
						},
						{
							Run: &Run{
								Property: &RunProperty{
									Bold_v:   &OnOff{},
									BoldCS_v: &OnOff{},
								},
								Children: []RunChild{
									{
										Text: TextFromString(help),
									},
								},
							},
						},
						{
							Run: &Run{
								Property: &RunProperty{
									Bold_v:   &OnOff{},
									BoldCS_v: &OnOff{},
								},
								Children: []RunChild{
									{
										FldChar: &FldChar{FldCharType: "end"},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	if style != "" {
		sdt.SdtContent.P[0].Children[0].Run.Property.Style_v = NewCTString(style)
	}

	return &sdt
}
