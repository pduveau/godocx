package docx

import (
	"bytes"
	"encoding/xml"

	"github.com/pduveau/godocx/common/constants"
)

type decodeDcTerms struct {
	Text string `xml:",chardata"`
	Type string `xml:"type,attr"`
}

func (ddt decodeDcTerms) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "xsi:type"}, Value: ddt.Type})
	return e.EncodeElement(ddt.Text, start)
}

// sourceCoreProps is an intermediate structure used for decoding XML data related to core properties.
type CoreProperties struct {
	XMLName        xml.Name      `xml:"http://schemas.openxmlformats.org/package/2006/metadata/core-properties coreProperties"`
	Title          string        `xml:"http://purl.org/dc/elements/1.1/ title,omitempty"`
	Subject        string        `xml:"http://purl.org/dc/elements/1.1/ subject,omitempty"`
	Creator        string        `xml:"http://purl.org/dc/elements/1.1/ creator,omitempty"`
	Keywords       string        `xml:"http://schemas.openxmlformats.org/package/2006/metadata/core-properties keywords,omitempty"`
	Description    string        `xml:"http://purl.org/dc/elements/1.1/ description,omitempty"`
	LastModifiedBy string        `xml:"http://schemas.openxmlformats.org/package/2006/metadata/core-properties lastModifiedBy,omitempty"`
	Revision       string        `xml:"http://schemas.openxmlformats.org/package/2006/metadata/core-properties revision,omitempty"`
	Created        decodeDcTerms `xml:"http://purl.org/dc/terms/ created,omitempty"`
	Modified       decodeDcTerms `xml:"http://purl.org/dc/terms/ modified,omitempty"`
	Category       string        `xml:"http://schemas.openxmlformats.org/package/2006/metadata/core-properties category,omitempty"`
	ContentStatus  string        `xml:"http://schemas.openxmlformats.org/package/2006/metadata/core-properties contentStatus,omitempty"`
	filename       string
}

var propsAttrsOrder = []string{
	"xmlns:cp", "http://schemas.openxmlformats.org/package/2006/metadata/core-properties",
	"xmlns:dc", "http://purl.org/dc/elements/1.1/",
	"xmlns:dcterms", "http://purl.org/dc/terms/",
	"xmlns:dcmitype", "http://purl.org/dc/dcmitype/",
	"xmlns:xsi", "http://www.w3.org/2001/XMLSchema-instance",
}

func (cp CoreProperties) MarshalXML(e *xml.Encoder, start xml.StartElement) (err error) {
	start.Name.Local = "cp:coreProperties"

	for i := 0; i < len(propsAttrsOrder); {
		attr := xml.Attr{Name: xml.Name{Local: propsAttrsOrder[i]}, Value: propsAttrsOrder[i+1]}
		start.Attr = append(start.Attr, attr)
		i += 2
	}

	err = e.EncodeToken(start)
	if err != nil {
		return err
	}

	if cp.Title != "" {
		err = e.EncodeElement(cp.Title, xml.StartElement{Name: xml.Name{Local: "dc:title"}})
		if err != nil {
			return err
		}
	}
	if cp.Subject != "" {
		err = e.EncodeElement(cp.Subject, xml.StartElement{Name: xml.Name{Local: "dc:subject"}})
		if err != nil {
			return err
		}
	}
	if cp.Creator != "" {
		err = e.EncodeElement(cp.Creator, xml.StartElement{Name: xml.Name{Local: "dc:creator"}})
		if err != nil {
			return err
		}
	}
	if cp.Keywords != "" {
		err = e.EncodeElement(cp.Keywords, xml.StartElement{Name: xml.Name{Local: "cp:keywords"}})
		if err != nil {
			return err
		}
	}
	if cp.Description != "" {
		err = e.EncodeElement(cp.Description, xml.StartElement{Name: xml.Name{Local: "dc:description"}})
		if err != nil {
			return err
		}
	}
	if cp.LastModifiedBy != "" {
		err = e.EncodeElement(cp.LastModifiedBy, xml.StartElement{Name: xml.Name{Local: "cp:lastModifiedBy"}})
		if err != nil {
			return err
		}
	}
	if cp.Revision != "" {
		err = e.EncodeElement(cp.Revision, xml.StartElement{Name: xml.Name{Local: "cp:revision"}})
		if err != nil {
			return err
		}
	}

	err = e.EncodeElement(cp.Created, xml.StartElement{Name: xml.Name{Local: "dcterms:created"}})
	if err != nil {
		return err
	}
	err = e.EncodeElement(cp.Modified, xml.StartElement{Name: xml.Name{Local: "dcterms:modified"}})
	if err != nil {
		return err
	}

	if cp.Category != "" {
		err = e.EncodeElement(cp.Category, xml.StartElement{Name: xml.Name{Local: "cp:category"}})
		if err != nil {
			return err
		}
	}
	if cp.ContentStatus != "" {
		err = e.EncodeElement(cp.ContentStatus, xml.StartElement{Name: xml.Name{Local: "cp:contentStatus"}})
		if err != nil {
			return err
		}
	}
	return e.EncodeToken(xml.EndElement{Name: start.Name})
}

// LoadDocProps decodes the provided XML data and returns a CoreProperties instance.
// It is used to load core properties from the document file.
//
// Parameters:
//   - filename: The XML data representing the core properties of the document.
//   - fileBytes: The XML data representing the core properties of the document.
//
// Returns:
//   - err: An error, if any occurred during the decoding process.
func (rd *RootDoc) loadDocProps(filename string, fileBytes []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(constants.TranslateNamespace(fileBytes)))
	rd.CoreProps.filename = filename
	return dec.Decode(&rd.CoreProps)
}
