package docx

import (
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

type styles struct {
	ct       *ctypes.Styles
	filename string
}

// GetStyleByID retrieves a style from the document styles collection based on the given style ID and type.
//
// Parameters:
//   - styleID: A string representing the ID of the style to retrieve.
//   - styleType: An stypes.StyleType indicating the type of style (e.g., paragraph, character, table).
//
// Returns:
//   - *ctypes.Style: A pointer to the style matching the provided ID and type, if found; otherwise, nil.
//
// This method searches through the document's style list to find a style with the specified ID and type.
// If no matching style is found or if the document styles collection is nil, it returns nil.
func (rd *RootDoc) GetStyleByID(styleID string, styleType stypes.StyleType) *ctypes.Style {
	if rd.styles.ct == nil {
		return nil
	}

	for _, style := range rd.styles.ct.StyleList {
		if style.ID == nil || style.Type == nil {
			continue
		}

		if *style.ID == styleID && *style.Type == styleType {
			return &style
		}
	}
	return nil
}

// AddOrReplaceStyle append or replace a style (identified by the ID attribut)
//
// Parameters:
// - style the style to append or replace
//
// Returns:
// - error in case of failure otherwise nil
//
// This method searches through the document's style list to find a style with the specified ID.
// The provided ID cannot be blank or an ErrorInvalidStyleDefinition is return.
// If the style with the provided ID is found and the type does not match the provide an
// ErrorDifferentTypeStyleAlreadyExists error is return otherwise it is replaced.
// If no matching style is found then the provided style is append to the list of styles.

func (d *RootDoc) AddOrReplaceStyle(style ctypes.Style) error {
	if *style.ID == "" {
		return &ErrorInvalidStyleDefinition{}
	}
	for i, t := range d.styles.ct.StyleList {
		if t.ID == style.ID {
			if t.Type == style.Type {
				d.styles.ct.StyleList[i] = style
				return nil
			}
			return &ErrorDifferentTypeStyleAlreadyExists{}
		}
	}
	d.styles.ct.StyleList = append(d.styles.ct.StyleList, style)
	return nil
}

func NewStyleParagraph(id, name string) *ctypes.Style {
	return &ctypes.Style{
		Type:        stypes.NewStyleType(stypes.StyleTypeParagraph),
		CustomStyle: stypes.NewOnOff(stypes.OnOffOne),
		ID:          stypes.NewString(id),
		Name:        ctypes.NewCTString(name),
		QFormat:     &ctypes.OnOff{},
		ParaProp:    &ctypes.ParagraphProp{},
	}
}

func NewStyleTable(id, name string) *ctypes.Style {
	return &ctypes.Style{
		Type:        stypes.NewStyleType(stypes.StyleTypeTable),
		CustomStyle: stypes.NewOnOff(stypes.OnOffOne),
		ID:          stypes.NewString(id),
		Name:        ctypes.NewCTString(name),
		BasedOn:     ctypes.NewCTString("TableauNormal"),
		UIPriority:  ctypes.NewDecimalNum(99),
		ParaProp:    &ctypes.ParagraphProp{},
	}
}
