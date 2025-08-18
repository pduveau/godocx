package godocx

import (
	_ "embed"
	"os"
	"path/filepath"

	"github.com/pduveau/godocx/docx"
)

//go:embed templates/default.docx
var defaultDocx []byte

// NewDocument creates a new document from the default template.
func NewDocument() (*docx.RootDoc, error) {
	return docx.Unpack(&defaultDocx)
}

// OpenDocument opens a document from the given file name.
func OpenDocument(fileName string) (*docx.RootDoc, error) {
	docxContent, err := os.ReadFile(filepath.Clean(fileName))
	if err != nil {
		return nil, err
	}
	return docx.Unpack(&docxContent)
}
