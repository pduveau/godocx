package docx

type ErrorInvalidStyleDefinition struct{}

func (e *ErrorInvalidStyleDefinition) Error() string {
	return "invalid style definition"
}

type ErrorDifferentTypeStyleAlreadyExists struct{}

func (e *ErrorDifferentTypeStyleAlreadyExists) Error() string {
	return "a style with same ID but different type already exists"
}
