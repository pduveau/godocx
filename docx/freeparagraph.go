package docx

import (
	"github.com/pduveau/godocx/wml"
)

// FreeParagraph represents a paragraph in a DOCX document.
type FreeParagraph struct {
	_paragraph *Paragraph // ct holds the underlying Paragraph Complex Type.
}

// GetCT returns a pointer to the underlying Paragraph Complex Type.
//func (p *FreeParagraph) GetCT() *wml.Paragraph {
//	return p._paragraph.GetCT()
//}

// NewFreeParagraphText Create a free paragraph with the specified text.
// It returns the created FreeParagraph instance.
//
// Parameters:
//   - text: The text to be added to the paragraph.
//
// Returns:
//   - p: The created FreeParagraph instance.
//
// Warning:
//   As the paragraph is not linked to a document inserting relations (images, hyperlinks...) are implemented

func NewFreeParagraphText(text string) *FreeParagraph {
	p := &Paragraph{
		ct: wml.Paragraph{
			Property: &wml.ParagraphProp{},
		},
	}
	p.AddText(text)
	return &FreeParagraph{
		_paragraph: p,
	}
}

// NewFreeParagraph Create a free paragraph.
// It returns the created FreeParagraph instance.
//
// Parameters:
//   - text: The text to be added to the paragraph.
//
// Returns:
//   - p: The created FreeParagraph instance.
//
// Warning:
//   As the paragraph is not linked to a document inserting relations (images, hyperlinks...) are implemented

func NewFreeParagraph() *FreeParagraph {
	p := &Paragraph{
		ct: wml.Paragraph{
			Property: &wml.ParagraphProp{},
		},
	}
	return &FreeParagraph{
		_paragraph: p,
	}
}

/*
@param before: Spacing Above Paragraph in twips
@param after: Spacing Below Paragraph in twips
*/
func (p *FreeParagraph) Spacing(before, after int64, line int, lineRule wml.LineSpacingRule) *FreeParagraph {
	p._paragraph.Spacing(before, after, line, lineRule)
	return p
}

// Style sets the paragraph style.
//
// Parameters:
//   - value: A string representing the style value. It can be any valid style defined in the WordprocessingML specification.
//
// Example:
//
//	p1 := document.AddParagraph("Example para")
//	paragraph.Style("List Number")
func (p *FreeParagraph) Style(value string) *FreeParagraph {
	p._paragraph.Style(value)
	return p
}

// Justification sets the paragraph justification type.
//
// Parameters:
//   - value: A value of type wml.Justification representing the justification type.
//     It can be one of the Justification type values defined in the stypes package.
//
// Example:
//
//	p1 := document.AddParagraph("Example justified para")
//	p1.Justification(wml.JustificationCenter) // Center justification
func (p *FreeParagraph) Justification(value wml.Justification) *FreeParagraph {
	p._paragraph.Justification(value)
	return p
}

// Numbering sets the paragraph numbering properties.
//
// This function assigns a numbering definition ID and a level to the paragraph,
// which affects how numbering is displayed in the document.
//
// Parameters:
//   - id: An integer representing the numbering definition ID.
//   - level: An integer representing the level within the numbering definition.
//
// Example:
//
//	p1 := document.AddParagraph("Example numbered para")
//	p1.Numbering(1, 0)
//
// In this example, the paragraph p1 is assigned the numbering properties
// defined by numbering definition ID 1 and level 0.
func (p *FreeParagraph) Numbering(id int, level int) *FreeParagraph {
	p._paragraph.Numbering(id, level)
	return p
}

// Indent sets the paragraph indentation properties.
//
// This function assigns an indent definition to the paragraph,
// which affects how exactly the paragraph is going to be indented.
//
// Parameters:
//   - indentProp: A wml.Indent instance pointer representing exact indentation
//     measurements to use.
//
// Example:
//
//	var size360 int = 360
//	var sizeu420 uint64 = 420
//	indent360 := wml.Indent{Left: &size360, Hanging: &sizeu420}
//
//	p1 := document.AddParagraph("Example indented para")
//	p1.Indent(&indent360)
func (p *FreeParagraph) Indent(indentProp *wml.Indent) *FreeParagraph {
	p._paragraph.Indent(indentProp)
	return p
}

// LangCheck set the language parameter
//
// Parameter:
//   - if a parameter is a string it will be used as the language
//   - if a parameter is a boolean it will be used to set the check (true) or nocheck (false)
//
// The two type parameters can be provide together only the last value of each type is keept
func (p *FreeParagraph) LangCheck(check ...any) *FreeParagraph {
	p._paragraph.LangCheck(check...)
	return p
}

// KeepLines set/unset the KeepLines parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (p *FreeParagraph) KeepLines(val ...bool) *FreeParagraph {
	p._paragraph.KeepLines(val...)
	return p
}

// KeepNext set/unset the KeepNext parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (p *FreeParagraph) KeepNext(val ...bool) *FreeParagraph {
	p._paragraph.KeepNext(val...)
	return p
}

// PageBreakBefore set/unset the PageBreakBefore parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (p *FreeParagraph) PageBreakBefore(val ...bool) *FreeParagraph {
	p._paragraph.PageBreakBefore(val...)
	return p
}

// SuppressAutoHyphens set/unset the SuppressAutoHyphens parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset

func (p *FreeParagraph) SuppressAutoHyphens(val ...bool) *FreeParagraph {
	p._paragraph.SuppressAutoHyphens(val...)
	return p
}

// Appends a new text to the FreeParagraph.
// Example:
//
//	paragraph := AddParagraph()
//	modifiedParagraph := paragraph.AddText("Hello, World!")
//
// Parameters:
//   - text: A string representing the text to be added to the FreeParagraph.
//
// Returns:
//   - *Run: The newly created Run instance added to the FreeParagraph.
func (p *FreeParagraph) AddText(text string) *Run {
	return p._paragraph.AddText(text)
}

func (p *FreeParagraph) AddRun() *Run {
	return p._paragraph.AddRun()
}

// GetStyle retrieves the style information applied to the FreeParagraph.
//
// Returns:
//   - *wml.Style: The style information of the FreeParagraph.
//   - error: An error if the style information is not found.
func (p *FreeParagraph) GetStyle() (*wml.Style, error) {
	return p._paragraph.GetStyle()
}

// AppendFreeParagraph appends the paragrap at the end of the document
//
// returns:
//   - the newly appended Paragraph in to be able to append hyperlinks or pictures to it

func (rd *RootDoc) AppendFreeParagraph(p *FreeParagraph) *Paragraph {
	bodyElem := DocumentChild{
		Para: &Paragraph{
			root: rd,
			ct:   p._paragraph.ct,
		},
	}
	rd.document.Body.Children = append(rd.document.Body.Children, bodyElem)

	return bodyElem.Para
}
