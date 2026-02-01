package maputil

func Map[K comparable, V any, RK comparable, RV any](input map[K]V, reduceFunc func(key K, val V) (RK, RV)) map[RK]RV {
	if input == nil {
		return nil
	}

	ret := make(map[RK]RV)
	for key, val := range input {
		newKey, newVal := reduceFunc(key, val)
		ret[newKey] = newVal
	}

	return ret
}

func MustMap[K comparable, V any, RK comparable, RV any](input map[K]V, reduceFuncWithError func(key K, val V) (RK, RV, error)) (map[RK]RV, error) {
	if input == nil {
		return nil, nil
	}

	ret := make(map[RK]RV)
	for key, val := range input {
		newKey, newVal, err := reduceFuncWithError(key, val)
		if err != nil {
			return nil, err
		}
		ret[newKey] = newVal
	}

	return ret, nil
}
