package docx

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/pduveau/godocx/common/constants"
)

// getRelsURI returns the URI of the .rels file for the specified OPC file.
func getRelsURI(filePath string) string {
	baseURI, fileName := path.Split(filePath)
	relsFilename := fmt.Sprintf("%s.rels", fileName)
	return path.Join(baseURI, "_rels", relsFilename)
}

func readFileFromZip(file *zip.File) ([]byte, error) {
	f, err := file.Open()
	if err != nil {
		return nil, err
	}

	dat := make([]byte, 0, file.FileInfo().Size())
	buff := bytes.NewBuffer(dat)
	_, _ = io.Copy(buff, f)

	return buff.Bytes(), f.Close()
}

// ReadFromZip reads files from a zip archive.
func readFromZip(content *[]byte) (map[string][]byte, error) {
	zipReader, err := zip.NewReader(bytes.NewReader(*content), int64(len(*content)))
	if err != nil {
		return nil, err
	}

	var (
		fileList = make(map[string][]byte, len(zipReader.File))
	)

	for _, f := range zipReader.File {

		fileName := strings.ReplaceAll(f.Name, "\\", "/")

		if fileList[fileName], err = readFileFromZip(f); err != nil {
			return nil, err
		}
	}

	return fileList, nil
}

func Unpack(content *[]byte) (*RootDoc, error) {
	rd := newRootDoc()

	fileIndex, err := readFromZip(content)
	if err != nil {
		return nil, err
	}

	// Load content type details
	ctBytes, ok := fileIndex[constants.ConentTypeFileIdx]
	if !ok {
		return nil, fmt.Errorf("not a Word document : no [Content_Types].xml at the root")
	}
	err = rd.loadContentTypes(ctBytes)
	if err != nil {
		return nil, err
	}
	delete(fileIndex, constants.ConentTypeFileIdx)

	rd.imageCount = 0

	rootRelURI := getRelsURI("")

	rootRelBytes, ok := fileIndex[rootRelURI]
	if !ok {
		return nil, fmt.Errorf("not a Word document : %s does not exist", rootRelURI)
	}
	err = loadRelationShips(rootRelURI, rootRelBytes, &rd.rootRels)
	if err != nil {
		return nil, err
	}
	delete(fileIndex, rootRelURI)

	var docPath string

	for _, relation := range rd.rootRels.Relationships {
		switch relation.Type {
		case constants.OFFICE_DOC_TYPE:
			docPath = relation.Target
			// Load document
			docFile, ok := fileIndex[docPath]
			if !ok {
				return nil, fmt.Errorf("corrupted Word document : %s does not exist", docPath)
			}
			err = rd.loadDocXml(docPath, docFile)
			if err != nil {
				return nil, err
			}
			delete(fileIndex, docPath)
		case constants.CORE_PROP_TYPE:
			data, ok := fileIndex[relation.Target]
			if ok {
				err = rd.loadDocProps(relation.Target, data)
				if err != nil {
					return nil, err
				}
				delete(fileIndex, relation.Target)
			}
		}
	}

	if docPath == "" {
		return nil, fmt.Errorf("root officeDocument type not found")
	}
	wordDir := path.Dir(docPath)

	docRelURI := getRelsURI(docPath)
	if err != nil {
		return nil, err
	}

	// Load Relationship details
	docRelFile, ok := fileIndex[docRelURI]
	if !ok {
		return nil, fmt.Errorf("corrupted Word document : %s does not exist", docPath)
	}

	err = loadRelationShips(docRelURI, docRelFile, &rd.document.docRels)
	if err != nil {
		return nil, err
	}
	delete(fileIndex, rootRelURI)

	rID := 0
	for _, relation := range rd.document.docRels.Relationships {
		id, _ := strconv.Atoi(relation.ID)
		rID = max(rID, id)
		sFileName := relation.Target
		filePath := path.Join(wordDir, sFileName)
		fileData, ok := fileIndex[filePath]
		if sFileName == "" || !ok {
			continue
		}

		switch relation.Type {
		case constants.STYLES_TYPE:
			//Load Styles
			err = rd.loadStyles(filePath, fileData)
			if err != nil {
				return nil, err
			}
			delete(fileIndex, filePath)

		case constants.HEADER_TYPE:
			fallthrough
		case constants.FOOTER_TYPE:

			//Load Header and Footer
			err := rd.loadHeaderFooter(filePath, fileData)
			if err != nil {
				return nil, err
			}
			delete(fileIndex, filePath)
		}
	}

	rd.document.RID = rID

	for fileName, fileContent := range fileIndex {
		if strings.HasPrefix(fileName, constants.MediaPath) {
			rd.imageCount += 1
		}
		rd.fileMap.Store(fileName, fileContent)
	}

	return rd, nil
}
