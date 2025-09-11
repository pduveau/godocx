package docx

import (
	"github.com/pduveau/godocx/wml"
)

type Run struct {
	//root *RootDoc    // root is the root document to which this run belongs.
	ct *wml.Run // ct is the underlying run element from the wml/ctypes package.
}

func newRun(_ *RootDoc, ct *wml.Run) *Run {
	return &Run{
		//root: root,
		ct: ct,
	}
}

// getProp returns the run properties. If not initialized, it creates and returns a new instance.
func (r *Run) getProp() *wml.RunProperty {
	if r.ct.Property == nil {
		r.ct.Property = &wml.RunProperty{}
	}
	return r.ct.Property
}

// Sets the color of the Run.
// Parameters:
//   - colorCode: A string representing the color code (e.g., "FF0000" for red).
//
// Returns:
//   - *Run: The modified Run instance with the updated color.
//
// An empty string removes the parameter
func (r *Run) Color(colorCode string) *Run {
	r.getProp().Color(colorCode)
	return r
}

// Sets the size of the Run.
// Parameters:
//   - size: An integer representing the font size.
//
// Returns:
//   - *Run: The modified Run instance with the updated size.
//
// a zero (0) removes the parameter
func (r *Run) Size(size uint64) *Run {
	r.getProp().Size(size * 2)
	return r
}

// Font sets the font for the run.
// An empty string removes the parameter
func (r *Run) Font(font string) *Run {
	r.getProp().Font(font)
	return r
}

// Shading sets the shading properties (type, color, fill) for the run
// ShdRemove removes the parameter
func (r *Run) Shading(shdType wml.ShadingType, color, fill string) *Run {
	r.getProp().Shading(shdType, color, fill)
	return r
}

// AddHighlight sets the highlight color for the run.
// An empty string removes the parameter
func (r *Run) Highlight(color string) *Run {
	r.getProp().Highlight(color)
	return r
}

// AddBold enables bold formatting for the run.
// false removes the parameter
func (r *Run) Bold(value ...bool) *Run {
	r.getProp().Bold(value...)
	return r
}

// Italic enables or disables italic formatting for the run.
// false removes the parameter
func (r *Run) Italic(value ...bool) *Run {
	r.getProp().Italic(value...)
	return r
}

// Specifies that the contents of this run shall be displayed with a single horizontal line through the center of the line.
// false removes the parameter
func (r *Run) Strike(value ...bool) *Run {
	r.getProp().Strike(value...)
	return r
}

// Specifies that the contents of this run shall be displayed with two horizontal lines through each character displayed on the line
// false removes the parameter
func (r *Run) DoubleStrike(value ...bool) *Run {
	r.getProp().DoubleStrike(value...)
	return r
}

// Display All Characters As Capital Letters
// Any lowercase characters in this text run shall be formatted for display only as their capital letter character equivalents
// false removes the parameter
func (r *Run) Caps(value ...bool) *Run {
	r.getProp().Caps(value...)
	return r
}

// Specifies that all small letter characters in this text run shall be formatted for display only as their capital letter character equivalents
// false removes the parameter
func (r *Run) SmallCaps(value ...bool) *Run {
	r.getProp().SmallCaps(value...)
	return r
}

// Outline enables or disables outline formatting for the run.
// false removes the parameter
func (r *Run) Outline(value ...bool) *Run {
	r.getProp().Outline(value...)
	return r
}

// Shadow enables or disables shadow formatting for the run.
// false removes the parameter
func (r *Run) Shadow(value ...bool) *Run {
	r.getProp().Shadow(value...)
	return r
}

// Emboss enables or disables embossing formatting for the run.
// false removes the parameter
func (r *Run) Emboss(value ...bool) *Run {
	r.getProp().Emboss(value...)
	return r
}

// Imprint enables or disables imprint formatting for the run.
// false removes the parameter
func (r *Run) Imprint(value ...bool) *Run {
	r.getProp().Imprint(value...)
	return r
}

// Do Not Check Spelling or Grammar
// false removes the parameter
func (r *Run) NoGrammar(value ...bool) *Run {
	r.getProp().NoGrammar(value...)
	return r
}

// Use Document Grid Settings For Inter-Character Spacing
// false removes the parameter
func (r *Run) SnapToGrid(value ...bool) *Run {
	r.getProp().SnapToGrid(value...)
	return r
}

// Hidden Text
// false removes the parameter
func (r *Run) HideText(value ...bool) *Run {
	r.getProp().HideText(value...)
	return r
}

// Spacing sets the spacing between characters in the run.
// a number less than 1 remove the parameter
func (r *Run) Spacing(value int) *Run {
	r.getProp().Spacing(value)
	return r
}

// Underline sets the underline style for the run.
// UndelineRemove removes the parameter
func (r *Run) Underline(value wml.Underline) *Run {
	r.getProp().Underline(value)
	return r
}

// Style sets the style of the run.
// An empty string removes the parameter
func (r *Run) Style(value string) *Run {
	r.getProp().Style(value)
	return r
}

// VerticalAlign sets the vertical alignment for the run text.
//
// Parameter: A value from the wml.VerticalAlignRun type indicating the desired vertical alignment. One of:
//
//		VerticalAlignRunBaseline, VerticalAlignRunSuperscript, VerticalAlignRunSubscript
//	 VerticalAlignRunRemove removes the parameter
//
// Returns: The modified Run instance with the updated vertical alignment.
func (r *Run) VerticalAlign(value wml.VerticalAlignRun) *Run {
	r.getProp().VerticalAlign(value)
	return r
}

// Add a break element of `wml.BreakType` to this run.
func (r *Run) AddBreak(breakType *wml.BreakType) {
	// clear := wml.BreakClearNone
	// switch breakType{
	// case wml.BreakType:

	// }
	br := wml.Break{}

	if breakType != nil {
		br.BreakType = breakType
	}

	r.ct.Children = append(r.ct.Children, wml.RunChild{
		Break: &br,
	})
}
