package install

import "strings"

// managedMarkers returns the HTML comment markers that delimit a managed
// guidance section for the given prefix, for example "myserver" gives
// "<!-- myserver-guidance:begin -->" and "<!-- myserver-guidance:end -->".
func managedMarkers(marker string) (begin, end string) {
	return "<!-- " + marker + "-guidance:begin -->", "<!-- " + marker + "-guidance:end -->"
}

// upsertManaged replaces the managed section or appends it on its own line.
// When the user's text has no final newline, one is added as a separator and
// the section is written without its own final newline. That shape tells
// removeMarked to drop the separator, so the user's bytes come back exactly.
func upsertManaged(existing, body []byte, beginMark, endMark string) (next []byte, changed bool) {
	block := managedBlock(body, beginMark, endMark)
	start, end, ok := markedSpan(existing, beginMark, endMark)
	if !ok {
		if len(existing) == 0 {
			return []byte(block), true
		}
		if existing[len(existing)-1] != '\n' {
			return []byte(string(existing) + "\n" + strings.TrimSuffix(block, "\n")), true
		}
		return []byte(string(existing) + block), true
	}
	if endsWithoutNewline(existing, end) {
		block = strings.TrimSuffix(block, "\n")
	}
	updated := string(existing[:start]) + block + string(existing[end:])
	if updated == string(existing) {
		return existing, false
	}
	return []byte(updated), true
}

func removeManaged(existing []byte, beginMark, endMark string) (next []byte, found bool) {
	return removeMarked(existing, beginMark, endMark)
}

func removeMarked(existing []byte, begin, endMark string) (next []byte, found bool) {
	start, end, ok := markedSpan(existing, begin, endMark)
	if !ok {
		return existing, false
	}
	if start > 0 && existing[start-1] == '\n' && endsWithoutNewline(existing, end) {
		start--
	}
	out := string(existing[:start]) + string(existing[end:])
	if out == "" {
		return nil, true
	}
	return []byte(out), true
}

// endsWithoutNewline reports whether a section ending at end closes the file
// without a final newline.
func endsWithoutNewline(existing []byte, end int) bool {
	return end == len(existing) && existing[end-1] != '\n'
}

func managedBlock(body []byte, beginMark, endMark string) string {
	text := strings.TrimRight(string(body), "\n")
	return beginMark + "\n" + text + "\n" + endMark + "\n"
}

func markedSpan(existing []byte, begin, endMark string) (start, end int, ok bool) {
	s := string(existing)
	start = strings.Index(s, begin)
	endAt := strings.Index(s, endMark)
	if start < 0 || endAt < start {
		return 0, 0, false
	}
	end = endAt + len(endMark)
	if end < len(s) && s[end] == '\n' {
		end++
	}
	return start, end, true
}
