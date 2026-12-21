package errs

import "errors"

type FieldViolation struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
	Param  string `json:"param,omitempty"`
}

type Details struct {
	FieldViolations []FieldViolation `json:"fieldViolations,omitempty"`
}

type detailedError struct {
	err     error
	details Details
}

func (e *detailedError) Error() string { return e.err.Error() }

func (e *detailedError) Unwrap() error { return e.err }

func WithDetails(err error, details Details) error {
	if err == nil {
		return nil
	}

	return &detailedError{err: err, details: details}
}

func DetailsOf(err error) (Details, bool) {
	var detailed *detailedError
	if errors.As(err, &detailed) {
		return detailed.details, true
	}

	return Details{}, false
}
