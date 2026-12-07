package coresignal

import (
	"bytes"
	"encoding/json"
	"slices"
)

// Filter is the value of one search filter: one value, a list of values, or null, which finds the records without a
// value for the field. Set it with Value, Values or Null. For a number filter, name its type, as in Value[int64](50):
// Go takes the type of a plain 50 as int. The filter structs leave an unset Filter out of the request; anywhere else,
// such as in a map, writing an unset Filter as JSON fails instead of sending it as null.
type Filter[T any] struct {
	values []T
	state  filterState
}

type filterState uint8

const (
	filterUnset filterState = iota
	filterOne
	filterList
	filterNull
)

// Value sets a filter to one value.
func Value[T any](value T) Filter[T] {
	return Filter[T]{values: []T{value}, state: filterOne}
}

// Values sets a filter to a list of values, for the filters that take a list.
func Values[T any](values ...T) Filter[T] {
	return Filter[T]{values: slices.Clone(values), state: filterList}
}

// Null sets a filter to null, which finds the records without a value for the field.
func Null[T any]() Filter[T] {
	return Filter[T]{state: filterNull}
}

// IsZero reports whether the filter is unset. The json option omitzero uses it to leave an unset filter out.
func (f Filter[T]) IsZero() bool {
	return f.state == filterUnset
}

// MarshalJSON writes the filter as the API takes it: the value, the list, or null. An unset filter gives an error
// that wraps ErrInvalidArgument, since null would find only the records without a value.
func (f Filter[T]) MarshalJSON() ([]byte, error) {
	switch f.state {
	case filterOne:
		return json.Marshal(f.values[0])
	case filterList:
		if f.values == nil {
			return []byte("[]"), nil
		}
		return json.Marshal(f.values)
	case filterNull:
		return []byte("null"), nil
	default:
		return nil, invalidArgument("a filter must be set with Value, Values or Null before it is sent")
	}
}

// UnmarshalJSON reads a filter written as the API takes it, so filters can be kept in a JSON file.
func (f *Filter[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	switch {
	case bytes.Equal(trimmed, []byte("null")):
		*f = Null[T]()
		return nil
	case bytes.HasPrefix(trimmed, []byte("[")):
		var values []T
		if err := json.Unmarshal(trimmed, &values); err != nil {
			return err
		}
		*f = Values(values...)
		return nil
	default:
		var value T
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return err
		}
		*f = Value(value)
		return nil
	}
}
