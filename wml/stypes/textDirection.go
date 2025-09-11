package stypes

import (
	"encoding/xml"
	"errors"
)

type TextDirection string

const (
	TextDirectionLeftToRightTopToBottom        TextDirection = "lrTb"  // Left to Right, Top to Bottom
	TextDirectionTopToBottomRightToLeft        TextDirection = "tbRl"  // Top to Bottom, Right to Left
	TextDirectionBottomToTopLeftToRight        TextDirection = "btLr"  // Bottom to Top, Left to Right
	TextDirectionLeftToRightTopToBottomRotated TextDirection = "lrTbV" // Left to Right, Top to Bottom Rotated
	TextDirectionTopToBottomRightToLeftRotated TextDirection = "tbRlV" // Top to Bottom, Right to Left Rotated
	TextDirectionTopToBottomLeftToRightRotated TextDirection = "tbLrV" // Top to Bottom, Left to Right Rotated
)

func TextDirectionFromStr(value string) (TextDirection, error) {
	switch value {
	case "lrTb":
		return TextDirectionLeftToRightTopToBottom, nil
	case "tbRl":
		return TextDirectionTopToBottomRightToLeft, nil
	case "btLr":
		return TextDirectionBottomToTopLeftToRight, nil
	case "lrTbV":
		return TextDirectionLeftToRightTopToBottomRotated, nil
	case "tbRlV":
		return TextDirectionTopToBottomRightToLeftRotated, nil
	case "tbLrV":
		return TextDirectionTopToBottomLeftToRightRotated, nil
	default:
		return "", errors.New("invalid Text Direction")
	}
}

func (d *TextDirection) UnmarshalXMLAttr(attr xml.Attr) error {
	val, err := TextDirectionFromStr(attr.Value)
	if err != nil {
		return err
	}

	*d = val

	return nil
}
