package gojsonq

import (
	"encoding/json"
	"fmt"
)

// As converts a Result to T. Values already of type T are returned directly;
// other values are converted using the standard JSON encoding rules.
func As[T any](result *Result) (T, error) {
	var zero T
	if result == nil {
		return zero, fmt.Errorf("gojsonq: cannot convert a nil result")
	}
	if value, ok := result.value.(T); ok {
		return value, nil
	}

	data, err := json.Marshal(result.value)
	if err != nil {
		return zero, err
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return zero, err
	}
	return value, nil
}

// Get runs a query and converts its result to T.
func Get[T any](query *JSONQ) (T, error) {
	var zero T
	if query == nil {
		return zero, fmt.Errorf("gojsonq: cannot get a result from a nil query")
	}
	result, err := query.GetR()
	if err != nil {
		return zero, err
	}
	return As[T](result)
}
