package sliceutil

func Chunks[T any](slice []T, chunkSize int) [][]T {
	lenSlice := len(slice)

	if chunkSize <= 0 || chunkSize >= lenSlice {
		return [][]T{slice}
	}

	var chunks [][]T

	for i := 0; i < lenSlice; i += chunkSize {
		end := min(i+chunkSize, lenSlice)
		chunks = append(chunks, slice[i:end])
	}

	return chunks
}

func ConcatSlices[T any](slices ...[]T) []T {
	size := 0
	for _, slice := range slices {
		size += len(slice)
	}

	result := make([]T, 0, size)
	for _, slice := range slices {
		result = append(result, slice...)
	}
	return result
}

func DiffFunc[W any, H any](want []W, has []H, keyOfHasFunc func(has H) W) []W {
	diff := []W{}

	hasMap := make(map[any]any)
	for _, val := range has {
		hasMap[keyOfHasFunc(val)] = struct{}{}
	}

	for _, val := range want {
		if _, ok := hasMap[val]; !ok {
			diff = append(diff, val)
		}
	}

	return diff
}

func Diff[T comparable](want []T, has []T) []T {
	return DiffFunc(want, has, func(t T) T {
		return t
	})
}

func Unique[T comparable](slice []T) []T {
	return UniqueFunc(slice, func(t T) T {
		return t
	})
}

func UniqueFunc[T any, K comparable](slice []T, keyExtractorFunc func(T) K) []T {
	if slice == nil {
		return nil
	}

	ret := []T{}
	allKeys := make(map[K]any)

	for _, element := range slice {
		key := keyExtractorFunc(element)
		if _, ok := allKeys[key]; ok {
			continue
		}

		allKeys[key] = struct{}{}
		ret = append(ret, element)
	}

	return ret
}

func Map[T any, R any](slice []T, reduceFunc func(element T) R) []R {
	if slice == nil {
		return nil
	}

	ret := []R{}
	for _, element := range slice {
		ret = append(ret, reduceFunc(element))
	}

	return ret
}

func MustMap[T ~[]E, E any, R any](slice T, reduceFuncWithError func(E) (R, error)) ([]R, error) {
	if slice == nil {
		return nil, nil
	}

	ret := []R{}
	for _, element := range slice {
		e, err := reduceFuncWithError(element)
		if err != nil {
			return nil, err
		}

		ret = append(ret, e)
	}

	return ret, nil
}

// transfer slice into map, when there's duplicated values of specific key, the lasted value will be used for the key
func ToMapFunc[T any, K comparable, V any](slice []T, keyValueExtractorFunc func(T) (K, V)) map[K]V {
	if slice == nil {
		return nil
	}

	ret := map[K]V{}
	for _, element := range slice {
		k, v := keyValueExtractorFunc(element)
		ret[k] = v
	}

	return ret
}

func ContainsAny[T comparable](slice []T, targets []T) bool {
	sliceMap := make(map[T]struct{})
	for _, item := range slice {
		sliceMap[item] = struct{}{}
	}
	for _, element := range targets {
		if _, exists := sliceMap[element]; exists {
			return true
		}
	}
	return false
}

func IndexOf[T comparable](val T, slice []T) (index int) {
	for i, item := range slice {
		if item == val {
			return i
		}
	}
	return -1
}

func Filter[T any](slice []T, filterFunc func(T) bool) []T {
	if slice == nil {
		return nil
	}

	ret := []T{}
	for _, element := range slice {
		if filterFunc(element) {
			ret = append(ret, element)
		}
	}

	return ret
}
