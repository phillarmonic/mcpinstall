package common

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// jsonOperation is one RFC 6902 operation.
type jsonOperation struct {
	Op   string `json:"op"`
	Path string `json:"path"`
	From string `json:"from,omitempty"`
	// Value is laid out for its place in the document; see applyOperations.
	Value []byte `json:"-"`
}

// jsonDiff collects the operations that turn a document into a new value while
// touching as little of its text as possible.
type jsonDiff struct {
	doc *jsonDocument
	// removal keeps a container that disappears, emptied, when the document has
	// comments. The caller drops the ones that turn out to hold none.
	removal *jsonRemoval
	err     error
	ops     []jsonOperation
	// emptied lists the containers removal kept, parents before children.
	emptied [][]string
}

// jsonRemoval names the entries a removal deletes on purpose. Their comments go
// with them. Any other container that disappears was only pruned.
type jsonRemoval struct {
	entries [][]string
}

func (d *jsonDiff) add(op string, path []string, value []byte) {
	d.ops = append(d.ops, jsonOperation{Op: op, Path: jsonPointer(path), Value: value})
}

// value records how old, stored at node, becomes next.
func (d *jsonDiff) value(node *jsonNode, old, next any, path []string) {
	if EqualValues(old, next) {
		return
	}
	switch typed := next.(type) {
	case map[string]any:
		if current, ok := old.(map[string]any); ok {
			d.object(node, current, typed, path)
			return
		}
	case []any:
		if current, ok := old.([]any); ok {
			d.array(node, current, typed, path)
			return
		}
	}
	d.replace(node, next, path)
}

// replace writes next over the whole value at node.
func (d *jsonDiff) replace(node *jsonNode, next any, path []string) {
	d.add("replace", path, d.format(next, d.layoutOf(node)))
}

// replaceEmpty handles a container without comments that is empty before or
// after the edit, which reads better written afresh than edited.
func (d *jsonDiff) replaceEmpty(node *jsonNode, next any, size int, path []string) bool {
	if (len(node.items) > 0 && size > 0) || d.doc.commented(node.start, node.end) {
		return false
	}
	d.replace(node, next, path)
	return true
}

func (d *jsonDiff) object(node *jsonNode, old, next map[string]any, path []string) {
	if d.replaceEmpty(node, next, len(next), path) {
		return
	}
	var removed []string
	for _, name := range node.names {
		if _, ok := next[name]; !ok {
			removed = append(removed, name)
		}
	}

	layout := d.itemLayout(node)
	for _, name := range slices.Sorted(maps.Keys(next)) {
		if _, exists := old[name]; exists {
			continue
		}
		// A renamed table moves, so the comments inside it go along.
		if from := renamedFrom(removed, old, next[name]); from != "" {
			removed = slices.DeleteFunc(removed, func(candidate string) bool { return candidate == from })
			d.ops = append(d.ops, jsonOperation{Op: "move", From: jsonPointer(childPath(path, from)), Path: jsonPointer(childPath(path, name))})
			d.value(node.member(from), old[from], next[name], childPath(path, name))
			continue
		}
		d.add("add", childPath(path, name), d.format(next[name], layout))
	}
	for i, name := range node.names {
		if value, ok := next[name]; ok {
			d.value(node.items[i], old[name], value, childPath(path, name))
		}
	}
	for _, name := range removed {
		d.remove(node.member(name), childPath(path, name))
	}
}

// remove deletes the member at path, or empties it when it is a pruned
// container of a commented document.
func (d *jsonDiff) remove(node *jsonNode, path []string) {
	if d.removal == nil || !node.isContainer() || d.removal.deletes(path) || !d.doc.commented(node.start, node.end) {
		d.add("remove", path, nil)
		return
	}
	d.emptied = append(d.emptied, path)
	for i, item := range slices.Backward(node.items) {
		if node.kind == '{' {
			d.remove(item, childPath(path, node.names[i]))
		} else {
			d.add("remove", childPath(path, strconv.Itoa(i)), nil)
		}
	}
}

func (r *jsonRemoval) deletes(path []string) bool {
	return slices.ContainsFunc(r.entries, func(entry []string) bool { return slices.Equal(entry, path) })
}

// renamedFrom returns the removed member whose content next continues, or "".
func renamedFrom(removed []string, old map[string]any, next any) string {
	best, name := 0, ""
	for _, candidate := range removed {
		if score := similarity(old[candidate], next); isTable(next) && isTable(old[candidate]) && score > best {
			best, name = score, candidate
		}
	}
	return name
}

func isTable(value any) bool {
	_, ok := value.(map[string]any)
	return ok
}

// array edits the elements of old into next. It works from the last element
// back, so the index of an element it has not reached yet never changes.
func (d *jsonDiff) array(node *jsonNode, old, next []any, path []string) {
	if d.replaceEmpty(node, next, len(next), path) {
		return
	}
	layout := d.itemLayout(node)
	position := len(old)
	for _, step := range slices.Backward(alignElements(old, next)) {
		switch {
		case step.old < 0:
			d.add("add", childPath(path, strconv.Itoa(position)), d.format(next[step.next], layout))
		case step.next < 0:
			position = step.old
			d.add("remove", childPath(path, strconv.Itoa(position)), nil)
		default:
			position = step.old
			d.value(node.items[position], old[position], next[step.next], childPath(path, strconv.Itoa(position)))
		}
	}
}

