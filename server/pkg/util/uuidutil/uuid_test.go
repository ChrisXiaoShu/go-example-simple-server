package uuidutil

import (
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/suite"
)

type UUIDUtilTestSuite struct {
	suite.Suite
}

func TestUUIDUtil(t *testing.T) {
	suite.Run(t, new(UUIDUtilTestSuite))
}

func (s *UUIDUtilTestSuite) TestFromStringSlice() {
	for _, tc := range []struct {
		name           string
		slice          []string
		expect         []uuid.UUID
		expectedErrMsg string
	}{
		{
			name: "success_from_string_slice",
			slice: []string{
				"00000000-0000-0000-0000-000000000001",
				"00000000-0000-0000-0000-000000000002",
				"00000000-0000-0000-0000-000000000003",
				"00000000-0000-0000-0000-000000000004",
				"00000000-0000-0000-0000-000000000005",
			},
			expect: []uuid.UUID{
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000001"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000002"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000003"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000004"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000005"),
			},
		},
		{
			name: "failed_with_invalid_uuid",
			slice: []string{
				"00000000-0000-0000-0000-000000000001",
				"00000000-0000-0000-0000-000000000002",
				"00000000-0000-0000-0000-000000000003",
				"00000000-0000-0000-0000-000000000004",
				"invalid_uuid"},
			expectedErrMsg: "incorrect UUID",
		},
	} {
		s.Run(tc.name, func() {
			result, err := FromStringSlice(tc.slice)

			if len(tc.expectedErrMsg) > 0 {
				s.Assert().Contains(err.Error(), tc.expectedErrMsg)
				return
			}

			s.Assert().Equal(tc.expect, result)
		})
	}
}

func (s *UUIDUtilTestSuite) TestToStringSlice() {
	for _, tc := range []struct {
		name   string
		slice  []uuid.UUID
		expect []string
	}{
		{
			name: "success_to_string_slice",
			slice: []uuid.UUID{
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000001"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000002"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000003"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000004"),
				uuid.FromStringOrNil("00000000-0000-0000-0000-000000000005"),
			},
			expect: []string{
				"00000000-0000-0000-0000-000000000001",
				"00000000-0000-0000-0000-000000000002",
				"00000000-0000-0000-0000-000000000003",
				"00000000-0000-0000-0000-000000000004",
				"00000000-0000-0000-0000-000000000005",
			},
		},
		{
			name:   "success_with_empty_slice",
			slice:  []uuid.UUID{},
			expect: []string{},
		},
		{
			name:   "success_with_nil_slice",
			slice:  nil,
			expect: []string{},
		},
	} {
		s.Run(tc.name, func() {
			result := ToStringSlice(tc.slice)

			s.Assert().Equal(tc.expect, result)
		})
	}
}
