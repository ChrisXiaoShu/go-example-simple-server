package sliceutil

import (
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/suite"
)

type SliceUtilTestSuite struct {
	suite.Suite
}

func TestSliceUtil(t *testing.T) {
	suite.Run(t, new(SliceUtilTestSuite))
}

type chunkTestTypes interface {
	int | string
}

type chunkTestCase[T chunkTestTypes] struct {
	name             string
	slice            []T
	chunkSize        int
	expectedLenChunk int
}

func (tc chunkTestCase[V]) testName() string {
	return tc.name
}

func (tc chunkTestCase[V]) runTest(t *SliceUtilTestSuite) {
	result := Chunks[V](tc.slice, tc.chunkSize)

	t.Assert().Equal(len(result), tc.expectedLenChunk)
}

func (s *SliceUtilTestSuite) TestChucks() {
	for _, tc := range []interface {
		testName() string
		runTest(ts *SliceUtilTestSuite)
	}{
		chunkTestCase[int]{
			name:             "success_chunk_int_slice",
			slice:            []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			chunkSize:        3,
			expectedLenChunk: 4,
		},
		chunkTestCase[int]{
			name:             "success_chunk_int_while_chunk_size_is_zero",
			slice:            []int{0, 1, 2},
			chunkSize:        0,
			expectedLenChunk: 1,
		},
		chunkTestCase[int]{
			name:             "success_chunk_string_while_chunk_size_larger_than_slice",
			slice:            []int{0, 1, 2},
			chunkSize:        10,
			expectedLenChunk: 1,
		},
		chunkTestCase[string]{
			name:             "success_chunk_string_slice",
			slice:            []string{"A", "B", "C"},
			chunkSize:        2,
			expectedLenChunk: 2,
		},
	} {
		s.T().Run(tc.testName(), func(t *testing.T) {
			tc.runTest(s)
		})
	}
}

