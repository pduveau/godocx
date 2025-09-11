package wml

import (
	"encoding/xml"
	"errors"
)

type OnOffAttr string

const (
	OnOffZero  OnOffAttr = "0"
	OnOffOne   OnOffAttr = "1"
	OnOffFalse OnOffAttr = "false"
	OnOffTrue  OnOffAttr = "true"
	OnOffOff   OnOffAttr = "off"
	OnOffOn    OnOffAttr = "on"
)

func OnOffValueFromStr(s string) (OnOffAttr, error) {
	switch s {
	case "0":
		return OnOffZero, nil
	case "1":
		return OnOffOne, nil
	case "false":
		return OnOffFalse, nil
	case "true":
		return OnOffTrue, nil
	case "off":
		return OnOffOff, nil
	case "on":
		return OnOffOn, nil
	default:
		return "", errors.New("invalid OnOffAttr string")
	}
}

func (d *OnOffAttr) UnmarshalXMLAttr(attr xml.Attr) error {
	val, err := OnOffValueFromStr(attr.Value)
	if err != nil {
		return err
	}

	*d = val

	return nil

}

func NewOnOff(value OnOffAttr) *OnOffAttr {
	return &value
}

// Optional Bool Element: Helper element that only has one attribute which is optional
type OnOff struct {
	Val *OnOffAttr `xml:"val,attr,omitempty"`
}

func OnOffFromBool(value bool) *OnOff {
	o := OnOffFalse
	if value {
		o = OnOffTrue
	}

	return &OnOff{
		Val: &o,
	}
}

func OnOffFromStr(value string) (*OnOff, error) {
	o, err := OnOffValueFromStr(value)
	if err != nil {
		return nil, err
	}
	return &OnOff{
		Val: &o,
	}, nil
}

func NewOnOffStruct(v ...OnOffAttr) *OnOff {
	if len(v) > 0 {
		return &OnOff{Val: NewOnOff(v[0])}
	}
	return &OnOff{}
}

// Disable sets the value to false and valexists true
func (n *OnOff) Disable() {
	o := OnOffFalse
	n.Val = &o
}

// MarshalXML implements the xml.Marshaler interface for the Bold type.
// It encodes the instance into XML using the "w:XMLName" element with a "w:val" attribute.
func (n OnOff) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if n.Val != nil { // Add val attribute only if the val exists
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "w:val"}, Value: string(*n.Val)})
	}

	err := e.EncodeToken(start)
	if err != nil {
		return err
	}
	return e.EncodeToken(xml.EndElement{Name: start.Name})
}
