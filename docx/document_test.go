package docx_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/pduveau/godocx/docx"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestDocument_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    docx.Document
		expected []string
	}{
		{
			name: "With Background and Body",
			input: docx.Document{
				Background: &docx.Background{
					Color:      stypes.NewString("FF0000"),
					ThemeColor: stypes.NewThemeColor(stypes.ThemeColorAccent1),
					ThemeTint:  stypes.NewString("500"),
					ThemeShade: stypes.NewString("200"),
				},
				Body: &docx.Body{},
			},
			expected: []string{
				`<w:background w:color="FF0000" w:themeColor="accent1" w:themeTint="500" w:themeShade="200"></w:background>`,
				`<w:body></w:body>`,
				"http://schemas.microsoft.com/office/word/2010/wordprocessingCanvas",
				"http://schemas.microsoft.com/office/drawing/2014/chartex",
				"http://schemas.microsoft.com/office/drawing/2015/9/8/chartex",
				"http://schemas.microsoft.com/office/drawing/2015/10/21/chartex",
				"http://schemas.microsoft.com/office/drawing/2016/5/9/chartex",
				"http://schemas.microsoft.com/office/drawing/2016/5/10/chartex",
				"http://schemas.microsoft.com/office/drawing/2016/5/11/chartex",
				"http://schemas.microsoft.com/office/drawing/2016/5/12/chartex",
				"http://schemas.microsoft.com/office/drawing/2016/5/13/chartex",
				"http://schemas.microsoft.com/office/drawing/2016/5/14/chartex",
				"http://schemas.openxmlformats.org/markup-compatibility/2006",
				"http://schemas.microsoft.com/office/drawing/2016/ink",
				"http://schemas.microsoft.com/office/drawing/2017/model3d",
				"urn:schemas-microsoft-com:office:office",
				"http://schemas.microsoft.com/office/2019/extlst",
				"http://schemas.openxmlformats.org/officeDocument/2006/relationships",
				"http://schemas.openxmlformats.org/officeDocument/2006/math",
				"urn:schemas-microsoft-com:vml",
				"http://schemas.microsoft.com/office/word/2010/wordprocessingDrawing",
				"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing",
				"urn:schemas-microsoft-com:office:word",
				"http://schemas.openxmlformats.org/wordprocessingml/2006/main",
				"http://schemas.microsoft.com/office/word/2010/wordml",
				"http://schemas.microsoft.com/office/word/2012/wordml",
				"http://schemas.microsoft.com/office/word/2018/wordml/cex",
				"http://schemas.microsoft.com/office/word/2016/wordml/cid",
				"http://schemas.microsoft.com/office/word/2018/wordml",
				"http://schemas.microsoft.com/office/word/2023/wordml/word16du",
				"http://schemas.microsoft.com/office/word/2020/wordml/sdtdatahash",
				"http://schemas.microsoft.com/office/word/2024/wordml/sdtformatlock",
				"http://schemas.microsoft.com/office/word/2015/wordml/symex",
				"http://schemas.microsoft.com/office/word/2010/wordprocessingGroup",
				"http://schemas.microsoft.com/office/word/2010/wordprocessingInk",
				"http://schemas.microsoft.com/office/word/2006/wordml",
				"http://schemas.microsoft.com/office/word/2010/wordprocessingShape",
				"w14 w15 w16se w16cid w16 w16cex w16sdtdh w16sdtfl w16du wp14",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:document"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()
			actual := result.String()

			for _, exp := range tt.expected {
				if !strings.Contains(actual, exp) {
					t.Errorf("Expected XML part not found in actual XML:\nExpected part: %s\nActual XML: %s", exp, actual)
				}
			}
		})
	}
}
