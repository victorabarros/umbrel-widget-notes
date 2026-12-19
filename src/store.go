package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	maxTitleRunes = 120
	maxBodyBytes  = 100_000
	pinnedFile    = "pinned"
	notesDirName  = "notes"
)

var (
	errNotFound     = errors.New("note not found")
	errInvalidID    = errors.New("invalid note id")
	errInvalidTitle = errors.New("title is required")
	errNoteTooLarge = errors.New("note is too large")
)

// Note is a single markdown note stored on disk.
type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Pinned    bool      `json:"pinned"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Store keeps notes as markdown files under a data directory.
type Store struct {
	root string
	mu   sync.Mutex
}

func NewStore(root string) (*Store, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("data directory is required")
	}
	if err := os.MkdirAll(filepath.Join(root, notesDirName), 0o755); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

func (s *Store) notesDir() string {
	return filepath.Join(s.root, notesDirName)
}

func (s *Store) notePath(id string) string {
	return filepath.Join(s.notesDir(), id+".md")
}

func (s *Store) pinPath() string {
	return filepath.Join(s.root, pinnedFile)
}

func validID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func newID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(strings.ReplaceAll(title, "\n", " "))
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return "", errInvalidTitle
	}
	if utf8.RuneCountInString(title) > maxTitleRunes {
		runes := []rune(title)
		title = string(runes[:maxTitleRunes])
	}
	return title, nil
}

func encodeNote(title, body string) string {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return "# " + title + "\n\n" + body
}

func decodeNote(id, content string, updated time.Time, pinnedID string) Note {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	title := "Untitled"
	body := content
	if strings.HasPrefix(content, "# ") {
		rest := content[2:]
		line, remainder, found := strings.Cut(rest, "\n")
		title = strings.TrimSpace(line)
		if title == "" {
			title = "Untitled"
		}
		if found {
			body = strings.TrimPrefix(remainder, "\n")
		} else {
			body = ""
		}
	}
	return Note{
		ID:        id,
		Title:     title,
		Body:      body,
		Pinned:    pinnedID != "" && pinnedID == id,
		UpdatedAt: updated.UTC(),
	}
}

func (s *Store) readPinnedID() string {
	data, err := os.ReadFile(s.pinPath())
	if err != nil {
		return ""
	}
	id := strings.TrimSpace(string(data))
	if !validID(id) {
		return ""
	}
	if _, err := os.Stat(s.notePath(id)); err != nil {
		return ""
	}
	return id
}

func (s *Store) writePinnedID(id string) error {
	if id == "" {
		err := os.Remove(s.pinPath())
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return atomicWrite(s.pinPath(), []byte(id+"\n"))
}

func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func (s *Store) loadNote(id, pinnedID string) (Note, error) {
	if !validID(id) {
		return Note{}, errInvalidID
	}
	path := s.notePath(id)
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Note{}, errNotFound
		}
		return Note{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Note{}, err
	}
	return decodeNote(id, string(data), info.ModTime(), pinnedID), nil
}

func (s *Store) List() ([]Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	pinnedID := s.readPinnedID()
	entries, err := os.ReadDir(s.notesDir())
	if err != nil {
		return nil, err
	}
	notes := make([]Note, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".md")
		note, err := s.loadNote(id, pinnedID)
		if err != nil {
			continue
		}
		notes = append(notes, note)
	}
	sort.Slice(notes, func(i, j int) bool {
		if notes[i].Pinned != notes[j].Pinned {
			return notes[i].Pinned
		}
		if !notes[i].UpdatedAt.Equal(notes[j].UpdatedAt) {
			return notes[i].UpdatedAt.After(notes[j].UpdatedAt)
		}
		return notes[i].Title < notes[j].Title
	})
	return notes, nil
}

func (s *Store) Get(id string) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadNote(id, s.readPinnedID())
}

func (s *Store) Pinned() (Note, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.readPinnedID()
	if id == "" {
		return Note{}, false, nil
	}
	note, err := s.loadNote(id, id)
	if err != nil {
		if errors.Is(err, errNotFound) {
			return Note{}, false, nil
		}
		return Note{}, false, err
	}
	return note, true, nil
}

func (s *Store) Create(title, body string) (Note, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Note{}, err
	}
	if len(body) > maxBodyBytes {
		return Note{}, errNoteTooLarge
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id, err := newID()
	if err != nil {
		return Note{}, err
	}
	if err := atomicWrite(s.notePath(id), []byte(encodeNote(title, body))); err != nil {
		return Note{}, err
	}
	return s.loadNote(id, s.readPinnedID())
}

func (s *Store) Update(id, title, body string) (Note, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Note{}, err
	}
	if len(body) > maxBodyBytes {
		return Note{}, errNoteTooLarge
	}
	if !validID(id) {
		return Note{}, errInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := os.Stat(s.notePath(id)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Note{}, errNotFound
		}
		return Note{}, err
	}
	if err := atomicWrite(s.notePath(id), []byte(encodeNote(title, body))); err != nil {
		return Note{}, err
	}
	return s.loadNote(id, s.readPinnedID())
}

func (s *Store) Delete(id string) error {
	if !validID(id) {
		return errInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.Remove(s.notePath(id)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errNotFound
		}
		return err
	}
	if s.readPinnedID() == id || strings.TrimSpace(readFileString(s.pinPath())) == id {
		if err := s.writePinnedID(""); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Pin(id string) (Note, error) {
	if !validID(id) {
		return Note{}, errInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	note, err := s.loadNote(id, id)
	if err != nil {
		return Note{}, err
	}
	if err := s.writePinnedID(id); err != nil {
		return Note{}, err
	}
	note.Pinned = true
	return note, nil
}

func (s *Store) Unpin() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writePinnedID("")
}

func readFileString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

func previewLine(body string) string {
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.TrimLeft(line, "#*- ")
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		return truncateRunes(line, 80)
	}
	return "Empty note"
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	if max < 1 {
		return ""
	}
	return string(runes[:max-1]) + "…"
}

func widgetTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "Untitled"
	}
	return truncateRunes(title, 40)
}

func statusError(err error) (int, string) {
	switch {
	case errors.Is(err, errNotFound):
		return 404, "Note not found"
	case errors.Is(err, errInvalidID):
		return 400, "Invalid note id"
	case errors.Is(err, errInvalidTitle):
		return 400, "Title is required"
	case errors.Is(err, errNoteTooLarge):
		return 400, "Note is too large"
	default:
		return 500, "Something went wrong"
	}
}

func formatStoreError(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%v", err)
}
