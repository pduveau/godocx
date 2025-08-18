package constants

import "bytes"

const (
	StrictNameSpaceDocumentPropertiesVariantTypes = "http://purl.oclc.org/ooxml/officeDocument/docPropsVTypes"
	NameSpaceDocumentPropertiesVariantTypes       = "http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes"

	StrictNameSpaceDrawingMLMain = "http://purl.oclc.org/ooxml/drawingml/main"
	NameSpaceDrawingMLMain       = "http://schemas.openxmlformats.org/drawingml/2006/main"

	StrictNameSpaceExtendedProperties = "http://purl.oclc.org/ooxml/officeDocument/extendedProperties"
	NameSpaceExtendedProperties       = "http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"

	StrictSourceRelationship = "http://purl.oclc.org/ooxml/officeDocument/relationships"
	SourceRelationship       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"

	StrictSourceRelationshipChart = "http://purl.oclc.org/ooxml/officeDocument/relationships/chart"
	SourceRelationshipChart       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/chart"

	StrictSourceRelationshipComments = "http://purl.oclc.org/ooxml/officeDocument/relationships/comments"
	SourceRelationshipComments       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/comments"

	StrictSourceRelationshipExtendProperties = "http://purl.oclc.org/ooxml/officeDocument/relationships/extendedProperties"
	SourceRelationshipExtendProperties       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties"

	StrictSourceRelationshipImage = "http://purl.oclc.org/ooxml/officeDocument/relationships/image"
	// constant.go

	StrictSourceRelationshipOfficeDocument = "http://purl.oclc.org/ooxml/officeDocument/relationships/officeDocument"
	SourceRelationshipOfficeDocument       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
)

func TranslateNamespace(content []byte) []byte {
	namespaceTranslationDic := map[string]string{
		StrictNameSpaceDocumentPropertiesVariantTypes: NameSpaceDocumentPropertiesVariantTypes,
		StrictNameSpaceDrawingMLMain:                  NameSpaceDrawingMLMain,
		StrictNameSpaceExtendedProperties:             NameSpaceExtendedProperties,
		StrictSourceRelationship:                      SourceRelationship,
		StrictSourceRelationshipChart:                 SourceRelationshipChart,
		StrictSourceRelationshipComments:              SourceRelationshipComments,
		StrictSourceRelationshipExtendProperties:      SourceRelationshipExtendProperties,
		StrictSourceRelationshipImage:                 SourceRelationshipImage,
		StrictSourceRelationshipOfficeDocument:        SourceRelationshipOfficeDocument,
	}
	for s, n := range namespaceTranslationDic {
		content = bytes.ReplaceAll(content, []byte(s), []byte(n))
	}
	return content
}

