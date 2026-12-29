package main

import (
	"context"
	"testing"
)

func TestSelfCheckResumesAndSchedulesWithoutTutor(t *testing.T) {
	dir := t.TempDir()
	s := testServer(t, dir)
	in := submission{Lesson: "go-slices", Mode: "teach", Answer: "The view shares storage."}
	id := send(t, s, "answer", in, 200)
	s = testServer(t, dir)
	req := map[string]string{"id": id, "rating": "invalid"}
	send(t, s, "self-check", req, 422)
	if a := snapshot(t, s).Record.Attempts[0]; a.Feedback != "" || a.Due != nil {
		t.Fatal("an invalid rating must leave the saved answer pending")
	}
	req["rating"] = "hard"
	send(t, s, "self-check", req, 200)
	send(t, s, "self-check", req, 422)
	state := snapshot(t, s)
	_, lesson := state.lookup(in.Lesson)
	a := state.Record.Attempts[0]
	if len(state.Record.Attempts) != 1 || a.ID != id || a.Feedback != lesson.Check || a.Tutor != "" ||
		a.Answer != in.Answer || a.Rating != "hard" || a.Due == nil {
		t.Fatalf("incorrect self-check: %+v", a)
	}

	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		return "What if the slice was copied into fresh storage?", nil
	}
	req["id"] = send(t, s, "follow-up", idInput{in.Lesson}, 200)
	send(t, s, "self-check", req, 422)
	send(t, s, "answer", in, 200)
	send(t, s, "self-check", req, 422)
	if a := snapshot(t, s).Record.Attempts[1]; a.Feedback != "" || a.Due != nil {
		t.Fatal("a different question cannot be checked against the original model answer")
	}
}
