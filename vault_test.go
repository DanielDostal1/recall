package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDamagedRecordsAreNeverReplaced(t *testing.T) {
	s := testServer(t, t.TempDir())
	for _, bad := range []string{`{"attempts":`, `null`, `{}`, `{"attempts":[],"interviews":[],"extra":1}`, `{} {}`} {
		if err := s.root.WriteFile("lesson.json", []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := load(s.root); err == nil || !strings.Contains(err.Error(), "lesson.json") {
			t.Fatalf("expected the damaged filename for %q, got %v", bad, err)
		}
		b, err := s.root.ReadFile("lesson.json")
		if err != nil || string(b) != bad {
			t.Fatalf("record changed: %q, %v", b, err)
		}
	}
}

func TestExternalEditWhileTutorIsWorking(t *testing.T) {
	s := testServer(t, t.TempDir())
	id := send(t, s, "answer", submission{Mode: "teach", Lesson: "go-slices", Answer: "A shared window."}, 200)
	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		r := snapshot(t, s).Record
		r.Attempts[0].Answer = "A window onto shared memory."
		if err := saveJSON(s.root, "lesson.json", r); err != nil {
			t.Fatal(err)
		}
		return `{"feedback":"Old response","rating":"good"}`, nil
	}
	send(t, s, "feedback", idInput{id}, http.StatusConflict)
	a := snapshot(t, s).Record.Attempts[0]
	if a.Answer != "A window onto shared memory." || a.Feedback != "" {
		t.Fatal("overwrote a concurrent edit")
	}
}

func TestDraftAndSuggestionsDoNotEnrollLearner(t *testing.T) {
	s := testServer(t, t.TempDir())
	initial := snapshot(t, s)
	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		return `{"title":"Latin","goal":"Read a poem","lessons":[{"title":"Meter","objective":"Scan a line"}]}`, nil
	}
	send(t, s, "plan", planRequest{Path: pathPlan{Goal: "Read a poem"}}, 200)
	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		return `[{"title":"Memory","goal":"Explain allocation","reason":"Related to slices"}]`, nil
	}
	send(t, s, "nearby", idInput{"go-slices"}, 200)
	if snapshot(t, s).Revision != initial.Revision {
		t.Fatal("viewing a draft or suggestion changed the vault")
	}
	p := initial.Paths[0]
	send(t, s, "answer", submission{Mode: "cards", Lesson: p.Lessons[0].ID, Rating: "easy"}, 200)
	p.Lessons[0], p.Lessons[1] = p.Lessons[1], p.Lessons[0]
	send(t, s, "path", p, 200)
	p.Lessons = p.Lessons[:1]
	send(t, s, "path", p, 422)
	if saved := snapshot(t, s); saved.Paths[0].Lessons[1].ID != saved.Record.Attempts[0].Lesson {
		t.Fatal("reordering detached history")
	}
}

func TestLocalRequestsAndMaterialBoundaries(t *testing.T) {
	s := testServer(t, t.TempDir())
	for _, tc := range []struct{ host, origin string }{
		{"example.org:8080", ""},
		{"127.0.0.1:8080", "https://example.org"},
	} {
		r := httptest.NewRequest("POST", "http://"+tc.host+"/api/answer", nil)
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		localOnly(s.routes()).ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("request from %s to %s returned %d", tc.origin, tc.host, w.Code)
		}
	}
	send(t, s, "source", sourceRequest{ID: "../tutors/sage", Title: "Test", Body: "Replacement"}, 422)
	for _, address := range []string{"127.0.0.1:80", "[::1]:443", "10.0.0.1:80", "169.254.169.254:80", "[::ffff:192.168.0.1]:443"} {
		if publicDial("tcp", address, nil) == nil {
			t.Errorf("allowed private address %s", address)
		}
	}
	text, title, err := pageText([]byte(`<title>Notes</title><nav>ignore</nav><main><h1>Study</h1><p>A &amp; B</p><pre>x := 1</pre><script>ignore</script></main>`))
	if err != nil || title != "Notes" || !strings.Contains(text, "A & B") || !strings.Contains(text, "```\nx := 1") || strings.Contains(text, "ignore") {
		t.Fatalf("unusable article %q %q: %v", title, text, err)
	}
}

func TestNewPersonalVaultHasNoSampleHistory(t *testing.T) {
	root, err := openVault(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	w, err := load(root)
	if err != nil || len(w.Paths) != 0 || len(w.Tutors) == 0 {
		t.Fatalf("new personal vault: %+v, %v", w, err)
	}
	if _, err := root.Stat("lesson.json"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected history: %v", err)
	}
}
