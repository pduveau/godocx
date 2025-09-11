package wml

import (
	"encoding/xml"
	"errors"
)

type TableWidthType string

const (
	TableWidthDxa         TableWidthType = "dxa"  //Width in Twentieths of a Point
	TableWidthAuto        TableWidthType = "auto" //Automatically Determined Width
	TableWidthPct         TableWidthType = "pct"  //Width in Fiftieths of a Percent
	TableWidthNil         TableWidthType = "nil"  //No Width
	TableWidthUnsupported TableWidthType = ""
)

func TableWidthFromStr(value string) (TableWidthType, error) {
	switch value {
	case "dxa":
		return TableWidthDxa, nil
	case "auto":
		return TableWidthAuto, nil
	case "pct":
		return TableWidthPct, nil
	case "nil":
		return TableWidthNil, nil
	default:
		return "", errors.New("invalid TableWidthType value")
	}
}

func (to *TableWidthType) UnmarshalXMLAttr(attr xml.Attr) error {
	val, err := TableWidthFromStr(attr.Value)
	if err != nil {
		return err
	}
	*to = val
	return nil
}

func NewTableWidthType(v TableWidthType) *TableWidthType {
	return &v
}
