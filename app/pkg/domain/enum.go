package domain

// Values returns a list of enum values as plain strings, for a schema's column and a form's options.
func Values[T ~string](list []T) []string {
	values := make([]string, len(list))
	for i, value := range list {
		values[i] = string(value)
	}
	return values
}
