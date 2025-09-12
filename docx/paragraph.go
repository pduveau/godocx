package docx

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/common/units"
	"github.com/pduveau/godocx/dml"
	"github.com/pduveau/godocx/dml/dmlct"
	"github.com/pduveau/godocx/dml/dmlpic"
	"github.com/pduveau/godocx/wml"
)

// Paragraph represents a paragraph in a DOCX document.
type Paragraph struct {
	root *RootDoc      // root is a reference to the root document.
	ct   wml.Paragraph // ct holds the underlying Paragraph Complex Type.
}

func (p *Paragraph) unmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return p.ct.UnmarshalXML(d, start)
}

// newParagraph creates and initializes a new Paragraph instance with given options.
func newParagraph(root *RootDoc) *Paragraph {
	p := &Paragraph{
		root: root,
		ct: wml.Paragraph{
			Property: &wml.ParagraphProp{},
		},
	}
	return p
}

// GetCT returns a pointer to the underlying Paragraph Complex Type.
//func (p *Paragraph) GetCT() *wml.Paragraph {
//	return &p.ct
//}

// AddParagraph adds a new paragraph with the specified text to the document.
// It returns the created Paragraph instance.
//
// Parameters:
//   - text: The text to be added to the paragraph.
//
// Returns:
//   - The created Paragraph instance.
func (rd *RootDoc) AddParagraphText(text string) *Paragraph {
	p := rd.AddParagraph()
	p.AddText(text)
	return p
}

// AddParagraph adds a new empty paragraph to the document.
// It returns the created Paragraph instance.
//
// Returns:
//   - The created Paragraph instance.
func (rd *RootDoc) AddParagraph() *Paragraph {
	p := newParagraph(rd)

	bodyElem := DocumentChild{
		Para: p,
	}
	rd.document.Body.Children = append(rd.document.Body.Children, bodyElem)

	return p
}

// Appends a new text (run) to the Paragraph.
// Example:
//
//	paragraph := AddParagraph()
//	run := paragraph.AddText("Hello, World!")
//
// Parameters:
//   - text: A string representing the text to be added to the Paragraph.
//
// Returns:
//   - *Run: The newly created Run instance added to the Paragraph.
func (p *Paragraph) AddText(text string) *Run {
	t := wml.TextFromString(text)

	runChildren := []wml.RunChild{}
	runChildren = append(runChildren, wml.RunChild{
		Text: t,
	})
	run := &wml.Run{
		Property: &wml.RunProperty{},
		Children: runChildren,
	}

	p.ct.Children = append(p.ct.Children, wml.ParagraphChild{Run: run})

	return &Run{ct: run}
}

// Appends a new run to the Paragraph.
// Example:
//
//	paragraph := AddParagraph()
//	run := paragraph.AddRun()
//
// Returns:
//   - *Run: The newly created Run instance added to the Paragraph.
func (p *Paragraph) AddRun() *Run {

	run := &wml.Run{
		Property: &wml.RunProperty{},
	}

	p.ct.Children = append(p.ct.Children, wml.ParagraphChild{Run: run})

	return &Run{ct: run}
}

// GetStyle retrieves the style information applied to the Paragraph.
//
// Returns:
//   - *wml.Style: The style information of the Paragraph.
//   - error: An error if the style information is not found.
func (p *Paragraph) GetStyle() (*wml.Style, error) {
	if p.ct.Property.Style_v == nil {
		return nil, errors.New("no property for the style")
	}

	style := p.root.GetStyleByID(p.ct.Property.Style_v.Val, wml.StyleTypeParagraph)
	if style == nil {
		return nil, errors.New("no style found for the paragraph")
	}

	return style, nil
}

func (p *Paragraph) AddLink(text string, link string) *Hyperlink {
	rId := p.root.document.addLinkRelation(link)

	runChildren := []wml.RunChild{}
	runChildren = append(runChildren, wml.RunChild{
		Text: wml.TextFromString(text),
	})
	run := &wml.Run{
		Children: runChildren,
		Property: &wml.RunProperty{
			Style_v: &wml.CTString{
				Val: constants.HyperLinkStyle,
			},
		},
	}

	hyperLink := &wml.Hyperlink{
		ID:  rId,
		Run: run,
	}

	p.ct.Children = append(p.ct.Children, wml.ParagraphChild{Link: hyperLink})

	return newHyperlink(p.root, hyperLink)
}

// addDrawing adds a new drawing (image) to the Paragraph.
//
// Parameters:
//   - rID: The relationship ID of the image in the document.
//   - imgCount: The count of images in the document.
//   - width: The width of the image in inches.
//   - height: The height of the image in inches.
//
// Returns:
//   - *dml.Inline: The created Inline instance representing the added drawing.
func (p *Paragraph) addDrawing(rID string, imgCount uint, width units.Inch, height units.Inch) *dml.Inline {
	eWidth := width.ToEmu()
	eHeight := height.ToEmu()

	inline := dml.NewInline(
		*dmlct.NewPostvSz2D(eWidth, eHeight),
		dml.DocProp{
			ID:   uint64(imgCount),
			Name: fmt.Sprintf("Image%d", imgCount),
		},
		*dml.NewPicGraphic(dmlpic.NewPic(rID, imgCount, eWidth, eHeight)),
	)

	runChildren := []wml.RunChild{}
	drawing := &dml.Drawing{}

	drawing.Inline = append(drawing.Inline, inline)

	runChildren = append(runChildren, wml.RunChild{
		Drawing: drawing,
	})

	run := &wml.Run{
		Children: runChildren,
	}

	p.ct.Children = append(p.ct.Children, wml.ParagraphChild{Run: run})

	return &inline
}

