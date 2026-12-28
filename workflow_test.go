package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func testServer(t *testing.T, dir string) *server {
	t.Helper()
	root, err := openVault(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return &server{root: root, ask: func(context.Context, string, []byte, bool) (string, error) {
		t.Fatal("unexpected agent call")
		return "", nil
	}}
}

func snapshot(t *testing.T, s *server) workspace {
	t.Helper()
	state, err := load(s.root)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func send(t *testing.T, s *server, route string, data any, want int) string {
	t.Helper()
	body, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/"+route, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("If-Match", snapshot(t, s).Revision)
	res := httptest.NewRecorder()
	s.routes().ServeHTTP(res, req)
	if res.Code != want {
		t.Fatalf("%s: got %d, want %d: %s", route, res.Code, want, res.Body.String())
	}
	return strings.Trim(res.Body.String(), "\n\"")
}

func TestTwoVisitsAfterFailedFeedback(t *testing.T) {
	dir := t.TempDir()
	s := testServer(t, dir)
	const answer = "I think it's a photocopy.\n\nSo the original \"nums\" won't change."
	in := submission{Lesson: "go-slices", Mode: "teach", Answer: answer}
	id := send(t, s, "answer", in, 200)
	send(t, s, "answer", in, 422)
	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		if got := snapshot(t, s).Record.Attempts; len(got) != 1 || got[0].Answer != answer || got[0].Due != nil {
			t.Fatalf("not durably pending before agent call: %+v", got)
		}
		return "", context.DeadlineExceeded
	}
	send(t, s, "feedback", idInput{id}, 422)
	s = testServer(t, dir)
	send(t, s, "select-tutor", idInput{"trace"}, 200)
	s.ask = func(_ context.Context, _ string, input []byte, web bool) (string, error) {
		for _, text := range []string{"photocopy", "skeptical reviewer", "window into an array"} {
			if web || !bytes.Contains(input, []byte(text)) {
				t.Errorf("missing tutor context: %q", text)
			}
		}
		return `{"feedback":"The two slices share storage.","rating":"again"}`, nil
	}
	send(t, s, "feedback", idInput{id}, 200)
	got := snapshot(t, s).Record.Attempts
	if len(got) != 1 || got[0].Answer != answer || got[0].ID != id || got[0].Due == nil || got[0].Tutor != "trace" {
		t.Fatalf("retry changed the original attempt: %+v", got)
	}
	copyDir := t.TempDir()
	if err := os.CopyFS(copyDir, s.root.FS()); err != nil {
		t.Fatal(err)
	}
	second := testServer(t, copyDir)
	const question = "If it were a photocopy, what would changing nums[1] do to view?"
	second.ask = func(_ context.Context, _ string, input []byte, _ bool) (string, error) {
		if !bytes.Contains(input, []byte("photocopy")) || !bytes.Contains(input, []byte(got[0].Feedback)) {
			t.Error("fresh call missing prior answer or feedback")
		}
		return question, nil
	}
	follow := send(t, second, "follow-up", idInput{in.Lesson}, 200)
	second = testServer(t, copyDir)
	send(t, second, "follow-up", idInput{in.Lesson}, 422)
	in.Answer = "They point at the same element."
	send(t, second, "answer", in, 200)
	got = snapshot(t, second).Record.Attempts
	if len(got) != 2 || got[1].ID != follow || got[1].Question != question || got[1].Answer != in.Answer || got[1].Feedback != "" {
		t.Fatalf("follow-up was not resumed: %+v", got)
	}
}

func TestIndividualReviewIntervals(t *testing.T) {
	s := testServer(t, t.TempDir())
	card := submission{Lesson: "go-slices", Mode: "cards", Rating: "good"}
	send(t, s, "answer", card, 200)
	send(t, s, "answer", card, 200)
	card.Index, card.Rating = 1, "again"
	send(t, s, "answer", card, 200)
	choice := 1
	quiz := submission{Lesson: card.Lesson, Mode: "quiz", Choice: &choice, Rating: "easy"}
	send(t, s, "answer", quiz, 200)
	choice = 2
	send(t, s, "answer", quiz, 200)
	choice = -1
	send(t, s, "answer", quiz, 422)
	got := snapshot(t, s).Record.Attempts
	if len(got) != 5 || got[1].Minutes <= got[0].Minutes || got[2].Minutes >= got[0].Minutes ||
		got[3].Rating != "again" || got[4].Rating != "good" || got[4].Due.Before(*got[3].Due) {
		t.Fatalf("reviews should track each prompt and grade the actual quiz answer: %+v", got)
	}
}

func TestInterviewSurvivesFailureAndInformsNewTutor(t *testing.T) {
	s := testServer(t, t.TempDir())
	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		return "How do you copy a Python list?", nil
	}
	id := send(t, s, "interview", interviewRequest{Subject: "Python"}, 200)
	send(t, s, "interview", interviewRequest{ID: id, Answer: "I use Python for work. b=a creates a new copy."}, 200)
	s.ask = func(context.Context, string, []byte, bool) (string, error) { return "", errors.New("offline") }
	send(t, s, "interview", idInput{id}, 422)
	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		return `{"reported":"uses Python at work","evidence":"knows assignment","gap":"aliasing","question":"What does b.append do to a?"}`, nil
	}
	send(t, s, "interview", idInput{id}, 200)
	turns := snapshot(t, s).Record.Interviews[0].Turns
	if len(turns) != 2 || turns[0].Gap != "aliasing" || turns[0].Answer == "" || turns[1].Question == "" {
		t.Fatalf("lost interview state: %+v", turns)
	}
	send(t, s, "select-tutor", idInput{"wren"}, 200)
	s.ask = func(_ context.Context, _ string, data []byte, _ bool) (string, error) {
		if !bytes.Contains(data, []byte("Reported: uses Python at work; observed: knows assignment")) {
			t.Error("background should be shared without conflating claims and evidence")
		}
		return "Consider a second name for the same object.", nil
	}
	send(t, s, "hint", idInput{"go-slices"}, 200)
}
