package shapes

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlst"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestTile_MarshalXML(t *testing.T) {
	tests := []struct {
		tile     Tile
		expected string
	}{
		{Tile{}, `<a:tile></a:tile>`},                                                                   // Empty Tile should produce empty element
		{Tile{Tx: stypes.NewInt64(100)}, `<a:tile tx="100"></a:tile>`},                                  // Only Tx attribute
		{Tile{Ty: stypes.NewInt64(200)}, `<a:tile ty="200"></a:tile>`},                                  // Only Ty attribute
		{Tile{Sx: stypes.NewInt(50)}, `<a:tile sx="50"></a:tile>`},                                      // Only Sx attribute
		{Tile{Sy: stypes.NewInt(75)}, `<a:tile sy="75"></a:tile>`},                                      // Only Sy attribute
		{Tile{Flip: dmlst.NewTileFlipMode(dmlst.TileFlipModeHorizontal)}, `<a:tile flip="x"></a:tile>`}, // Only Flip attribute
		{Tile{Algn: dmlst.NewRectAlignment(dmlst.RectAlignmentCenter)}, `<a:tile algn="ctr"></a:tile>`}, // Only Algn attribute
		{Tile{
			Tx:   stypes.NewInt64(100),
			Ty:   stypes.NewInt64(200),
			Sx:   stypes.NewInt(50),
			Sy:   stypes.NewInt(75),
			Flip: dmlst.NewTileFlipMode(dmlst.TileFlipModeBoth),
			Algn: dmlst.NewRectAlignment(dmlst.RectAlignmentBottomRight),
		}, `<a:tile tx="100" ty="200" sx="50" sy="75" flip="xy" algn="br"></a:tile>`}, // All attributes
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			output, err := xml.Marshal(tt.tile)
			if err != nil {
				t.Fatalf("Error marshalling XML: %v", err)
			}

			if string(output) != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot XML:\n%s", tt.expected, output)
			}
		})
	}
}

func TestTile_UnmarshalXML(t *testing.T) {
	tests := []struct {
		xmlInput    string
		expected    Tile
		expectError bool
	}{
		{`<a:tile></a:tile>`, Tile{}, false},
		{`<a:tile tx="100"></a:tile>`, Tile{Tx: stypes.NewInt64(100)}, false},
		{`<a:tile ty="200"></a:tile>`, Tile{Ty: stypes.NewInt64(200)}, false},
		{`<a:tile sx="50"></a:tile>`, Tile{Sx: stypes.NewInt(50)}, false},
		{`<a:tile sy="75"></a:tile>`, Tile{Sy: stypes.NewInt(75)}, false},
		{`<a:tile flip="x"></a:tile>`, Tile{Flip: dmlst.NewTileFlipMode(dmlst.TileFlipModeHorizontal)}, false},
		{`<a:tile algn="ctr"></a:tile>`, Tile{Algn: dmlst.NewRectAlignment(dmlst.RectAlignmentCenter)}, false},
		{`<a:tile tx="100" ty="200" sx="50" sy="75" flip="xy" algn="br"></a:tile>`, Tile{
			Tx:   stypes.NewInt64(100),
			Ty:   stypes.NewInt64(200),
			Sx:   stypes.NewInt(50),
			Sy:   stypes.NewInt(75),
			Flip: dmlst.NewTileFlipMode(dmlst.TileFlipModeBoth),
			Algn: dmlst.NewRectAlignment(dmlst.RectAlignmentBottomRight),
		}, false},
		{`<a:tile tx="invalid"></a:tile>`, Tile{}, true},         // Expect error for invalid Tx attribute
		{`<a:tile unknownAttr="value"></a:tile>`, Tile{}, false}, // Unknown attribute should be ignored
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			var tile Tile
			err := xml.Unmarshal([]byte(tt.xmlInput), &tile)
			if tt.expectError {
				if err == nil {
					t.Fatalf("Expected error but got none")
				}
				// Test passed as error was expected and occurred
				return
			}

			if err != nil {
				t.Fatalf("Error unmarshalling XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, tile, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
