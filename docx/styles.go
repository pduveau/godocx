package docx

import (
	"github.com/pduveau/godocx/wml"
)

type styles struct {
	ct       *wml.Styles
	filename string
}

// GetStyleByID retrieves a style from the document styles collection based on the given style ID and type.
//
// Parameters:
//   - styleID: A string representing the ID of the style to retrieve.
//   - styleType: An wml.StyleType indicating the type of style (e.g., paragraph, character, table).
//
// Returns:
//   - *wml.Style: A pointer to the style matching the provided ID and type, if found; otherwise, nil.
//
// This method searches through the document's style list to find a style with the specified ID and type.
// If no matching style is found or if the document styles collection is nil, it returns nil.
func (rd *RootDoc) GetStyleByID(styleID string, styleType wml.StyleType) *wml.Style {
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

func (d *RootDoc) AddOrReplaceStyle(style *wml.Style) error {
	if *style.ID == "" {
		return &ErrorInvalidStyleDefinition{}
	}
	for i, t := range d.styles.ct.StyleList {
		if t.ID == style.ID {
			if t.Type == style.Type {
				d.styles.ct.StyleList[i] = *style
				return nil
			}
			return &ErrorDifferentTypeStyleAlreadyExists{}
		}
	}
	d.styles.ct.StyleList = append(d.styles.ct.StyleList, *style)
	return nil
}

func NewStyleParagraph(id, name string) *wml.Style {
	return &wml.Style{
		Type:        wml.NewStyleType(wml.StyleTypeParagraph),
		CustomStyle: wml.NewOnOff(wml.OnOffOne),
		ID:          wml.NewString(id),
		Name:        wml.NewCTString(name),
		QFormat_v:   &wml.OnOff{},
	}
}

func NewStyleTable(id, name string) *wml.Style {
	return &wml.Style{
		Type:         wml.NewStyleType(wml.StyleTypeTable),
		CustomStyle:  wml.NewOnOff(wml.OnOffOne),
		ID:           wml.NewString(id),
		Name:         wml.NewCTString(name),
		BasedOn:      wml.NewCTString("TableauNormal"),
		UIPriority_v: wml.NewDecimalNum(99),
	}
}
