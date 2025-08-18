package docx

import (
	"log"
	"testing"

	"github.com/pduveau/godocx/wml/ctypes"
)

func setupRootDoc(t *testing.T) *RootDoc {
	log.Println("setting root doc")

	return &RootDoc{
		path:        "/tmp/test",
		rootRels:    Relationships{},
		contentType: contentTypes{},
		document: &Document{
			Body: &Body{},
		},
		styles:     styles{ct: &ctypes.Styles{}},
		rID:        1,
		imageCount: 1,
	}
}
