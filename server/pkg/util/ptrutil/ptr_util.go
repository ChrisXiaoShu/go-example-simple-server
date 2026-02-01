package ptrutil

import (
	"math/big"
	"reflect"
	"time"

	"github.com/gofrs/uuid"

	"go.mongodb.org/mongo-driver/mongo/options"
)

type types interface {
	int | int8 | int32 | int64 | uint16 | uint32 | uint64 |
		float32 | float64 |
		string |
		bool |
		time.Time |
		big.Int |
		uuid.UUID |
		map[string]any |
		options.ReturnDocument
}

func ToPointer[T types](value T) *T {
	return &value
}

func ValueOrZero[T types](ptr *T) T {
	if ptr == nil {
		return reflect.Zero(reflect.TypeOf((*T)(nil)).Elem()).Interface().(T)
	}

	return *ptr
}
