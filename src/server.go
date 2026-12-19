package main

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

type Server struct {
	store *Store
	mux   *http.ServeMux
}

type noteInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func NewServer(store *Store) *Server {
	s := &Server{store: store, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.URL.Path)
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	web, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(web))

	s.mux.HandleFunc("GET /{$}", s.handleIndex)
	s.mux.HandleFunc("GET /new", s.handleIndex)
	s.mux.HandleFunc("GET /edit", s.handleEdit)
	s.mux.HandleFunc("GET /n/{id}", s.handleIndex)
	s.mux.Handle("GET /styles.css", fileServer)
	s.mux.Handle("GET /app.js", fileServer)
	s.mux.Handle("GET /favicon.svg", fileServer)
	s.mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, webFS, "web/favicon.svg")
	})
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /widgets/pinned", s.handleWidget)
	s.mux.HandleFunc("GET /api/notes", s.handleList)
	s.mux.HandleFunc("POST /api/notes", s.handleCreate)
	s.mux.HandleFunc("GET /api/notes/{id}", s.handleGet)
	s.mux.HandleFunc("PUT /api/notes/{id}", s.handleUpdate)
	s.mux.HandleFunc("DELETE /api/notes/{id}", s.handleDelete)
	s.mux.HandleFunc("POST /api/notes/{id}/pin", s.handlePin)
	s.mux.HandleFunc("POST /api/unpin", s.handleUnpin)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, webFS, "web/index.html")
}

func (s *Server) handleEdit(w http.ResponseWriter, r *http.Request) {
	_, pinned, err := s.store.Pinned()
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	if !pinned {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	http.ServeFileFS(w, r, webFS, "web/index.html")
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) handleWidget(w http.ResponseWriter, r *http.Request) {
	note, pinned, err := s.store.Pinned()
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	payload := unpinnedWidget()
	if pinned {
		payload = pinnedWidget(note)
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	notes, err := s.store.List()
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	if notes == nil {
		notes = []Note{}
	}
	writeJSON(w, http.StatusOK, notes)
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	input, err := readNoteInput(r)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	note, err := s.store.Create(input.Title, input.Body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, note)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	note, err := s.store.Get(r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	input, err := readNoteInput(r)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	note, err := s.store.Update(r.PathValue("id"), input.Title, input.Body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Delete(r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePin(w http.ResponseWriter, r *http.Request) {
	note, err := s.store.Pin(r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (s *Server) handleUnpin(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Unpin(); err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readNoteInput(r *http.Request) (noteInput, error) {
	defer r.Body.Close()
	limited := io.LimitReader(r.Body, maxBodyBytes+4096)
	var input noteInput
	if err := json.NewDecoder(limited).Decode(&input); err != nil {
		return noteInput{}, err
	}
	input.Title = strings.TrimSpace(input.Title)
	return input, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeStoreError(w http.ResponseWriter, err error) {
	status, message := statusError(err)
	if status == 500 && !errors.Is(err, errNotFound) {
		log.Printf("store error: %s", formatStoreError(err))
	}
	http.Error(w, message, status)
}
