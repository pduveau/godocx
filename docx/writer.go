package docx

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/pduveau/godocx/common/constants"
)

// Close method is used to close the RootDoc. Currently, it does not perform any specific actions.
func (rd *RootDoc) Close() error {
	var err error

	return err
}

// Write method writes the RootDoc to an io.Writer.
func (rd *RootDoc) Write(w io.Writer) error {
	_, err := rd.WriteTo(w)
	return err
}

// WriteTo implements io.WriterTo to write the RootDoc to an io.Writer.
func (rd *RootDoc) WriteTo(w io.Writer) (int64, error) {

	if err := rd.writeDirectToWriter(w); err != nil {
		return 0, err
	}
	return 0, nil
}

// writeDirectToWriter writes the RootDoc directly to an io.Writer using a zip.Writer.
func (rd *RootDoc) writeDirectToWriter(w io.Writer) error {
	zw := zip.NewWriter(w)
	if err := writeToZip(rd, zw); err != nil {
		_ = zw.Close()
		return err
	}
	return zw.Close()
}

// Save method saves the RootDoc to the specified file path.
func (rd *RootDoc) Save() error {
	return rd.SaveTo(rd.path)
}

// SaveTo method saves the RootDoc to the specified file path.
func (rd *RootDoc) SaveTo(fileName string) error {
	if fileName == "" {
		return errors.New("destination file path is empty")
	}

	file, err := os.OpenFile(filepath.Clean(fileName), os.O_WRONLY|os.O_TRUNC|os.O_CREATE, os.ModePerm)
	if err != nil {
		return err
	}
	defer file.Close()

	return rd.Write(file)

}

// serializeHeadersAndFooters serializes all headers and footers to the fileMap
func (rd *RootDoc) serializeHeadersAndFooters() error {
	// Serialize all headers and footers
	for _, headerFooter := range rd.headersFooters {
		xmlData, err := marshal(headerFooter)
		if err != nil {
			return err
		}
		rd.fileMap.Store(headerFooter.filename, xmlData)
	}

	return nil
}

// The function adds an XML header to the encoded data.
func marshal(data any) ([]byte, error) {
	body, err := xml.Marshal(data)
	if err != nil {
		return nil, err
	}

	out := append(constants.XMLHeader, body...)
	return out, nil
}

// writeToZip provides a function to write to zip.Writer
func writeToZip(rd *RootDoc, zw *zip.Writer) error {

	var (
		err   error
		files []string
	)

	ct, err := marshal(rd.contentType)
	if err != nil {
		return err
	}
	rd.fileMap.Store(constants.ConentTypeFileIdx, []byte(ct))

	docRelContent, err := marshal(rd.document.docRels)
	if err != nil {
		return err
	}
	rd.fileMap.Store(rd.document.docRels.filename, docRelContent)

	rootRelContent, err := marshal(rd.rootRels)
	if err != nil {
		return err
	}
	rd.fileMap.Store(rd.rootRels.filename, rootRelContent)

	docContent, err := marshal(rd.document)
	if err != nil {
		return err
	}
	rd.fileMap.Store(rd.document.filename, docContent)

	docStyleBytes, err := marshal(rd.styles.ct)
	if err != nil {
		return err
	}
	rd.fileMap.Store(rd.styles.filename, docStyleBytes)

	// Serialize headers and footers
	if err := rd.serializeHeadersAndFooters(); err != nil {
		return err
	}

	rd.fileMap.Range(func(path, content any) bool {
		files = append(files, path.(string))
		return true
	})

	sort.Strings(files)
	for _, path := range files {
		var fi io.Writer
		if fi, err = zw.Create(path); err != nil {
			break
		}
		content, _ := rd.fileMap.Load(path)
		_, err = fi.Write(content.([]byte))
	}

	return err
}
