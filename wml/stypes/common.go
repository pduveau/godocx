package stypes

const (
	ColorIndexAuto        = "auto"
	ColorIndexBlack       = "black"
	ColorIndexBlue        = "blue"
	ColorIndexBrightGreen = "green"
	ColorIndexDarkBlue    = "darkBlue"
	ColorIndexDarkRed     = "darkRed"
	ColorIndexDarkYellow  = "darkYellow"
	ColorIndexGray25      = "lightGray"
	ColorIndexGray50      = "darkGray"
	ColorIndexGreen       = "darkGreen"
	ColorIndexMagenta     = "magenta"
	ColorIndexRed         = "red"
	ColorIndexDarkCyan    = "darkCyan"
	ColorIndexCyan        = "cyan"
	ColorIndexDarkMagenta = "darkMagenta"
	ColorIndexWhite       = "white"
	ColorIndexYellow      = "yellow"
)

func NewString(value string) *string {
	return &value
}

func NewUint64(value uint64) *uint64 {
	return &value
}

func NewInt64(value int64) *int64 {
	return &value
}

func NewUint(value uint) *uint {
	return &value
}

func NewInt(value int) *int {
	return &value
}

func NewBool(value bool) *bool {
	return &value
}
