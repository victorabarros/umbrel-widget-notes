package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestCreateReadUpdateDelete(t *testing.T) {
	store := testStore(t)

	created, err := store.Create("Shopping", "Buy milk\nCall the dentist")
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != "Shopping" {
		t.Fatalf("title = %q", created.Title)
	}
	if !strings.Contains(created.Body, "Buy milk") {
		t.Fatalf("body = %q", created.Body)
	}

	path := filepath.Join(store.notesDir(), created.ID+".md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "# Shopping\n") {
		t.Fatalf("markdown file = %q", raw)
	}

	got, err := store.Get(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Shopping" || !strings.Contains(got.Body, "Call the dentist") {
		t.Fatalf("got %+v", got)
	}

	updated, err := store.Update(created.ID, "Groceries", "Buy oat milk")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Groceries" || !strings.Contains(updated.Body, "Buy oat milk") {
		t.Fatalf("updated %+v", updated)
	}

	listed, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("list = %+v", listed)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(created.ID); err != errNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestPinExactlyOneNote(t *testing.T) {
	store := testStore(t)
	first, err := store.Create("First", "one")
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Create("Second", "two")
	if err != nil {
		t.Fatal(err)
	}

	if _, ok, err := store.Pinned(); err != nil || ok {
		t.Fatalf("expected nothing pinned, ok=%v err=%v", ok, err)
	}

	if _, err := store.Pin(first.ID); err != nil {
		t.Fatal(err)
	}
	pinned, ok, err := store.Pinned()
	if err != nil || !ok || pinned.ID != first.ID {
		t.Fatalf("pinned first: %+v ok=%v err=%v", pinned, ok, err)
	}

	if _, err := store.Pin(second.ID); err != nil {
		t.Fatal(err)
	}
	pinned, ok, err = store.Pinned()
	if err != nil || !ok || pinned.ID != second.ID {
		t.Fatalf("pinned second: %+v ok=%v err=%v", pinned, ok, err)
	}

	gotFirst, err := store.Get(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotFirst.Pinned {
		t.Fatal("first note should no longer be pinned")
	}

	if err := store.Unpin(); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.Pinned(); err != nil || ok {
		t.Fatalf("expected unpinned, ok=%v err=%v", ok, err)
	}
}

func TestDeletePinnedNoteClearsPin(t *testing.T) {
	store := testStore(t)
	note, err := store.Create("Home", "Remember the keys")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pin(note.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(note.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.Pinned(); err != nil || ok {
		t.Fatalf("pin should clear after delete, ok=%v err=%v", ok, err)
	}
}

func TestPersistenceSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	note, err := store.Create("Keep me", "Still here after restart")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pin(note.ID); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.Get(note.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Keep me" || !strings.Contains(got.Body, "Still here after restart") {
		t.Fatalf("reopened note = %+v", got)
	}
	pinned, ok, err := reopened.Pinned()
	if err != nil || !ok || pinned.ID != note.ID {
		t.Fatalf("reopened pin = %+v ok=%v err=%v", pinned, ok, err)
	}
}

func TestRejectsPathTraversalIDs(t *testing.T) {
	store := testStore(t)
	if _, err := store.Get("../secret"); err != errInvalidID {
		t.Fatalf("got %v", err)
	}
	if err := store.Delete("foo/bar"); err != errInvalidID {
		t.Fatalf("got %v", err)
	}
}
