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

// The function adds an XML header to the encoded data.
func marshalFile(data any) ([]byte, error) {
	body, err := xml.Marshal(data)
	if err != nil {
		return nil, err
	}

	out := append(constants.XMLHeader, body...)
	return out, nil
}

// writeToZip provides a function to write to zip.Writer
func writeToZip(rd *RootDoc, zw *zip.Writer) (err error) {

	var (
		files []string
		data  []byte
	)

	data, err = marshalFile(rd.contentType)
	if err != nil {
		return
	}
	rd.fileMap.Store(constants.ConentTypeFileIdx, data)

	data, err = marshalFile(rd.document.docRels)
	if err != nil {
		return
	}
	rd.fileMap.Store(rd.document.docRels.filename, data)

	data, err = marshalFile(rd.rootRels)
	if err != nil {
		return
	}
	rd.fileMap.Store(rd.rootRels.filename, data)

	data, err = marshalFile(rd.document)
	if err != nil {
		return
	}
	rd.fileMap.Store(rd.document.filename, data)

	data, err = marshalFile(rd.CoreProps)
	if err != nil {
		return
	}
	rd.fileMap.Store(rd.CoreProps.filename, data)

	data, err = marshalFile(rd.styles.ct)
	if err != nil {
		return
	}
	rd.fileMap.Store(rd.styles.filename, data)

	// Serialize headers and footers
	for _, hf := range rd.headersFooters {
		data, err = marshalFile(hf)
		if err != nil {
			return
		}
		rd.fileMap.Store(hf.filename, data)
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

	return
}
