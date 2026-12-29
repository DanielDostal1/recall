package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCourseLibrary(t *testing.T) {
	s := testServer(t, t.TempDir())
	before := snapshot(t, s)
	res := httptest.NewRecorder()
	s.routes().ServeHTTP(res, httptest.NewRequest("GET", "/api/courses", nil))
	var plans []pathPlan
	if err := decode(res.Body.Bytes(), &plans); err != nil || len(plans) == 0 {
		t.Fatal("cannot read catalog", err, res.Code)
	}
	if snapshot(t, s).Revision != before.Revision {
		t.Fatal("preview changed the vault")
	}
	used := map[string]string{}
	for _, p := range plans {
		if len(p.Sources) != 0 {
			t.Errorf("%s must work in an empty vault", p.ID)
		}
		for _, l := range p.Lessons {
			if used[l.ID] != "" || !strings.HasPrefix(l.ID, p.ID+"-") {
				t.Errorf("check lesson ID %s in %s and %s", l.ID, used[l.ID], p.ID)
			}
			used[l.ID] = p.ID
			if !strings.Contains(l.Reading, "](https://") || l.Check == "" || len(l.Tags) < 2 ||
				len(l.Cards) < 3 || len(l.Quiz) < 2 {
				t.Errorf("incomplete course lesson: %s", l.ID)
			}
		}
		if err := before.validate(&p); err != nil {
			t.Fatal(err)
		}
	}
	p := plans[0]
	p.ID = ""
	id := send(t, s, "path", p, 200)
	send(t, s, "answer", submission{Lesson: p.Lessons[0].ID, Mode: "cards", Rating: "good"}, 200)
	saved := snapshot(t, s)
	send(t, s, "path", p, 422)
	if saved.Record.Attempts[0].Path != id || snapshot(t, s).Revision != saved.Revision {
		t.Fatal("a second copy changed an active course")
	}
}

func TestTranslationIsAnIsolatedDraft(t *testing.T) {
	s := testServer(t, t.TempDir())
	send(t, s, "answer", submission{Lesson: "go-slices", Mode: "teach", Answer: "private answer"}, 200)
	before := snapshot(t, s)
	req := translation{ID: "../physics", Language: "sk"}
	send(t, s, "translate", req, 422)
	req.ID, req.Offset = "physics", -1
	send(t, s, "translate", req, 422)
	req.Offset, req.Language = 0, "sk with other tasks"
	send(t, s, "translate", req, 422)
	req.Language = "sk"
	var change func(*pathPlan)
	s.ask = func(_ context.Context, task string, input []byte, web bool) (string, error) {
		var draft pathPlan
		if web || !strings.Contains(task, "BCP 47): sk.") || strings.Contains(string(input), "private answer") ||
			decode(input, &draft) != nil || draft.ID != req.ID {
			t.Fatal("translation should receive only the course excerpt and target language")
		}
		draft.Title = "Predpovedanie pohybu"
		change(&draft)
		b, err := json.Marshal(draft)
		return string(b), err
	}
	for _, change = range []func(*pathPlan){
		func(p *pathPlan) { p.Lessons = nil },
		func(p *pathPlan) { p.Lessons[0].Quiz[0].Correct = nil },
		func(p *pathPlan) { (*p.Lessons[0].Quiz[0].Correct)++ },
		func(p *pathPlan) { p.Lessons[0].Cards = nil },
		func(p *pathPlan) { p.Lessons[0].Reading += " [bad](https://example.org)" },
		func(p *pathPlan) { p.Lessons[0].Check += " [bad](/api/state)" },
		func(p *pathPlan) { p.Lessons[0].Cards[0].Answer += " `new code`" },
		func(p *pathPlan) { p.Lessons[0].Quiz[0].Choices[0] += " http://example.org" },
		func(p *pathPlan) { p.Lessons[0].Quiz[0].Explanation += "\n```go\nnewCode()\n```" },
		func(p *pathPlan) { p.Lessons[0].Tags = nil },
		func(p *pathPlan) { p.Lessons[0].Activity = "europe" },
	} {
		send(t, s, "translate", req, 422)
	}
	change = func(*pathPlan) {}
	var translated pathPlan
	original, err := course(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	for req.Offset < len(original.Lessons) {
		var batch pathPlan
		if err := decode([]byte(send(t, s, "translate", req, 200)), &batch); err != nil {
			t.Fatal(err)
		}
		if batch.ID != "" || batch.Language != "sk" || len(batch.Lessons) == 0 ||
			batch.Lessons[0].ID != original.Lessons[req.Offset].ID+"-sk" {
			t.Fatal("invalid draft")
		}
		if req.Offset == 0 {
			translated = batch
		} else {
			translated.Lessons = append(translated.Lessons, batch.Lessons...)
		}
		req.Offset += len(batch.Lessons)
	}
	if snapshot(t, s).Revision != before.Revision {
		t.Fatal("translation wrote to the vault")
	}
	original.ID = ""
	send(t, s, "path", original, 200)
	send(t, s, "path", translated, 200)
}

func TestTranslationPreservesLinkTargets(t *testing.T) {
	const src = "See [article](https://example.org/(1998)3)."
	if !keepsReferences(src, "Viz [článek](https://example.org/(1998)3)!") ||
		keepsReferences(src, "Viz [článek](https://example.org/(1998)4).") {
		t.Fatal("translation may change labels and punctuation, but must keep destinations intact")
	}
}

func TestGeneratedQuizRequiresAnExplicitAnswerKey(t *testing.T) {
	s := testServer(t, t.TempDir())
	before := snapshot(t, s)
	var key string
	s.ask = func(context.Context, string, []byte, bool) (string, error) {
		return `{"cards":[{"question":"Q","answer":"A"}],"quiz":[{"question":"Q",` +
			key + `"choices":["A","B"],"explanation":"A is right."}]}`, nil
	}
	l := idInput{before.Paths[0].Lessons[0].ID}
	for _, key = range []string{"", `"correct":null,`, `"correct":-1,`, `"correct":2,`} {
		send(t, s, "exercises", l, 422)
	}
	if snapshot(t, s).Revision != before.Revision {
		t.Fatal("an incomplete answer key changed the path")
	}
	key = `"correct":0,`
	send(t, s, "exercises", l, 200)
}
