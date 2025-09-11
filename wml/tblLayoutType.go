package wml

import (
	"encoding/xml"
	"errors"
)

// Table Layout Type
type TableLayoutType string

const (
	TableLayoutFixed   TableLayoutType = "fixed"
	TableLayoutAutoFit TableLayoutType = "autofit"
	TableLayoutInvalid TableLayoutType = ""
)

func TableLayoutTypeFromStr(val string) (TableLayoutType, error) {
	switch val {
	case "fixed":
		return TableLayoutFixed, nil
	case "autofit":
		return TableLayoutAutoFit, nil
	default:
		return TableLayoutInvalid, errors.New("invalid Table Layout Type")
	}
}

func (t *TableLayoutType) UnmarshalXMLAttr(attr xml.Attr) error {
	val, err := TableLayoutTypeFromStr(attr.Value)
	if err != nil {
		return err
	}

	*t = val

	return nil
}

func NewTableLayoutType(v TableLayoutType) *TableLayoutType {
	return &v
}
