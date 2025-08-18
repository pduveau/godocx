package docx

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/pduveau/godocx/common/constants"
)

// getRelsURI returns the URI of the .rels file for the specified OPC file.
func getRelsURI(filePath string) (*string, error) {
	baseURI := path.Dir(filePath)
	_, fileName := path.Split(filePath)
	relsFilename := fmt.Sprintf("%s.rels", fileName)
	relsURI := path.Join(baseURI, "_rels", relsFilename)
	return &relsURI, nil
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
	ctBytes := fileIndex[constants.ConentTypeFileIdx]
	err = rd.loadContentTypes(ctBytes)
	if err != nil {
		return nil, err
	}
	delete(fileIndex, constants.ConentTypeFileIdx)

	rd.imageCount = 0

	rootRelURI, err := getRelsURI("")
	if err != nil {
		return nil, err
	}

	rootRelBytes := fileIndex[*rootRelURI]
	err = rd.loadRelationShips(*rootRelURI, rootRelBytes)
	if err != nil {
		return nil, err
	}
	delete(fileIndex, *rootRelURI)

	var docPath string

	for _, relation := range rd.rootRels.Relationships {
		switch relation.Type {
		case constants.OFFICE_DOC_TYPE:
			docPath = relation.Target
		}
	}

	if docPath == "" {
		return nil, fmt.Errorf("root officeDocument type not found")
	}

	docRelURI, err := getRelsURI(docPath)
	if err != nil {
		return nil, err
	}

	// Load document
	docFile := fileIndex[docPath]
	err = rd.loadDocXml(docPath, docFile)
	if err != nil {
		return nil, err
	}
	delete(fileIndex, docPath)

	// Load Relationship details
	docRelFile := fileIndex[*docRelURI]
	err = rd.loadRelationShips(*docRelURI, docRelFile)
	if err != nil {
		return nil, err
	}
	delete(fileIndex, *rootRelURI)

	wordDir := path.Dir(docPath)

	rID := 0
	for _, relation := range rd.rootRels.Relationships {
		rID += 1
		switch relation.Type {
		case constants.StylesType:
			sFileName := relation.Target
			if sFileName == "" {
				continue
			}
			stylesPath := path.Join(wordDir, sFileName)

			//Load Styles
			stylesFile := fileIndex[stylesPath]
			err = rd.loadStyles(stylesPath, stylesFile)
			if err != nil {
				return nil, err
			}
			delete(fileIndex, stylesPath)

		case constants.Header_Type:
			fallthrough
		case constants.Footer_Type:
			sFileName := relation.Target
			if sFileName == "" {
				continue
			}
			filePath := path.Join(wordDir, sFileName)

			//Load Styles
			fileData := fileIndex[filePath]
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
