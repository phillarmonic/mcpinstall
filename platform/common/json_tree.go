package common

import (
	"bytes"
	"encoding/json/jsontext"

	"github.com/concertalis/jsonetto"
)

// jsonDocument is a JSON or JSONC document with the position of every value.
type jsonDocument struct {
	root *jsonNode
	// source is the document as the user wrote it.
	source []byte
	// standard is source with comments and trailing commas blanked. Both have
	// the same length, so one offset names the same place in each.
	standard []byte
}

// jsonNode is one value. names holds the member names of an object, in the
// order of items.
type jsonNode struct {
	names []string
	items []*jsonNode
	// itemStart is where the member name starts, or start for other values.
	itemStart  int
	start, end int
	kind       jsontext.Kind
}

// parseJSONDocument reads source. It fails on input jsonetto refuses, such as
// duplicate names or invalid UTF-8.
func parseJSONDocument(source []byte) (*jsonDocument, error) {
	standard, err := jsonetto.StandardizeJSONC(source)
	if err != nil {
		return nil, err
	}
	root, err := parseJSONNode(jsontext.NewDecoder(bytes.NewReader(standard)))
	if err != nil {
		return nil, err
	}
	return &jsonDocument{root: root, source: source, standard: standard}, nil
}

func parseJSONNode(decoder *jsontext.Decoder) (*jsonNode, error) {
	kind := decoder.PeekKind()
	if kind != '{' && kind != '[' {
		raw, err := decoder.ReadValue()
		if err != nil {
			return nil, err
		}
		end := int(decoder.InputOffset())
		start := end - len(raw)
		return &jsonNode{kind: kind, start: start, end: end, itemStart: start}, nil
	}

	if _, err := decoder.ReadToken(); err != nil {
		return nil, err
	}
	start := int(decoder.InputOffset()) - 1
	node := &jsonNode{kind: kind, start: start, itemStart: start}
	for {
		if next := decoder.PeekKind(); next == '}' || next == ']' {
			break
		}
		nameStart := -1
		if kind == '{' {
			raw, err := decoder.ReadValue()
			if err != nil {
				return nil, err
			}
			nameStart = int(decoder.InputOffset()) - len(raw)
			name, err := jsontext.AppendUnquote(nil, raw)
			if err != nil {
				return nil, err
			}
			node.names = append(node.names, string(name))
		}
		item, err := parseJSONNode(decoder)
		if err != nil {
			return nil, err
		}
		if nameStart >= 0 {
			item.itemStart = nameStart
		}
		node.items = append(node.items, item)
	}
	if _, err := decoder.ReadToken(); err != nil {
		return nil, err
	}
	node.end = int(decoder.InputOffset())
	return node, nil
}

func (n *jsonNode) isContainer() bool { return n.kind == '{' || n.kind == '[' }

// member returns the value stored under name, or nil.
func (n *jsonNode) member(name string) *jsonNode {
	for i, candidate := range n.names {
		if candidate == name {
			return n.items[i]
		}
	}
	return nil
}

// at follows object member names from the root, returning nil when one is
// missing.
func (d *jsonDocument) at(path []string) *jsonNode {
	node := d.root
	for _, name := range path {
		if node = node.member(name); node == nil {
			return nil
		}
	}
	return node
}

// commented reports whether source[start:end] holds a comment.
func (d *jsonDocument) commented(start, end int) bool {
	for i := start; i < end; i++ {
		if d.source[i] == '/' && d.standard[i] == ' ' {
			return true
		}
	}
	return false
}

func (d *jsonDocument) hasComments() bool { return d.commented(0, len(d.source)) }

// line returns the indentation of the line holding position, and whether
// position is the first thing on that line.
func (d *jsonDocument) line(position int) (indent string, first bool) {
	start := bytes.LastIndexAny(d.source[:position], "\r\n") + 1
	end := start
	for end < position && (d.source[end] == ' ' || d.source[end] == '\t') {
		end++
	}
	return string(d.source[start:end]), end == position
}

// indentUnit returns the indentation of one level, or two spaces when the
// document does not show it.
func (d *jsonDocument) indentUnit() string {
	if len(d.root.items) > 0 {
		if indent, first := d.line(d.root.items[0].itemStart); first && indent != "" {
			return indent
		}
	}
	return "  "
}

func (d *jsonDocument) newline() []byte {
	if bytes.Contains(d.source, []byte("\r\n")) {
		return []byte("\r\n")
	}
	return []byte("\n")
}
