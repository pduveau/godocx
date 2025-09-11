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
	Revision       string        `xml:"http://schemas.openxmlformats.org/package/2006/metadata/core-properties revision,omitempty,omitempty"`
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

// ExtendedProperties represents extended properties of a document, such as application details and statistics.
// It is used to store additional metadata information about the document.
// type ExtendedProperties struct {
// 	Application       string
// 	ScaleCrop         bool
// 	DocSecurity       int
// 	Company           string
// 	LinksUpToDate     bool
// 	HyperlinksChanged bool
// 	AppVersion        string
// }

// ctExtendedProperties is the structure used for encoding extended properties data to XML.
// type ctExtendedProperties struct {
// 	filename             string
// 	XMLName              xml.Name       `xml:"http://schemas.openxmlformats.org/officeDocument/2006/extended-properties Properties"`
// 	VT                   string         `xml:"xmlns:vt,attr"`
// 	Template             *string        `xml:"Template,omitempty"`
// 	TotalTime            *int           `xml:"TotalTime,omitempty"`
// 	Pages                *int           `xml:"Pages,omitempty"`
// 	Words                *int           `xml:"Words,omitempty"`
// 	Characters           *int           `xml:"Characters,omitempty"`
// 	Application          *string        `xml:"Application,omitempty"`
// 	DocSecurity          *int           `xml:"DocSecurity,omitempty"`
// 	Lines                *int           `xml:"Lines,omitempty"`
// 	Paragraphs           *int           `xml:"Paragraphs,omitempty"`
// 	ScaleCrop            *bool          `xml:"ScaleCrop,omitempty"`
// 	HeadingPairs         *HeadingPairs  `xml:"HeadingPairs,omitempty"`
// 	TitlesOfParts        *TitlesOfParts `xml:"TitlesOfParts,omitempty"`
// 	Manager              *string        `xml:"Manager,omitempty"`
// 	Company              *string        `xml:"Company,omitempty"`
// 	LinksUpToDate        *bool          `xml:"LinksUpToDate,omitempty"`
// 	CharactersWithSpaces *int           `xml:"CharactersWithSpaces,omitempty"`
// 	SharedDoc            *bool          `xml:"SharedDoc,omitempty"`
// 	HyperlinkBase        *string        `xml:"HyperlinkBase,omitempty"`
// 	HyperlinksChanged    *bool          `xml:"HyperlinksChanged,omitempty"`
// 	AppVersion           *string        `xml:"AppVersion,omitempty"`
// }

// HeadingPairs represents a set of heading pairs used in extended properties.
// type HeadingPairs struct {
// 	Vector Vector `xml:"HeadingPairs"`
// }

// TitlesOfParts represents a set of titles of parts used in extended properties.
// type TitlesOfParts struct {
// 	Vector Vector `xml:"TitlesOfParts"`
// }

// Vector represents a vector structure used in extended properties.
// type Vector struct {
// 	Size     int       `xml:"size,attr"`
// 	BaseType string    `xml:"baseType,attr"`
// 	Variant  []Variant `xml:"variant,omitempty"`
// }

// Variant represents a variant structure used in extended properties.
// type Variant struct {
// 	LPStr string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes lpstr,omitempty"`
// 	I4    int    `xml:"http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes i4,omitempty"`
// }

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
