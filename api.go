package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
)

type server struct {
	root *os.Root
	ask  func(context.Context, string, []byte, bool) (string, error)
	edit sync.Mutex
}

// Each action works from a fresh snapshot, including edits made outside the app.
type session struct {
	*server
	workspace
	ctx context.Context
}

type idInput struct {
	ID string `json:"id"`
}

var errChanged = errors.New("the vault changed since this page loaded. Refresh before trying again")

func (s *server) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		state, err := load(s.root)
		respond(w, state, err)
	})
	m.HandleFunc("GET /api/source/{id}", s.readSource)
	m.HandleFunc("GET /api/activities", func(w http.ResponseWriter, _ *http.Request) {
		respond(w, activities, nil)
	})
	m.HandleFunc("GET /api/courses", func(w http.ResponseWriter, _ *http.Request) {
		plans, err := catalog()
		respond(w, plans, err)
	})
	post(s, m, "translate", (*session).translate)
	m.HandleFunc("GET /api/pdf/{id}", s.pdf)
	post(s, m, "path", (*session).savePath)
	post(s, m, "plan", (*session).plan)
	post(s, m, "source", (*session).saveSource)
	post(s, m, "search", (*session).search)
	post(s, m, "tutor", (*session).saveTutor)
	post(s, m, "select-tutor", (*session).selectTutor)
	post(s, m, "exercises", (*session).exercises)
	post(s, m, "answer", (*session).answer)
	post(s, m, "self-check", (*session).selfCheck)
	post(s, m, "feedback", (*session).feedback)
	post(s, m, "follow-up", (*session).followUp)
	post(s, m, "hint", (*session).hint)
	post(s, m, "discuss", (*session).discuss)
	post(s, m, "nearby", (*session).nearby)
	post(s, m, "interview", (*session).interview)
	post(s, m, "explain", (*session).explain)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		m.ServeHTTP(w, r)
	})
}

func post[T any](s *server, mux *http.ServeMux, route string, run func(*session, T) (any, error)) {
	mux.HandleFunc("POST /api/"+route, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "Send JSON", http.StatusUnsupportedMediaType)
			return
		}
		var input T
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 24<<20))
		if err != nil {
			http.Error(w, "Could not read request (24 MB maximum)", http.StatusRequestEntityTooLarge)
			return
		}
		if err = decode(body, &input); err != nil {
			http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if !s.edit.TryLock() {
			http.Error(w, "A session is busy. Wait for the current action to finish.", http.StatusConflict)
			return
		}
		defer s.edit.Unlock()
		state, err := load(s.root)
		if err != nil {
			respond(w, nil, err)
			return
		}
		if state.Revision != r.Header.Get("If-Match") {
			http.Error(w, errChanged.Error(), http.StatusConflict)
			return
		}
		result, err := run(&session{s, state, r.Context()}, input)
		respond(w, result, err)
	})
}

func respond(w http.ResponseWriter, value any, err error) {
	if err != nil {
		status := http.StatusUnprocessableEntity
		if errors.Is(err, errChanged) {
			status = http.StatusConflict
		}
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(value)
}

func (s *session) saveRecord() error {
	return saveJSON(s.root, "lesson.json", s.Record)
}

func (s *session) saveTutor(n note) (any, error) {
	if n.ID == "" {
		n.ID = fileID(n.Title)
	} else if _, ok := findNote(s.Tutors, n.ID); !ok {
		return nil, fmt.Errorf("unknown tutor %q", n.ID)
	}
	return n.ID, writeNote(s.root, "tutors", n)
}

func (s *session) selectTutor(input idInput) (any, error) {
	if _, ok := findNote(s.Tutors, input.ID); !ok {
		return nil, errors.New("choose an existing tutor")
	}
	s.Record.Tutor = input.ID
	return nil, s.saveRecord()
}
