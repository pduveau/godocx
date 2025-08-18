package stypes

import (
	"encoding/xml"
	"errors"
)

type VMerge string

const (
	// VMergeCont represents a vertically merged cell.
	VMergeCont VMerge = "cont"
	// VMergeRest represents a vertically split cell.
	VMergeRest VMerge = "rest"
)

// VMergeFromStr converts a string to VMerge type.
func VMergeFromStr(value string) (VMerge, error) {
	switch value {
	case "cont":
		return VMergeCont, nil
	case "rest":
		return VMergeRest, nil
	default:
		return "", errors.New("invalid VMerge value")
	}
}

// UnmarshalXMLAttr unmarshals XML attribute into VMerge.
func (a *VMerge) UnmarshalXMLAttr(attr xml.Attr) error {
	val, err := VMergeFromStr(attr.Value)
	if err != nil {
		return err
	}
	*a = val
	return nil
}

func NewVMerge(v VMerge) *VMerge {
	return &v
}
