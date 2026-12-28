package common

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"

	"github.com/concertalis/jsonetto"
)

// marshalJSON encodes value for path. When path holds a JSON or JSONC object,
// only the parts that differ from value are rewritten, so comments, key order,
// layout and the bytes of every untouched value stay as the user wrote them.
//
// A file that is missing, blank, or not something jsonetto can read as an
// object (duplicate names, invalid UTF-8) is encoded as encoding/json would, so
// a merge never fails and never drops data.
func marshalJSON(path string, value any, removal *jsonRemoval) ([]byte, error) {
	// #nosec G304 -- see removeFromKey.
	if source, err := os.ReadFile(path); err == nil {
		doc, parseErr := parseJSONDocument(source)
		if parseErr == nil && doc.root.kind == '{' {
			return editDocument(doc, value, removal)
		}
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// editDocument applies the difference between doc and value to doc's text.
func editDocument(doc *jsonDocument, value any, removal *jsonRemoval) ([]byte, error) {
	var old any
	if err := json.Unmarshal(doc.standard, &old); err != nil {
		return nil, err
	}
	next, err := roundTripJSON(value)
	if err != nil {
		return nil, err
	}

	diff := jsonDiff{doc: doc, removal: removal}
	diff.value(doc.root, old, next, nil)
	if diff.err != nil {
		return nil, diff.err
	}
	if len(diff.ops) == 0 {
		return doc.source, nil
	}
	patched, err := applyOperations(doc.source, diff.ops)
	if err != nil {
		return nil, err
	}
	if patched, err = dropUncommented(patched, diff.emptied); err != nil {
		return nil, err
	}

	// A document on one line has no layout to keep, so it is spread out.
	if doc.hasComments() || bytes.ContainsAny(bytes.TrimSpace(doc.source), "\r\n") {
		return patched, nil
	}
	standard, err := jsonetto.StandardizeJSONC(patched)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, bytes.TrimSpace(standard), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

// applyOperations runs ops as one patch. The patch text is joined by hand
// because json.Marshal would compact the values, which carry their layout.
func applyOperations(source []byte, ops []jsonOperation) ([]byte, error) {
	patch := []byte{'['}
	for i, op := range ops {
		if i > 0 {
			patch = append(patch, ',')
		}
		target, err := json.Marshal(op)
		if err != nil {
			return nil, err
		}
		patch = append(patch, target...)
		if op.Value != nil {
			patch = append(patch[:len(patch)-1], `,"value":`...)
			patch = append(patch, op.Value...)
			patch = append(patch, '}')
		}
	}
	return jsonetto.ApplyPatchJSONC(source, append(patch, ']'))
}

// dropUncommented removes the emptied containers that hold no comment, children
// before parents.
func dropUncommented(source []byte, emptied [][]string) ([]byte, error) {
	for _, path := range slices.Backward(emptied) {
		doc, err := parseJSONDocument(source)
		if err != nil {
			return nil, err
		}
		node := doc.at(path)
		if node == nil || len(node.items) > 0 || doc.commented(node.start, node.end) {
			continue
		}
		source, err = applyOperations(source, []jsonOperation{{Op: "remove", Path: jsonPointer(path)}})
		if err != nil {
			return nil, err
		}
	}
	return source, nil
}

// WriteJSONRemoval writes value to path after a removal, following the rules of
// WriteJSON. entries are the paths of the managed entries the caller deleted.
//
// Any other object or list missing from value was pruned because the removal
// emptied it. One that still holds the user's comments stays, empty. disposable
// says value holds nothing worth a file, so path is deleted unless comments
// remain in it.
func WriteJSONRemoval(path string, value any, disposable bool, opts Options, entries ...[]string) (bool, string, error) {
	data, err := marshalJSON(path, value, &jsonRemoval{entries: entries})
	if err != nil {
		return false, "", err
	}
	if disposable {
		doc, parseErr := parseJSONDocument(data)
		if parseErr != nil || !doc.hasComments() {
			removed, removeErr := RemoveFile(path, opts)
			return removed, "", removeErr
		}
	}
	return writeFile(path, data, opts)
}

// roundTripJSON returns value as the generic decoded form encoding/json
// produces, so typed maps and slices behave like map[string]any and []any.
func roundTripJSON(value any) (any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// JSONMemberNames returns the member names of the object at keys in the JSON
// file at path, in the order the file has them. It returns nil when there is no
// such object or jsonetto cannot read the file.
func JSONMemberNames(path string, keys ...string) []string {
	// #nosec G304 -- see removeFromKey.
	source, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	doc, err := parseJSONDocument(source)
	if err != nil {
		return nil
	}
	if node := doc.at(keys); node != nil {
		return node.names
	}
	return nil
}
