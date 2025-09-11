package constants

type BORDER int

const (
	BORDER_TOP    BORDER = 1  // Top border of the table
	BORDER_LEFT   BORDER = 2  // Left border of the table
	BORDER_BOTTOM BORDER = 4  // Bottom border of the table
	BORDER_RIGHT  BORDER = 8  // Right border of the table
	BORDER_EXTERN BORDER = 15 // All external borders of the table

	BORDER_INSIDEH BORDER = 16 // Inside horizontal cell border
	BORDER_INSIDEV BORDER = 32 // Inside vertical cell border
	BORDER_INSIDE  BORDER = 48 // Horizontal and vertical inside cell borders

	BORDER_ALL BORDER = 63 // Inside and external borders

	BORDER_TL2BR BORDER = 64  // Inside vertical cell border
	BORDER_TR2BL BORDER = 128 // Inside vertical cell border
)

type MARGIN int

const (
	MARGIN_TOP    MARGIN = 1  // Top border of the table
	MARGIN_LEFT   MARGIN = 2  // Left border of the table
	MARGIN_BOTTOM MARGIN = 4  // Bottom border of the table
	MARGIN_RIGHT  MARGIN = 8  // Right border of the table
	MARGIN_ALL    MARGIN = 15 // All external borders of the table
)
