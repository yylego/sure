package example2

import (
	"encoding/json"

	"github.com/pkg/errors"
)

func Neat[T any](a T) ([]byte, error) {
	data, err := json.MarshalIndent(a, "", "\t")
	if err != nil {
		return nil, errors.WithMessage(err, "cannot marshal into JSON")
	}
	return data, nil
}

func Bind[T any](data []byte) (*T, error) {
	var a T
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, errors.WithMessage(err, "cannot unmarshal the JSON data")
	}
	return &a, nil
}
