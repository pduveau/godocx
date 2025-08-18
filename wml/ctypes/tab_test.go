package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestTab_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.Tab
		expected string
	}{
		{
			name: "With all attributes",
			input: ctypes.Tab{
				Val:        stypes.CustTabStopCenter,
				Position:   720,
				LeaderChar: stypes.NewCustLeadChar(stypes.CustLeadCharDot),
			},
			expected: `<w:tab w:val="center" w:pos="720" w:leader="dot"></w:tab>`,
		},
		{
			name: "Without optional attributes",
			input: ctypes.Tab{
				Val:      stypes.CustTabStopRight,
				Position: 1440,
			},
			expected: `<w:tab w:val="right" w:pos="1440"></w:tab>`,
		},
		{
			name:     "Empty struct",
			input:    ctypes.Tab{},
			expected: `<w:tab w:val="" w:pos="0"></w:tab>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:tab"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}
func TestTab_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.Tab
	}{
		{
			name:     "With all attributes",
			inputXML: `<w:tab w:val="center" w:pos="720" w:leader="dot"></w:tab>`,
			expected: ctypes.Tab{
				Val:        stypes.CustTabStopCenter,
				Position:   720,
				LeaderChar: stypes.NewCustLeadChar(stypes.CustLeadCharDot),
			},
		},
		{
			name:     "Without optional attributes",
			inputXML: `<w:tab w:val="right" w:pos="1440"></w:tab>`,
			expected: ctypes.Tab{
				Val:      stypes.CustTabStopRight,
				Position: 1440,
			},
		},
		{
			name:     "Empty struct",
			inputXML: `<w:tab></w:tab>`,
			expected: ctypes.Tab{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.Tab

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
func TestTabs_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		tabs     ctypes.Tabs
		expected string
	}{
		{
			name:     "Empty ctypes.Tabs",
			tabs:     ctypes.Tabs{},
			expected: ``,
		},
		{
			name: "Tabs with Multiplectypes.Tab elements",
			tabs: ctypes.Tabs{
				Tab: []ctypes.Tab{
					{Val: stypes.CustTabStopCenter, Position: 100, LeaderChar: stypes.NewCustLeadChar(stypes.CustLeadCharDot)},
					{Val: stypes.CustTabStopLeft, Position: 200, LeaderChar: stypes.NewCustLeadChar(stypes.CustLeadCharHyphen)},
				},
			},
			expected: `<w:tabs><w:tab w:val="center" w:pos="100" w:leader="dot"></w:tab><w:tab w:val="left" w:pos="200" w:leader="hyphen"></w:tab></w:tabs>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			xmlBytes, err := xml.Marshal(tt.tabs)
			if err != nil {
				t.Fatalf("Unexpected error during Marshal: %v", err)
			}

			actual := strings.TrimSpace(string(xmlBytes))
			if actual != tt.expected {
				t.Fatalf("Unexpected XML output: expected '%s' but got '%s'", tt.expected, actual)
			}
		})
	}
}
func TestTabs_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		xmlInput string
		expected ctypes.Tabs
	}{
		{
			name:     "Empty ctypes.Tabs",
			xmlInput: `<w:tabs></w:tabs>`,
			expected: ctypes.Tabs{},
		},
		{
			name: "Tabs with Multiplectypes.Tab elements",
			xmlInput: `<tabs>
                <w:tab val="center" pos="100" leader="dot"/>
                <w:tab val="left" pos="200" leader="hyphen"/>
            </tabs>`,
			expected: ctypes.Tabs{
				Tab: []ctypes.Tab{
					{Val: stypes.CustTabStopCenter, Position: 100, LeaderChar: stypes.NewCustLeadChar(stypes.CustLeadCharDot)},
					{Val: stypes.CustTabStopLeft, Position: 200, LeaderChar: stypes.NewCustLeadChar(stypes.CustLeadCharHyphen)},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.Tabs
			err := xml.Unmarshal([]byte(tt.xmlInput), &result)
			if err != nil {
				t.Fatalf("Unexpected error during Unmarshal: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
