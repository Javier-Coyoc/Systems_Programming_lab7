package main

// Validator holds a map of validation error messages.
type Validator struct {
	Errors map[string]string
}

// newValidator creates a fresh Validator with an empty error map.
func newValidator() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

// Valid returns true if there are no errors.
func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

// Check adds an error message for a field if the condition is false.
func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		if _, exists := v.Errors[field]; !exists {
			v.Errors[field] = message
		}
	}
}

// between is a generic helper used by Check — works for int, int16, float64 etc.
func between[T int | int16 | int32 | int64 | float32 | float64](val, min, max T) bool {
	return val >= min && val <= max
}
