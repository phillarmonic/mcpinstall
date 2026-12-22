package install

import (
	"bytes"
	"strings"
	"testing"
)

func TestUpsertManagedCreatesAndReplacesTheOwnedSection(t *testing.T) {
	body := []byte("kit tools first\n")
	created, changed := upsertManaged(nil, body, testBegin, testEnd)
	if !changed {
		t.Fatal("expected a create")
	}
	if string(created) != managedBlock(body, testBegin, testEnd) {
		t.Fatalf("created = %q", created)
	}

	same, changed := upsertManaged(created, body, testBegin, testEnd)
	if changed {
		t.Fatalf("identical section reported a change: %q", same)
	}

	updated, changed := upsertManaged(created, []byte("new body"), testBegin, testEnd)
	if !changed {
		t.Fatal("expected a replace")
	}
	if !strings.Contains(string(updated), "new body") {
		t.Fatalf("updated = %q", updated)
	}
}

func TestUpsertManagedAppendsToExistingNotes(t *testing.T) {
	existing := []byte("# User notes\nKeep this.\n")
	next, changed := upsertManaged(existing, []byte("kit"), testBegin, testEnd)
	if !changed {
		t.Fatal("expected an append")
	}
	text := string(next)
	for _, want := range []string{"# User notes", "Keep this.", testBegin, "kit", testEnd} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
}

func TestUpsertAndRemoveManagedPreserveExactUserBytes(t *testing.T) {
	for _, user := range [][]byte{
		[]byte("keep"),
		[]byte("# Notes\n\nKeep this.  \n\n"),
		[]byte("\n leading and trailing \n"),
	} {
		existing, changed := upsertManaged(user, []byte("body"), testBegin, testEnd)
		if !changed {
			t.Fatalf("expected an append for %q", user)
		}
		if !bytes.HasPrefix(existing, user) {
			t.Fatalf("append altered user bytes: got %q, want prefix %q", existing, user)
		}
		if !strings.Contains(string(existing), "\n"+testBegin) {
			t.Fatalf("the section does not start on its own line: %q", existing)
		}
		if again, changedAgain := upsertManaged(existing, []byte("body"), testBegin, testEnd); changedAgain {
			t.Fatalf("second upsert changed %q to %q", existing, again)
		}
		existing, _ = upsertManaged(existing, []byte("replaced"), testBegin, testEnd)
		next, found := removeManaged(existing, testBegin, testEnd)
		if !found {
			t.Fatalf("expected to find the section for %q", user)
		}
		if !bytes.Equal(next, user) {
			t.Fatalf("remove restored %q, want %q", next, user)
		}
	}
}

func TestRemoveManagedLeavesSurroundingText(t *testing.T) {
	existing, _ := upsertManaged([]byte("keep me\n"), []byte("kit"), testBegin, testEnd)
	next, found := removeManaged(existing, testBegin, testEnd)
	if !found {
		t.Fatal("expected to find the section")
	}
	if string(next) != "keep me\n" {
		t.Fatalf("next = %q", next)
	}

	_, found = removeManaged(next, testBegin, testEnd)
	if found {
		t.Fatal("second remove found a section")
	}
}
