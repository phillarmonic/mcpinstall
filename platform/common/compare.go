package common

import (
	"math"
	"math/big"
	"reflect"
)

// EqualValues reports whether two decoded configuration values are equal.
// Maps compare by key regardless of order, sequences compare element by
// element, and numbers compare by value regardless of whether JSON, TOML or a
// caller produced int, int64, float64 or another numeric type.
func EqualValues(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	aNumber, bNumber := isNumber(av), isNumber(bv)
	if aNumber || bNumber {
		if !aNumber || !bNumber {
			return false
		}
		return equalNumbers(av, bv)
	}
	if av.Kind() == reflect.Map || bv.Kind() == reflect.Map {
		if av.Kind() != reflect.Map || bv.Kind() != reflect.Map {
			return false
		}
		if av.Type().Key().Kind() != reflect.String || bv.Type().Key().Kind() != reflect.String {
			return reflect.DeepEqual(a, b)
		}
		if av.Len() != bv.Len() {
			return false
		}
		iter := av.MapRange()
		for iter.Next() {
			key := reflect.ValueOf(iter.Key().String()).Convert(bv.Type().Key())
			bValue := bv.MapIndex(key)
			if !bValue.IsValid() || !EqualValues(iter.Value().Interface(), bValue.Interface()) {
				return false
			}
		}
		return true
	}
	if isSequence(av.Kind()) || isSequence(bv.Kind()) {
		if !isSequence(av.Kind()) || !isSequence(bv.Kind()) {
			return false
		}
		if av.Len() != bv.Len() {
			return false
		}
		for index := 0; index < av.Len(); index++ {
			if !EqualValues(av.Index(index).Interface(), bv.Index(index).Interface()) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(a, b)
}

func isNumber(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func isSequence(kind reflect.Kind) bool {
	return kind == reflect.Slice || kind == reflect.Array
}

func equalNumbers(a, b reflect.Value) bool {
	ar, aOK := numberRat(a)
	br, bOK := numberRat(b)
	if !aOK || !bOK {
		return reflect.DeepEqual(a.Interface(), b.Interface())
	}
	return ar.Cmp(br) == 0
}

func numberRat(value reflect.Value) (*big.Rat, bool) {
	switch value.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return new(big.Rat).SetInt64(value.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		unsigned := value.Uint()
		if unsigned <= math.MaxInt64 {
			return new(big.Rat).SetInt64(int64(unsigned)), true
		}
		integer := new(big.Int).SetUint64(unsigned)
		return new(big.Rat).SetInt(integer), true
	case reflect.Float32, reflect.Float64:
		floating := value.Float()
		if math.IsNaN(floating) || math.IsInf(floating, 0) {
			return nil, false
		}
		rational := new(big.Rat).SetFloat64(floating)
		return rational, rational != nil
	default:
		return nil, false
	}
}
