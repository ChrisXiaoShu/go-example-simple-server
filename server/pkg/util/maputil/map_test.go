package maputil

import (
	"strconv"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/suite"
)

type MapUtilTestSuite struct {
	suite.Suite
}

func TestMapUtil(t *testing.T) {
	suite.Run(t, new(MapUtilTestSuite))
}

func (s *MapUtilTestSuite) TestMap() {
	for _, tc := range []struct {
		name       string
		mp         map[any]any
		reduceFunc func(key any, val any) (any, any)
		expect     map[any]any
	}{
		{
			name: "success_map",
			mp:   map[any]any{1: "1", 2: "2", 3: "3", 4: "4"},
			reduceFunc: func(key any, val any) (any, any) {
				return strconv.Itoa(key.(int)), val
			},
			expect: map[any]any{"1": "1", "2": "2", "3": "3", "4": "4"},
		},
		{
			name: "failed_with_error",
			mp: map[any]any{
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000001"): 1,
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000002"): 2,
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000003"): 3},
			reduceFunc: func(key any, val any) (any, any) {
				return (key.(uuid.UUID)).String(), val
			},
			expect: map[any]any{
				"00000000-0000-0000-0000-000000000001": 1,
				"00000000-0000-0000-0000-000000000002": 2,
				"00000000-0000-0000-0000-000000000003": 3},
		},
	} {
		s.Run(tc.name, func() {
			result := Map(tc.mp, tc.reduceFunc)
			s.Assert().Equal(tc.expect, result)
		})
	}
}

func (s *MapUtilTestSuite) TestMustMap() {
	for _, tc := range []struct {
		name                string
		mp                  map[any]any
		reduceFuncWithError func(key any, val any) (any, any, error)
		expect              map[any]any
		expectErrMsg        string
	}{
		{
			name: "success_map",
			mp:   map[any]any{"1": "1", "2": "2", "3": "3", "4": "4"},
			reduceFuncWithError: func(key any, val any) (any, any, error) {
				rk, err := strconv.Atoi(key.(string))
				return rk, val, err
			},
			expect: map[any]any{1: "1", 2: "2", 3: "3", 4: "4"},
		},
		{
			name: "failed_with_error",
			mp:   map[any]any{"1": "1", "2": "2", "3": "3", "4": "4", "non-number-key": "5"},
			reduceFuncWithError: func(key any, val any) (any, any, error) {
				rk, err := strconv.Atoi(key.(string))
				return rk, val, err
			},
			expectErrMsg: "invalid syntax",
		},
	} {
		s.Run(tc.name, func() {
			result, err := MustMap(tc.mp, tc.reduceFuncWithError)
			if len(tc.expectErrMsg) > 0 {
				s.Assert().Nil(result)
				s.Assert().Contains(err.Error(), tc.expectErrMsg)
				return
			}

			s.Assert().NoError(err)
			s.Assert().Equal(tc.expect, result)
		})
	}
}
