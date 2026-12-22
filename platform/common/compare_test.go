package common

import "testing"

func TestEqualValuesComparesDecodedShapes(t *testing.T) {
	decodedJSON := map[string]any{
		"timeout": float64(5000),
		"args":    []any{"serve", float64(2)},
		"headers": map[string]any{"Authorization": "Bearer token"},
	}
	requested := map[string]any{
		"headers": map[string]string{"Authorization": "Bearer token"},
		"args":    []string{"serve", "2"},
		"timeout": int64(5000),
	}
	if EqualValues(decodedJSON, requested) {
		t.Fatal("a numeric string matched a number")
	}

	requested["args"] = []any{"serve", 2}
	if !EqualValues(decodedJSON, requested) {
		t.Fatalf("equal values with different key order and number type did not match: %#v vs %#v", decodedJSON, requested)
	}
	requested["timeout"] = uint(5001)
	if EqualValues(decodedJSON, requested) {
		t.Fatal("different numbers matched")
	}
}

func TestEqualValuesChecksSequenceOrderAndLength(t *testing.T) {
	if !EqualValues([]any{"a", 1}, []any{"a", float64(1)}) {
		t.Fatal("equal sequences did not match")
	}
	if EqualValues([]any{"a", "b"}, []any{"b", "a"}) {
		t.Fatal("reordered sequences matched")
	}
	if EqualValues([]any{"a"}, []any{"a", "b"}) {
		t.Fatal("sequences of different length matched")
	}
	if EqualValues("1", 1) {
		t.Fatal("a string matched a number")
	}
}
