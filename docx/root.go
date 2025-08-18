package docx

import (
	"encoding/xml"
	"sync"

	"github.com/pduveau/godocx/common/constants"
	"github.com/pduveau/godocx/wml/ctypes"
)

// RootDoc represents the root document of an Office Open XML (OOXML) document.
// It contains information about the document path, file map, the document structure,
// and relationships with other parts of the document.
type RootDoc struct {
	path        string        // Path represents the path of the document.
	fileMap     sync.Map      // FileMap is a synchronized map for managing files related to the document.
	rootRels    Relationships // RootRels represents relationships at the root level.
	contentType contentTypes
	document    *Document // Document is the main document structure.
	styles      styles    // Document styles

	rID        int // rId is used to generate unique relationship IDs.
	imageCount uint

	// Headers and footers storage
	headersFooters []*HeaderFooter // Headers stores all headers for automatic serialization
	//	Footers []*Footer // Footers stores all footers for automatic serialization
}

// NewRootDoc creates a new instance of the RootDoc structure.
func newRootDoc() *RootDoc {
	rd := &RootDoc{}
	rd.document = &Document{
		root: rd,
		Body: NewBody(rd),
	}
	rd.styles = styles{ct: &ctypes.Styles{}, filename: "word/styles.xml"}
	rd.contentType = contentTypes{}
	rd.rootRels = Relationships{}
	rd.document.docRels = Relationships{}
	return rd
}

// LoadRelationShips loads the relationships from the specified file.
func (rd *RootDoc) loadRelationShips(fileName string, fileBytes []byte) error {
	rd.rootRels = Relationships{Xmlns: constants.XMLNS_R, filename: fileName}
	return xml.Unmarshal(fileBytes, &rd.rootRels)
}

// LoadContentTypes loads the content type from the content types file
func (rd *RootDoc) loadContentTypes(fileBytes []byte) error {
	rd.contentType = contentTypes{}
	return xml.Unmarshal(fileBytes, &rd.contentType)
}

// LoadDocXml decodes the provided XML data and returns a Document instance.
// It is used to load the main document structure from the document file.
//
// Parameters:
//   - fileName: The name of the document file.
//   - fileBytes: The XML data representing the main document structure.
//
// Returns:
//   - doc: The Document instance containing the decoded main document structure.
//   - err: An error, if any occurred during the decoding process.
func (rd *RootDoc) loadDocXml(fileName string, fileBytes []byte) error {
	rd.document = &Document{
		root:     rd,
		filename: fileName,
	}
	return xml.Unmarshal(fileBytes, rd.document)
}

// Load styles.xml into Styles struct
func (rd *RootDoc) loadStyles(fileName string, fileBytes []byte) error {
	rd.styles = styles{ct: &ctypes.Styles{}, filename: fileName}
	return xml.Unmarshal(fileBytes, rd.styles.ct)
}

func (rd *RootDoc) loadHeaderFooter(fileName string, fileBytes []byte) error {
	hf := HeaderFooter{root: rd, filename: fileName}

	err := xml.Unmarshal(fileBytes, &hf)
	if err != nil {
		return err
	}

	rd.headersFooters = append(rd.headersFooters, &hf)

	return nil
}
