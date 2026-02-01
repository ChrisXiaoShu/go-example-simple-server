package uuidutil

import (
	"github.com/gofrs/uuid"
)

// return nil if strPtr is nil
func FromStringPtr(strPtr *string) (*uuid.UUID, error) {
	if strPtr == nil {
		return nil, nil
	}

	id, err := uuid.FromString(*strPtr)

	return &id, err
}

// return nil if uuidPtr is nil
func ToStringPtr(uuidPtr *uuid.UUID) *string {
	if uuidPtr == nil {
		return nil
	}

	id := uuidPtr.String()

	return &id
}

func FromStringSlice(slice []string) ([]uuid.UUID, error) {
	ret := []uuid.UUID{}
	for _, idStr := range slice {
		id, err := uuid.FromString(idStr)
		if err != nil {
			return nil, err
		}
		ret = append(ret, id)
	}

	return ret, nil
}

func ToStringSlice(slice []uuid.UUID) []string {
	ret := []string{}
	for _, id := range slice {
		ret = append(ret, id.String())
	}

	return ret
}
