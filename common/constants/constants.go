// Package constants provides constant values related to OpenXML namespaces, relationships, and other attributes.
package constants

import "encoding/xml"

var XMLHeader = []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")

const (
	OFFICE_DOC_TYPE    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	CORE_PROP_TYPE     = "http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties"
	EXTENDED_PROP_TYPE = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties"
	STYLES_TYPE        = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles"
	HEADER_TYPE        = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/header"
	FOOTER_TYPE        = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer"
)

var (
	DrawingMLMainNS = "http://schemas.openxmlformats.org/drawingml/2006/main"
	DrawingMLPicNS  = "http://schemas.openxmlformats.org/drawingml/2006/picture"

	NameSpaceDrawing2016SVG         = xml.Attr{Name: xml.Name{Local: "asvg", Space: "xmlns"}, Value: "http://schemas.microsoft.com/office/drawing/2016/SVG/main"}
	NameSpaceDrawingML              = xml.Attr{Name: xml.Name{Local: "a", Space: "xmlns"}, Value: "http://schemas.openxmlformats.org/drawingml/2006/main"}
	NameSpaceDrawingMLA14           = xml.Attr{Name: xml.Name{Local: "a14", Space: "xmlns"}, Value: "http://schemas.microsoft.com/office/drawing/2010/main"}
	NameSpaceDrawingMLChart         = xml.Attr{Name: xml.Name{Local: "c", Space: "xmlns"}, Value: "http://schemas.openxmlformats.org/drawingml/2006/chart"}
	NameSpaceDrawingMLSlicer        = xml.Attr{Name: xml.Name{Local: "sle", Space: "xmlns"}, Value: "http://schemas.microsoft.com/office/drawing/2010/slicer"}
	NameSpaceDrawingMLSlicerX15     = xml.Attr{Name: xml.Name{Local: "sle15", Space: "xmlns"}, Value: "http://schemas.microsoft.com/office/drawing/2012/slicer"}
	SourceRelationshipChart20070802 = xml.Attr{Name: xml.Name{Local: "c14", Space: "xmlns"}, Value: "http://schemas.microsoft.com/office/drawing/2007/8/2/chart"}
	SourceRelationshipChart2014     = xml.Attr{Name: xml.Name{Local: "c16", Space: "xmlns"}, Value: "http://schemas.microsoft.com/office/drawing/2014/chart"}
	SourceRelationshipChart201506   = xml.Attr{Name: xml.Name{Local: "c16r2", Space: "xmlns"}, Value: "http://schemas.microsoft.com/office/drawing/2015/06/chart"}
	SourceRelationshipCompatibility = xml.Attr{Name: xml.Name{Local: "mc", Space: "xmlns"}, Value: "http://schemas.openxmlformats.org/markup-compatibility/2006"}
)

const (
	XMLNS          = `http://schemas.openxmlformats.org/package/2006/relationships`
	HyperLinkStyle = "Hyperlink"
)

const (
	WMLNamespace    = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	AltWMLNamespace = "http://purl.oclc.org/ooxml/wordprocessingml/main"

	WMLDrawingNS = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
)

// Relationships
const (
	SourceRelationshipImage     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"
	SourceRelationshipHyperLink = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink"
	SourceRelationshipHeader    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/header"
	SourceRelationshipFooter    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer"
)

const (
	XMLNS_W = `http://schemas.openxmlformats.org/wordprocessingml/2006/main`
	XMLNS_R = `http://schemas.openxmlformats.org/officeDocument/2006/relationships`
)

const MediaPath = "word/media/"

const ConentTypeFileIdx = "[Content_Types].xml"
