package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestActivitiesAreOptionalAndAllowlisted(t *testing.T) {
	s := testServer(t, t.TempDir())
	res := httptest.NewRecorder()
	s.routes().ServeHTTP(res, httptest.NewRequest("GET", "/api/activities", nil))
	var catalog map[string]map[string]string
	if err := decode(res.Body.Bytes(), &catalog); err != nil || len(catalog) == 0 {
		t.Fatal("missing activity registry", err)
	}
	p := snapshot(t, s).Paths[0]
	p.Lessons[0].Activity = "https://example.org"
	send(t, s, "path", p, 422)
	for id, entry := range catalog {
		if !validID.MatchString(id) || entry["title"] == "" || entry["use"] == "" {
			t.Fatalf("incomplete registry entry: %q", id)
		}
		p.Lessons[0].Activity = id
		send(t, s, "path", p, 200)
		if snapshot(t, s).Paths[0].Lessons[0].Activity != id {
			t.Fatal("lost activity", id)
		}
	}
	p.Lessons[0].Activity = ""
	send(t, s, "path", p, 200)
}

func TestPlannerOnlyAddsOneKnownActivity(t *testing.T) {
	s := testServer(t, t.TempDir())
	p := snapshot(t, s).Paths[0]
	p.Lessons[0].Activity = "europe"
	output := p
	output.Lessons = append([]lesson{}, p.Lessons...)
	output.Lessons[0].Activity = ""
	output.Lessons[0].Check = ""
	s.ask = func(_ context.Context, task string, _ []byte, _ bool) (string, error) {
		if !strings.Contains(task, activityGuide) || !strings.Contains(task, "Omit by default") {
			t.Fatal("planner must be told when to omit activities and how to select one")
		}
		data, err := json.Marshal(output)
		return string(data), err
	}
	input := planRequest{Path: p}
	output.Lessons[1].Activity = "not-a-widget"
	send(t, s, "plan", input, 422)
	output.Lessons[1].Activity = "world-atlas"
	output.Lessons[2].Activity = "projectile"
	send(t, s, "plan", input, 422)
	output.Lessons[2].Activity = ""
	var draft pathPlan
	if err := decode([]byte(send(t, s, "plan", input, 200)), &draft); err != nil {
		t.Fatal(err)
	}
	if draft.Lessons[0].Activity != "europe" || draft.Lessons[0].Check == "" || draft.Lessons[1].Activity != "world-atlas" {
		t.Fatal("lost an existing attachment, model answer or new activity")
	}
}