// alignedElement pairs an old element with the new element it becomes. -1
// marks a side that has no counterpart.
type alignedElement struct{ old, next int }

// alignElements pairs the elements of old and next in order, so that the pairs
// share as much content as possible.
func alignElements(old, next []any) []alignedElement {
	prefix := 0
	for prefix < len(old) && prefix < len(next) && EqualValues(old[prefix], next[prefix]) {
		prefix++
	}
	suffix := 0
	for suffix < len(old)-prefix && suffix < len(next)-prefix &&
		EqualValues(old[len(old)-1-suffix], next[len(next)-1-suffix]) {
		suffix++
	}

	steps := make([]alignedElement, 0, max(len(old), len(next)))
	for i := range prefix {
		steps = append(steps, alignedElement{old: i, next: i})
	}
	steps = append(steps, alignMiddle(old[prefix:len(old)-suffix], next[prefix:len(next)-suffix], prefix)...)
	for i := suffix; i > 0; i-- {
		steps = append(steps, alignedElement{old: len(old) - i, next: len(next) - i})
	}
	return steps
}

// alignMiddle is a longest common subsequence weighted by similarity. Offsets
// in the result are shifted by base.
func alignMiddle(old, next []any, base int) []alignedElement {
	scores := make([][]int, len(old)+1)
	best := make([][]int, len(old)+1)
	for i := range best {
		scores[i] = make([]int, len(next)+1)
		best[i] = make([]int, len(next)+1)
	}
	for i := range slices.Backward(old) {
		for j := len(next) - 1; j >= 0; j-- {
			scores[i][j] = similarity(old[i], next[j])
			best[i][j] = max(best[i+1][j], best[i][j+1])
			if scores[i][j] > 0 {
				best[i][j] = max(best[i][j], scores[i][j]+best[i+1][j+1])
			}
		}
	}

	var steps []alignedElement
	i, j := 0, 0
	for i < len(old) || j < len(next) {
		switch {
		case i < len(old) && j < len(next) && scores[i][j] > 0 && best[i][j] == scores[i][j]+best[i+1][j+1]:
			steps = append(steps, alignedElement{old: base + i, next: base + j})
			i++
			j++
		case i < len(old) && (j == len(next) || best[i][j] == best[i+1][j]):
			steps = append(steps, alignedElement{old: base + i, next: -1})
			i++
		default:
			steps = append(steps, alignedElement{old: -1, next: base + j})
			j++
		}
	}
	return steps
}

// similarity scores how much of a survives in b. Zero means nothing does.
func similarity(a, b any) int {
	if EqualValues(a, b) {
		return 2*leafCount(a) + 1
	}
	score := 0
	switch a := a.(type) {
	case map[string]any:
		if b, ok := b.(map[string]any); ok {
			for name, value := range a {
				if other, exists := b[name]; exists {
					score += similarity(value, other)
				}
			}
		}
	case []any:
		if b, ok := b.([]any); ok {
			for _, value := range a {
				if slices.ContainsFunc(b, func(other any) bool { return EqualValues(value, other) }) {
					score += 2*leafCount(value) + 1
				}
			}
		}
	}
	return score
}

func leafCount(value any) int {
	count := 0
	switch typed := value.(type) {
	case map[string]any:
		for _, item := range typed {
			count += leafCount(item)
		}
	case []any:
		for _, item := range typed {
			count += leafCount(item)
		}
	default:
		return 1
	}
	return count
}

// jsonLayout says how to write a value: on one line, or spread over lines that
// start with indent.
type jsonLayout struct {
	indent string
	inline bool
}

// layoutOf returns the layout for a value that replaces node.
func (d *jsonDiff) layoutOf(node *jsonNode) jsonLayout {
	indent, first := d.doc.line(node.itemStart)
	return jsonLayout{indent: indent, inline: !first && node != d.doc.root}
}

// itemLayout returns the layout for a value added to node, which follows its
// last item.
func (d *jsonDiff) itemLayout(node *jsonNode) jsonLayout {
	if len(node.items) > 0 {
		return d.layoutOf(node.items[len(node.items)-1])
	}
	indent, _ := d.doc.line(node.start)
	return jsonLayout{
		indent: indent + d.doc.indentUnit(),
		inline: !bytes.ContainsAny(d.doc.source[node.start:node.end], "\r\n"),
	}
}

func (d *jsonDiff) format(value any, layout jsonLayout) []byte {
	var data []byte
	var err error
	if layout.inline {
		data, err = json.Marshal(value)
	} else {
		data, err = json.MarshalIndent(value, layout.indent, d.doc.indentUnit())
		data = bytes.ReplaceAll(data, []byte("\n"), d.doc.newline())
	}
	if err != nil && d.err == nil {
		d.err = err
	}
	return data
}

func childPath(path []string, name string) []string {
	return append(slices.Clone(path), name)
}

var pointerEscaper = strings.NewReplacer("~", "~0", "/", "~1")

// jsonPointer returns path as an RFC 6901 pointer.
func jsonPointer(path []string) string {
	var out strings.Builder
	for _, name := range path {
		out.WriteByte('/')
		out.WriteString(pointerEscaper.Replace(name))
	}
	return out.String()
}