func fileToByte(fileName string) ([]byte, error) {
	f, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		return nil, err
	}

	fileBytes := make([]byte, fileInfo.Size())
	_, err = f.Read(fileBytes)

	return fileBytes, err
}

// AddPicture adds a picture to the paragraph
//
// Parameters:
// - path: path to the file to add
//   - width: The width of the image in inches.
//   - height: The height of the image in inches.
//
// Returns:
// - Reference to PicMeta
// - error
func (p *Paragraph) AddPicture(path string, width units.Inch, height units.Inch) (*PicMeta, error) {

	imgBytes, err := fileToByte(path)
	if err != nil {
		return nil, err
	}

	imgExt := filepath.Ext(path)
	p.root.imageCount += 1
	fileName := fmt.Sprintf("image%d%s", p.root.imageCount, imgExt)
	fileIdxPath := fmt.Sprintf("%s%s", constants.MediaPath, fileName)

	imgExtStripDot := strings.TrimPrefix(imgExt, ".")
	imgMIME, err := MIMEFromExt(imgExtStripDot)
	if err != nil {
		return nil, err
	}

	err = p.root.contentType.AddExtension(imgExtStripDot, imgMIME)
	if err != nil {
		return nil, err
	}

	overridePart := fmt.Sprintf("/%s%s", constants.MediaPath, fileName)
	err = p.root.contentType.AddOverride(overridePart, imgMIME)
	if err != nil {
		return nil, err
	}

	p.root.fileMap.Store(fileIdxPath, imgBytes)

	relName := fmt.Sprintf("media/%s", fileName)

	rID := p.root.document.addRelation(constants.SourceRelationshipImage, relName)

	inline := p.addDrawing(rID, p.root.imageCount, width, height)

	return &PicMeta{
		Para:   p,
		Inline: inline,
	}, nil
}

// Spacing set the paragraph Spacing
//
// Parameters:
// - before: Spacing Above Paragraph in twips
// - after: Spacing Below Paragraph in twips
//
// Returns: ref to paragraph for subsequent call
func (p *Paragraph) Spacing(before, after int64, line int, lineRule wml.LineSpacingRule) *Paragraph {
	p.ct.Property.Spacing(before, after, line, lineRule)
	return p
}

// Style sets the paragraph style.
//
// Parameters:
//   - value: A string representing the style value. It can be any valid style defined in the WordprocessingML specification.
//
// Example:
//
//	p1 := document.AddParagraph()
//	p1.Style("List Number")
func (p *Paragraph) Style(value string) *Paragraph {
	p.ct.Property.Style(value)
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
func (p *Paragraph) Justification(value wml.Justification) *Paragraph {
	p.ct.Property.Justification(value)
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
func (p *Paragraph) Numbering(id int, level int) *Paragraph {
	p.ct.Property.Numbering(id, level)
	return p
}

// Indent sets the paragraph indentation properties.
//
// This function assigns an indent definition to the paragraph,
// which affects how exactly the paragraph is going to be indented.
//
// Parameters:
//   - indentProp: A Indent instance pointer representing exact indentation
//     measurements to use.
//
// Example:
//
//	p1 := document.AddParagraph("Example indented para")
//	p1.Indent(wml.NewIndent().Left(360).Hanging(420))
func (p *Paragraph) Indent(indentProp *wml.Indent) *Paragraph {
	p.ct.Property.Indent(indentProp)
	return p
}

// LangCheck set the language parameter
//
// Parameter:
//   - if a parameter is a string it will be used as the language
//   - if a parameter is a boolean it will be used to set the check (true) or nocheck (false)
//
// The two type parameters can be provide together only the last value of each type is keept
func (p *Paragraph) LangCheck(check ...any) *Paragraph {
	p.ct.SetLangCheck(check)
	return p
}

// KeepLines set/unset the KeepLines parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset
func (p *Paragraph) KeepLines(val ...bool) *Paragraph {
	p.ct.Property.KeepLines(val...)
	return p
}

// KeepNext set/unset the KeepNext parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset
func (p *Paragraph) KeepNext(val ...bool) *Paragraph {
	p.ct.Property.KeepNext(val...)
	return p
}

// PageBreakBefore set/unset the PageBreakBefore parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset
func (p *Paragraph) PageBreakBefore(val ...bool) *Paragraph {
	p.ct.Property.PageBreakBefore(val...)
	return p
}

// SuppressAutoHyphens set/unset the SuppressAutoHyphens parameter
//
// Paramter:
// - val: none or true Set
// - val: false Unset
func (p *Paragraph) SuppressAutoHyphens(val ...bool) *Paragraph {
	p.ct.Property.SuppressAutoHyphens(val...)
	return p
}

// AddTab add the tabulations to the paragraph proprety
//
// Parameters:
// - tab is a tab definition
//
// Returns:
// - pointer to the paragraph
func (p *Paragraph) AddTab(val wml.CustTabStop, position int, leaderChar wml.CustLeadChar) *Paragraph {
	p.ct.Property.AddTab(val, position, leaderChar)
	return p
}