func TestConcatSlices(t *testing.T) {
	testCases := []struct {
		slices   [][]interface{}
		expected []interface{}
	}{
		{
			slices: [][]interface{}{
				{1, 2, 3},
				{4, 5, 6},
			},
			expected: []interface{}{1, 2, 3, 4, 5, 6},
		},
		{
			slices: [][]interface{}{
				{1, 2, 3},
				{4, 5, 6},
				{7, 8, 9},
			},
			expected: []interface{}{1, 2, 3, 4, 5, 6, 7, 8, 9},
		},
		{
			slices: [][]interface{}{
				{1, 2, 3},
				{4, 5, 6},
				{7, 8, 9},
				{10, 11, 12},
			},
			expected: []interface{}{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		},
	}

	for _, testCase := range testCases {
		actual := ConcatSlices(testCase.slices...)
		if len(actual) != len(testCase.expected) {
			t.Errorf("Expected length of %v but got %v", len(testCase.expected), len(actual))
		}

		for i, v := range actual {
			if v != testCase.expected[i] {
				t.Errorf("Expected %v but got %v", testCase.expected[i], v)
			}
		}
	}
}

type diffTestTypes interface {
	int | string
}

type diffTestCase[W diffTestTypes, H diffTestTypes] struct {
	name         string
	want         []W
	has          []H
	keyOfHasFunc func(has H) W
	expect       []W
}

func (tc diffTestCase[W, H]) testName() string {
	return tc.name
}

func (tc diffTestCase[W, H]) runTest(t *SliceUtilTestSuite) {
	diff := DiffFunc(tc.want, tc.has, tc.keyOfHasFunc)

	t.Assert().Equal(len(diff), len(tc.expect))
	t.Assert().Equal(diff, tc.expect)
}

func (s *SliceUtilTestSuite) TestDiffFunc() {
	for _, tc := range []interface {
		testName() string
		runTest(ts *SliceUtilTestSuite)
	}{
		diffTestCase[string, string]{
			name: "success_diff_string_slices",
			want: []string{"A", "B", "C"},
			has:  []string{"A", "D"},
			keyOfHasFunc: func(has string) string {
				return has
			},
			expect: []string{"B", "C"},
		},
		diffTestCase[int, int]{
			name: "success_diff_int_slices",
			want: []int{1, 2, 3},
			has:  []int{1, 4},
			keyOfHasFunc: func(has int) int {
				return has
			},
			expect: []int{2, 3},
		},
		diffTestCase[string, int]{
			name: "success_diff_string_slice_from_int_slice",
			want: []string{"1", "2", "3"},
			has:  []int{1, 4},
			keyOfHasFunc: func(has int) string {
				return strconv.Itoa(has)
			},
			expect: []string{"2", "3"},
		},
		diffTestCase[string, string]{
			name: "success_diff_the_same_slices",
			want: []string{"A", "B", "C"},
			has:  []string{"A", "B", "C"},
			keyOfHasFunc: func(has string) string {
				return has
			},
			expect: []string{},
		},
		diffTestCase[string, string]{
			name: "success_diff_the_want_is_empty",
			want: []string{},
			has:  []string{"A", "B", "C"},
			keyOfHasFunc: func(has string) string {
				return has
			},
			expect: []string{},
		},
		diffTestCase[string, string]{
			name: "success_diff_the_has_is_empty",
			want: []string{"A", "B", "C"},
			has:  []string{},
			keyOfHasFunc: func(has string) string {
				return has
			},
			expect: []string{"A", "B", "C"},
		},
		diffTestCase[string, string]{
			name: "success_diff_the_want_slices_is_shorter",
			want: []string{"D"},
			has:  []string{"A", "B", "C"},
			keyOfHasFunc: func(has string) string {
				return has
			},
			expect: []string{"D"},
		},
	} {
		s.T().Run(tc.testName(), func(t *testing.T) {
			tc.runTest(s)
		})
	}
}

func (s *SliceUtilTestSuite) TestDiff() {
	for _, tc := range []struct {
		name   string
		want   []any
		has    []any
		expect []any
	}{
		{
			name:   "success_diff_string_slices",
			want:   []any{"A", "B", "C"},
			has:    []any{"A", "D"},
			expect: []any{"B", "C"},
		},
		{
			name:   "success_diff_int_slices",
			want:   []any{1, 2, 3},
			has:    []any{1, 4},
			expect: []any{2, 3},
		},
		{
			name:   "success_diff_string_slice_from_int_slice",
			want:   []any{"1", "2", "3"},
			has:    []any{1, 4},
			expect: []any{"1", "2", "3"},
		},
		{
			name:   "success_diff_the_same_slices",
			want:   []any{"A", "B", "C"},
			has:    []any{"A", "B", "C"},
			expect: []any{},
		},
		{
			name:   "success_diff_the_want_is_empty",
			want:   []any{},
			has:    []any{"A", "B", "C"},
			expect: []any{},
		},
		{
			name:   "success_diff_the_has_is_empty",
			want:   []any{"A", "B", "C"},
			has:    []any{},
			expect: []any{"A", "B", "C"},
		},
		{
			name:   "success_diff_the_want_slices_is_shorter",
			want:   []any{"D"},
			has:    []any{"A", "B", "C"},
			expect: []any{"D"},
		},
	} {
		s.T().Run(tc.name, func(t *testing.T) {
			s.Assert().Equal(tc.expect, Diff(tc.want, tc.has))
		})
	}
}

func (s *SliceUtilTestSuite) TestRemoveDuplicate() {
	for _, tc := range []struct {
		name   string
		slice  []any
		expect []any
	}{
		{
			name:   "success_remove_duplicate_from_string_slice",
			slice:  []any{"1", "2", "2", "2", "3", "3", "4"},
			expect: []any{"1", "2", "3", "4"},
		},
		{
			name:   "success_remove_duplicate_from_int_slice",
			slice:  []any{1, 1, 2, 2, 2, 3, 3, 4, 4, 4, 4},
			expect: []any{1, 2, 3, 4},
		},
	} {
		s.T().Run(tc.name, func(t *testing.T) {
			result := Unique(tc.slice)

			s.Assert().Equal(result, tc.expect)
		})
	}
}

func (s *SliceUtilTestSuite) TestRemoveDuplicateFunc() {
	type testStruct struct {
		key any
		val any
	}
	for _, tc := range []struct {
		name             string
		slice            []testStruct
		keyExtractorFunc func(testStruct) any
		expect           []testStruct
	}{
		{
			name: "success_remove_duplicate_from_string_key_slice",
			slice: []testStruct{
				{"1", 1}, {"2", 2}, {"2", 2}, {"2", 2}, {"3", 3}, {"3", 3}, {"4", 4},
			},
			keyExtractorFunc: func(ts testStruct) any { return ts.key },
			expect: []testStruct{
				{"1", 1}, {"2", 2}, {"3", 3}, {"4", 4},
			},
		},
		{
			name: "success_remove_duplicate_from_int_key_slice",
			slice: []testStruct{
				{1, 1}, {1, 1}, {2, 2}, {2, 2}, {2, 2}, {3, 3}, {3, 3}, {4, 4}, {4, 4}, {4, 4}, {4, 4},
			},
			keyExtractorFunc: func(ts testStruct) any { return ts.key },
			expect: []testStruct{
				{1, 1}, {2, 2}, {3, 3}, {4, 4},
			},
		},
	} {
		s.Run(tc.name, func() {
			result := UniqueFunc(tc.slice, tc.keyExtractorFunc)

			s.Assert().Equal(result, tc.expect)
		})
	}
}

func (s *SliceUtilTestSuite) TestSliceFromFunc() {
	type testStruct struct {
		key any
		val any
	}
	for _, tc := range []struct {
		name          string
		slice         []testStruct
		extractorFunc func(testStruct) any
		expect        []any
	}{
		{
			name: "success_extract_string_slice",
			slice: []testStruct{
				{"1", "1"}, {"2", "2"}, {"2", "2"}, {"2", "2"}, {"3", "3"}, {"3", "3"}, {"4", "4"},
			},
			extractorFunc: func(ts testStruct) any { return ts.val },
			expect:        []any{"1", "2", "2", "2", "3", "3", "4"},
		},
		{
			name: "success_extract_int_slice",
			slice: []testStruct{
				{"1", 1}, {"2", 2}, {"2", 2}, {"2", 2}, {"3", 3}, {"3", 3}, {"4", 4},
			},
			extractorFunc: func(ts testStruct) any { return ts.val },
			expect:        []any{1, 2, 2, 2, 3, 3, 4},
		},
		{
			name:          "success_extract_empty_slice",
			slice:         []testStruct{},
			extractorFunc: func(ts testStruct) any { return ts.val },
			expect:        []any{},
		},
	} {
		s.Run(tc.name, func() {
			result := Map(tc.slice, tc.extractorFunc)

			s.Assert().Equal(tc.expect, result)
		})
	}
}

func (s *SliceUtilTestSuite) TestMustMapErr() {
	type testStruct struct {
		key any
		val any
		err error
	}
	for _, tc := range []struct {
		name          string
		slice         []testStruct
		extractorFunc func(testStruct) (any, error)
		expect        []any
		expectErrMsg  string
	}{
		{
			name: "success_extract_string_slice",
			slice: []testStruct{
				{"1", "1", nil}, {"2", "2", nil}, {"2", "2", nil}, {"2", "2", nil}, {"3", "3", nil}, {"3", "3", nil}, {"4", "4", nil},
			},
			extractorFunc: func(ts testStruct) (any, error) { return ts.val, ts.err },
			expect:        []any{"1", "2", "2", "2", "3", "3", "4"},
		},
		{
			name: "success_extract_int_slice",
			slice: []testStruct{
				{"1", 1, nil}, {"2", 2, nil}, {"2", 2, nil}, {"2", 2, nil}, {"3", 3, nil}, {"3", 3, nil}, {"4", 4, nil},
			},
			extractorFunc: func(ts testStruct) (any, error) { return ts.val, ts.err },
			expect:        []any{1, 2, 2, 2, 3, 3, 4},
		},
		{
			name: "failed_with_error",
			slice: []testStruct{
				{"1", 1, nil}, {"2", 2, errors.New("map_err")}, {"2", 2, nil}, {"2", 2, nil}, {"3", 3, nil}, {"3", 3, nil}, {"4", 4, nil},
			},
			extractorFunc: func(ts testStruct) (any, error) { return ts.val, ts.err },
			expectErrMsg:  "map_err",
		},
	} {
		s.Run(tc.name, func() {
			result, err := MustMap(tc.slice, tc.extractorFunc)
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

func (s *SliceUtilTestSuite) TestToMapFunc() {
	type testStruct struct {
		key any
		val any
	}
	for _, tc := range []struct {
		name                  string
		slice                 []testStruct
		keyValueExtractorFunc func(testStruct) (any, any)
		expect                map[any]any
	}{
		{
			name: "success_with_string_key_string_val",
			slice: []testStruct{
				{"1", "1"}, {"1", "2"}, {"2", "2"}, {"3", "4"}, {"3", "3"}, {"4", "4"},
			},
			keyValueExtractorFunc: func(ts testStruct) (any, any) {
				return ts.key, ts.val
			},
			expect: map[any]any{"1": "2", "2": "2", "3": "3", "4": "4"},
		},
		{
			name: "success_with_int_key_int_val",
			slice: []testStruct{
				{1, 1}, {1, 2}, {1, 3}, {2, 2}, {3, 1}, {3, 2}, {3, 3}, {4, 4},
			},
			keyValueExtractorFunc: func(ts testStruct) (any, any) {
				return ts.key, ts.val
			},
			expect: map[any]any{1: 3, 2: 2, 3: 3, 4: 4},
		},
	} {
		s.Run(tc.name, func() {
			result := ToMapFunc(tc.slice, tc.keyValueExtractorFunc)

			s.Assert().Equal(tc.expect, result)
		})
	}
}

func (s *SliceUtilTestSuite) TestContainsAny() {
	for _, tc := range []struct {
		name   string
		slice  []any
		target []any
		expect bool
	}{
		{
			name:   "success_contains_string_slices",
			slice:  []any{"A", "B", "C"},
			target: []any{"A"},
			expect: true,
		},
		{
			name:   "success_contains_int_slices",
			slice:  []any{1, 2, 3},
			target: []any{1},
			expect: true,
		},
		{
			name:   "success_not_contains_string_slice_from_int_slice",
			slice:  []any{"1", "2", "3"},
			target: []any{1, 4},
			expect: false,
		},
		{
			name:   "success_not_contains_all",
			slice:  []any{"1", "2", "3"},
			target: []any{"4", "5", "6"},
			expect: false,
		},
	} {
		s.T().Run(tc.name, func(t *testing.T) {
			s.Assert().Equal(tc.expect, ContainsAny(tc.slice, tc.target))
		})
	}
}

func (s *SliceUtilTestSuite) TestIndexOf() {
	for _, tc := range []struct {
		name         string
		input        []any
		target       any
		expetedIndex int
	}{
		{
			name:         "test_int_in_array",
			input:        []any{1, 2, 3, 4, 5},
			target:       3,
			expetedIndex: 2,
		},
		{
			name:         "test_int_not_in_array",
			input:        []any{1, 2, 3, 4, 5},
			target:       6,
			expetedIndex: -1,
		},
		{
			name:         "test_string_in_array",
			input:        []any{"abc", "def", "gh"},
			target:       "def",
			expetedIndex: 1,
		},
		{
			name:         "test_string_not_in_array",
			input:        []any{"abc", "def", "gh"},
			target:       "ij",
			expetedIndex: -1,
		},
	} {
		s.Run(tc.name, func() {
			var res = IndexOf(tc.target, tc.input)
			s.Assert().Equal(tc.expetedIndex, res)
		})
	}
}

func (s *SliceUtilTestSuite) TestFilter() {
	for _, tc := range []struct {
		name       string
		input      []any
		filterFunc func(any) bool
		expeted    []any
	}{
		{
			name: "test_filter_int",
			input: []any{
				1, 2, 3, 4, 5,
			},
			filterFunc: func(i any) bool {
				return i.(int) > 2
			},
			expeted: []any{3, 4, 5},
		},
		{
			name: "test_filter_string",
			input: []any{
				"abc", "def", "gh", "ij",
			},
			filterFunc: func(i any) bool {
				return len(i.(string)) > 2
			},
			expeted: []any{"abc", "def"},
		},
		{
			name:  "test_filter_nil",
			input: nil,
			filterFunc: func(i any) bool {
				return len(i.(string)) > 2
			},
			expeted: nil,
		},
		{
			name:  "test_filter_empty_slice",
			input: []any{},
			filterFunc: func(i any) bool {
				return len(i.(string)) > 2
			},
			expeted: []any{},
		},
	} {
		s.Run(tc.name, func() {
			var res = Filter(tc.input, tc.filterFunc)
			s.Assert().Equal(tc.expeted, res)
		})
	}
}
