package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer(t *testing.T) (*Server, *Store) {
	t.Helper()
	store := testStore(t)
	return NewServer(store), store
}

func doJSON(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func parseNoteResponse(t *testing.T, rec *httptest.ResponseRecorder) Note {
	t.Helper()
	var note Note
	if err := json.Unmarshal(rec.Body.Bytes(), &note); err != nil {
		t.Fatalf("decode note: %v body=%s", err, rec.Body.String())
	}
	return note
}

func TestNoteCRUDAndPinAPI(t *testing.T) {
	server, _ := testServer(t)

	create := doJSON(t, server, http.MethodPost, "/api/notes", noteInput{Title: "Home", Body: "Water the plants"})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status %d: %s", create.Code, create.Body.String())
	}
	note := parseNoteResponse(t, create)

	list := doJSON(t, server, http.MethodGet, "/api/notes", nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status %d", list.Code)
	}
	var notes []Note
	if err := json.Unmarshal(list.Body.Bytes(), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].ID != note.ID {
		t.Fatalf("list = %+v", notes)
	}

	update := doJSON(t, server, http.MethodPut, "/api/notes/"+note.ID, noteInput{Title: "Home", Body: "Water the ferns"})
	if update.Code != http.StatusOK {
		t.Fatalf("update status %d: %s", update.Code, update.Body.String())
	}
	updated := parseNoteResponse(t, update)
	if !strings.Contains(updated.Body, "Water the ferns") {
		t.Fatalf("updated body = %q", updated.Body)
	}

	pin := doJSON(t, server, http.MethodPost, "/api/notes/"+note.ID+"/pin", nil)
	if pin.Code != http.StatusOK {
		t.Fatalf("pin status %d: %s", pin.Code, pin.Body.String())
	}
	pinned := parseNoteResponse(t, pin)
	if !pinned.Pinned {
		t.Fatal("expected pinned note")
	}

	unpin := doJSON(t, server, http.MethodPost, "/api/unpin", nil)
	if unpin.Code != http.StatusNoContent {
		t.Fatalf("unpin status %d", unpin.Code)
	}

	del := doJSON(t, server, http.MethodDelete, "/api/notes/"+note.ID, nil)
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status %d", del.Code)
	}
	missing := doJSON(t, server, http.MethodGet, "/api/notes/"+note.ID, nil)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing status %d", missing.Code)
	}
}

func TestWidgetUnpinned(t *testing.T) {
	server, store := testServer(t)
	if _, err := store.Create("Secret", "do not show this"); err != nil {
		t.Fatal(err)
	}

	rec := doJSON(t, server, http.MethodGet, "/widgets/pinned", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var payload WidgetPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	assertWidgetShape(t, payload)
	if payload.Text != "No note pinned" {
		t.Fatalf("text = %q", payload.Text)
	}
	if len(payload.Buttons) != 1 || payload.Buttons[0].Link != "/new" {
		t.Fatalf("buttons = %+v", payload.Buttons)
	}
	body := rec.Body.String()
	if strings.Contains(body, "Secret") || strings.Contains(body, "do not show this") {
		t.Fatalf("unpinned widget leaked a note: %s", body)
	}
}

func TestWidgetPinned(t *testing.T) {
	server, store := testServer(t)
	note, err := store.Create("Kitchen", "Buy coffee beans\nAnd oat milk")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pin(note.ID); err != nil {
		t.Fatal(err)
	}

	rec := doJSON(t, server, http.MethodGet, "/widgets/pinned", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var payload WidgetPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	assertWidgetShape(t, payload)
	if payload.Title != "Kitchen" {
		t.Fatalf("title = %q", payload.Title)
	}
	if payload.Text != "Buy coffee beans" {
		t.Fatalf("text = %q", payload.Text)
	}
	if len(payload.Buttons) != 2 {
		t.Fatalf("buttons = %+v", payload.Buttons)
	}
	if payload.Buttons[0].Text != "Edit" || payload.Buttons[0].Link != "/edit" {
		t.Fatalf("edit button = %+v", payload.Buttons[0])
	}
	if payload.Buttons[1].Text != "New" || payload.Buttons[1].Link != "/new" {
		t.Fatalf("new button = %+v", payload.Buttons[1])
	}
}

func TestWidgetNeverLeaksOtherNotes(t *testing.T) {
	server, store := testServer(t)
	secret, err := store.Create("Private journal", "bank password is hunter2")
	if err != nil {
		t.Fatal(err)
	}
	visible, err := store.Create("Visible", "Call mom at 6")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pin(visible.ID); err != nil {
		t.Fatal(err)
	}

	rec := doJSON(t, server, http.MethodGet, "/widgets/pinned", nil)
	body := rec.Body.String()
	for _, leak := range []string{secret.ID, secret.Title, "bank password", "hunter2", "Private journal"} {
		if strings.Contains(body, leak) {
			t.Fatalf("widget leaked %q in %s", leak, body)
		}
	}
	if !strings.Contains(body, "Visible") || !strings.Contains(body, "Call mom at 6") {
		t.Fatalf("widget missing pinned note: %s", body)
	}
}

func TestEditRedirectsWhenNothingPinned(t *testing.T) {
	server, _ := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/edit", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("status %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Fatalf("location = %q", loc)
	}
}

func TestEditServesEditorWhenPinned(t *testing.T) {
	server, store := testServer(t)
	note, err := store.Create("Pinned", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pin(note.ID); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/edit", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Widget Notes") {
		t.Fatal("expected editor page")
	}
}

func TestNewRouteServesEditor(t *testing.T) {
	server, _ := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/new", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func assertWidgetShape(t *testing.T, payload WidgetPayload) {
	t.Helper()
	if payload.Type != "text-with-buttons" {
		t.Fatalf("type = %q", payload.Type)
	}
	if payload.Refresh != "30s" {
		t.Fatalf("refresh = %q", payload.Refresh)
	}
	if payload.Title == "" || payload.Text == "" {
		t.Fatalf("missing title/text: %+v", payload)
	}
	if len(payload.Buttons) == 0 || len(payload.Buttons) > 3 {
		t.Fatalf("buttons = %+v", payload.Buttons)
	}
	for _, button := range payload.Buttons {
		if button.Text == "" || button.Link == "" {
			t.Fatalf("incomplete button %+v", button)
		}
		if !strings.HasPrefix(button.Link, "/") {
			t.Fatalf("button link must be relative to this app: %q", button.Link)
		}
	}
}
