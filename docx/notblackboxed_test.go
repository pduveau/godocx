package docx

// this file is not blackboxed to expose unexported struct members to docx_test package
// As this file is a "_test.go" suffix, the exported methods cannot be used by standard programs

import (
	"github.com/pduveau/godocx/wml/ctypes"
)

func SetupRootDoc() *RootDoc {
	rd := &RootDoc{
		path:        "/tmp/test",
		rootRels:    Relationships{},
		contentType: ContentTypes{},
		document:    &Document{},
		styles:      styles{ct: &ctypes.Styles{}},
		rID:         1,
		imageCount:  1,
	}
	rd.document.Body = NewBody(rd)
	return rd
}

func NewParagraphTest(rd *RootDoc) *Paragraph {
	return newParagraph(rd)
}

func (p *Paragraph) GetCTTest() *ctypes.Paragraph {
	return &p.ct
}

func (r *Run) GetCTTest() *ctypes.Run {
	return r.ct
}

func NewHeaderFooterTest(xmlname string, children []DocumentChild) HeaderFooter {
	return HeaderFooter{
		xmlname:  xmlname,
		children: children,
	}
}

func (hf *HeaderFooter) GetInternalTest() (*RootDoc, string, []DocumentChild) {
	return hf.root, hf.filename, hf.children
}

func (rd *RootDoc) GetDocTest() *Document {
	return rd.document
}

func (rd *RootDoc) FileMapLoadTest(key string) (any, bool) {
	return rd.fileMap.Load(key)
}
