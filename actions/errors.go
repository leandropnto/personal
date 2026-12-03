package actions

type InputError struct {
	Field    string
	Message  string
	Conflict bool
}

func (e *InputError) Error() string { return e.Message }

func invalid(field, message string) error { return &InputError{Field: field, Message: message} }
func conflict(field, message string) error {
	return &InputError{Field: field, Message: message, Conflict: true}
}