var NSToLocal = map[string]string{
	"http://schemas.microsoft.com/office/word/2010/wordprocessingCanvas":     "wpc",
	"http://schemas.microsoft.com/office/drawing/2014/chartex":               "cx",
	"http://schemas.microsoft.com/office/drawing/2015/9/8/chartex":           "cx1",
	"http://schemas.microsoft.com/office/drawing/2015/10/21/chartex":         "cx2",
	"http://schemas.microsoft.com/office/drawing/2016/5/9/chartex":           "cx3",
	"http://schemas.microsoft.com/office/drawing/2016/5/10/chartex":          "cx4",
	"http://schemas.microsoft.com/office/drawing/2016/5/11/chartex":          "cx5",
	"http://schemas.microsoft.com/office/drawing/2016/5/12/chartex":          "cx6",
	"http://schemas.microsoft.com/office/drawing/2016/5/13/chartex":          "cx7",
	"http://schemas.microsoft.com/office/drawing/2016/5/14/chartex":          "cx8",
	"http://schemas.microsoft.com/office/drawing/2016/ink":                   "aink",
	"http://schemas.microsoft.com/office/drawing/2017/model3d":               "am3d",
	"urn:schemas-microsoft-com:office:office":                                "o",
	"http://schemas.microsoft.com/office/2019/extlst":                        "oel",
	"http://schemas.openxmlformats.org/officeDocument/2006/relationships":    "r",
	"http://schemas.openxmlformats.org/officeDocument/2006/math":             "m",
	"urn:schemas-microsoft-com:vml":                                          "v",
	"http://schemas.microsoft.com/office/word/2010/wordprocessingDrawing":    "wp14",
	"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing": "wp",
	"urn:schemas-microsoft-com:office:word":                                  "w10",

	// Word Processing
	"http://schemas.openxmlformats.org/wordprocessingml/2006/main": "w",

	"http://schemas.microsoft.com/office/word/2010/wordml":               "w14",
	"http://schemas.microsoft.com/office/word/2012/wordml":               "w15",
	"http://schemas.microsoft.com/office/word/2018/wordml/cex":           "w16cex",
	"http://schemas.microsoft.com/office/word/2016/wordml/cid":           "w16cid",
	"http://schemas.microsoft.com/office/word/2018/wordml":               "w16",
	"http://schemas.microsoft.com/office/word/2023/wordml/word16du":      "w16du",
	"http://schemas.microsoft.com/office/word/2020/wordml/sdtdatahash":   "w16sdtdh",
	"http://schemas.microsoft.com/office/word/2024/wordml/sdtformatlock": "w16sdtfl",
	"http://schemas.microsoft.com/office/word/2015/wordml/symex":         "w16se",
	"http://schemas.microsoft.com/office/word/2010/wordprocessingGroup":  "wpg",
	"http://schemas.microsoft.com/office/word/2010/wordprocessingInk":    "wpi",
	"http://schemas.microsoft.com/office/word/2006/wordml":               "wne",
	"http://schemas.microsoft.com/office/word/2010/wordprocessingShape":  "wps",

	// Document Properties
	"http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes": "vt",

	// DrawingML
	"http://schemas.openxmlformats.org/drawingml/2006/main":    "a",
	"http://schemas.openxmlformats.org/drawingml/2006/chart":   "c",
	"http://schemas.openxmlformats.org/drawingml/2006/diagram": "dgm",

	// DrawingML Compatibility
	"http://schemas.openxmlformats.org/drawingml/2006/compatibility": "compat",

	// DrawingML Picture
	"http://schemas.openxmlformats.org/drawingml/2006/picture": "pic",

	// Microsoft Drawing
	"http://schemas.microsoft.com/office/drawing/2010/main":          "a14",
	"http://schemas.microsoft.com/office/drawing/2010/compatibility": "compat14",
	"http://schemas.microsoft.com/office/drawing/2016/SVG/main":      "asvg",

	// Microsoft Office Relationships
	"http://schemas.microsoft.com/office/2006/relationships": "r2006",
	"http://schemas.microsoft.com/office/2011/relationships": "r2011",

	// Microsoft Office Compatibility Relationships
	"http://schemas.openxmlformats.org/officeDocument/2006/relationships/slicer": "sle",
	"http://schemas.microsoft.com/office/drawing/2010/relationships":             "r14",

	// Markup Compatibility
	"http://schemas.openxmlformats.org/markup-compatibility/2006": "mc",

	// Theme
	"http://schemas.openxmlformats.org/drawingml/2006/main/theme": "thm",

	// Word Processing Styles
	"http://schemas.openxmlformats.org/officeDocument/2006/styles": "s",

	// Word properties
	"http://schemas.openxmlformats.org/package/2006/metadata/core-properties": "cp",
	"http://purl.org/dc/elements/1.1/":                                        "dc",
	"http://purl.org/dc/terms/":                                               "dcterms",
	"http://purl.org/dc/dcmitype/":                                            "dcmitype",
	"http://www.w3.org/2001/XMLSchema-instance":                               "xsi",
}
