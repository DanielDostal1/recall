package main

import (
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

//go:embed web/src/activities/registry.json
var activityGuide string

var activities map[string]struct {
	Title string `json:"title"`
	Use   string `json:"use"`
}

func init() {
	if err := decode([]byte(activityGuide), &activities); err != nil {
		panic(err)
	}
}

type pathPlan struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Goal     string   `json:"goal"`
	Language string   `json:"language,omitempty"`
	Sources  []string `json:"sources"`
	Lessons  []lesson `json:"lessons"`
}

var languageCode = regexp.MustCompile(`^[a-z]{2,3}(-[A-Z]{2})?$`)
var errLanguage = errors.New("choose a course language or use a language code such as cs, sk or pt-BR")

func (p *pathPlan) instruction(task string) string {
	if p.Language == "" {
		return task
	}
	return task + "\nCourse language (BCP 47): " + p.Language +
		". Write all learner-facing content in this language, regardless of the source or prompt language. Keep code, URLs, IDs and JSON keys unchanged."
}

type lesson struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Objective string     `json:"objective"`
	Reading   string     `json:"reading"`
	Question  string     `json:"question"`
	Check     string     `json:"check,omitempty"`
	Activity  string     `json:"activity,omitempty"`
	Tags      []string   `json:"tags"`
	Cards     []card     `json:"cards,omitempty"`
	Quiz      []quizItem `json:"quiz,omitempty"`
}

type card struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type quizItem struct {
	Question    string   `json:"question"`
	Choices     []string `json:"choices"`
	Correct     *int     `json:"correct"`
	Explanation string   `json:"explanation"`
}

func (w *workspace) lookup(id string) (*pathPlan, *lesson) {
	for i := range w.Paths {
		p := &w.Paths[i]
		for j := range p.Lessons {
			if p.Lessons[j].ID == id {
				return p, &p.Lessons[j]
			}
		}
	}
	return nil, nil
}

func (w *workspace) validate(p *pathPlan) error {
	if p.Language != "" && !languageCode.MatchString(p.Language) {
		return errLanguage
	}
	if !validID.MatchString(p.ID) || strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Goal) == "" || len(p.Lessons) == 0 {
		return errors.New("a path needs a title, goal and at least one lesson")
	}
	if p.Sources == nil {
		p.Sources = []string{}
	}
	for _, id := range p.Sources {
		if _, ok := findNote(w.Sources, id); !ok {
			return fmt.Errorf("missing source %q", id)
		}
	}
	seen := map[string]bool{}
	for i := range p.Lessons {
		l := &p.Lessons[i]
		owner, _ := w.lookup(l.ID)
		if !validID.MatchString(l.ID) || seen[l.ID] || (owner != nil && owner.ID != p.ID) {
			return fmt.Errorf("lesson %d needs a unique id", i+1)
		}
		seen[l.ID] = true
		if strings.TrimSpace(l.Title) == "" || strings.TrimSpace(l.Objective) == "" {
			return fmt.Errorf("lesson %d needs a title and an objective", i+1)
		}
		if l.Tags == nil {
			l.Tags = []string{}
		}
		l.Check = strings.TrimSpace(l.Check)
		if _, ok := activities[l.Activity]; l.Activity != "" && !ok {
			return fmt.Errorf("unknown activity in %s: choose an activity from the list or leave it blank", l.Title)
		}
		if strings.TrimSpace(l.Question) == "" {
			if l.Check != "" {
				return fmt.Errorf("supply the teach-back question for the model answer in %s", l.Title)
			}
			primary, _, _ := strings.Cut(p.Language, "-")
			switch primary {
			case "cs":
				l.Question = "Vysvětli vlastními slovy téma **" + l.Title + "**. Uveď konkrétní příklad."
			case "sk":
				l.Question = "Vysvetli vlastnými slovami tému **" + l.Title + "**. Uveď konkrétny príklad."
			default:
				l.Question = "Explain **" + l.Title + "** in your own words. Use an example to show how it works."
			}
		}
		for _, c := range l.Cards {
			if strings.TrimSpace(c.Question) == "" || strings.TrimSpace(c.Answer) == "" {
				return fmt.Errorf("incomplete flashcard in %s", l.Title)
			}
		}
		for _, q := range l.Quiz {
			if strings.TrimSpace(q.Question) == "" || len(q.Choices) < 2 || strings.TrimSpace(q.Explanation) == "" {
				return fmt.Errorf("incomplete quiz question in %s", l.Title)
			}
			if q.Correct == nil || *q.Correct < 0 || *q.Correct >= len(q.Choices) {
				return fmt.Errorf("quiz question in %s needs a correct answer index starting at zero", l.Title)
			}
			choices := map[string]bool{}
			for _, text := range q.Choices {
				text = strings.TrimSpace(text)
				if text == "" || choices[text] {
					return fmt.Errorf("quiz choices must be distinct in %s", l.Title)
				}
				choices[text] = true
			}
		}
	}
	return nil
}

func (s *session) savePath(p pathPlan) (any, error) {
	if p.ID == "" {
		p.ID = fileID(p.Title)
	} else if !slices.ContainsFunc(s.Paths, func(old pathPlan) bool { return old.ID == p.ID }) {
		return nil, errors.New("path not found")
	}
	for i := range p.Lessons {
		l := &p.Lessons[i]
		if l.ID == "" {
			l.ID = newID()
		}
	}
	if err := s.validate(&p); err != nil {
		return nil, err
	}
	for _, a := range s.Record.Attempts {
		if a.Path != p.ID {
			continue
		}
		index := slices.IndexFunc(p.Lessons, func(l lesson) bool { return l.ID == a.Lesson })
		if index < 0 {
			return nil, errors.New("keep lessons with practice history so you can review them later")
		}
		if !a.matches(&p.Lessons[index]) {
			return nil, errors.New("keep previously practiced exercises in their original order")
		}
	}
	for _, d := range s.Record.Discussions {
		if d.Path == p.ID && !slices.ContainsFunc(p.Lessons, func(l lesson) bool { return l.ID == d.Lesson }) {
			return nil, errors.New("keep lessons with saved discussions")
		}
	}
	return p.ID, saveJSON(s.root, "paths/"+p.ID+".json", p)
}

type planRequest struct {
	Path         pathPlan `json:"path"`
	Instructions string   `json:"instructions"`
}

func (s *session) plan(req planRequest) (any, error) {
	p := req.Path
	if p.Language != "" && !languageCode.MatchString(p.Language) {
		return nil, errLanguage
	}
	if strings.TrimSpace(p.Goal+p.Title+req.Instructions) == "" && len(p.Sources) == 0 {
		return nil, errors.New("describe a topic or select a source first")
	}
	task := `Draft or revise the learning path. Apply the learner's requested changes.
Use their sources and prior knowledge. Give 3-6 ordered lessons unless requested otherwise.
Retain IDs for existing lessons, including every practiced lesson. Use "" for new IDs.
Return only JSON: {"title":"...","goal":"...","lessons":[{"id":"","title":"...","objective":"one measurable goal",
"reading":"a concise self-contained mini lesson with a concrete example and source title and page/section when supplied, Markdown",
"question":"a specific teach-back challenge without the solution, Markdown",
"check":"a short worked answer to that exact question, for self-assessment","tags":["key concept","related concept"]}]}.
Teach through a worked example, then ask for reasoning in a fresh case. Give all the information needed to solve it.
Keep the reading substantial enough to learn from. Never invent citations or unsupported claims.
Optional lesson field "activity": a single exact ID from the registry below. Omit by default.
Only attach one when predicting, tracing or locating something in that specific model directly teaches the objective.
No decoration, generic subject matches, scripts, URLs or options. Add at most one new attachment per draft.
Retain an existing attachment if it still fits. Give an observation to predict and explain; keep the reading and
questions solvable without opening the activity. Activity use is not recorded. Registry:
` + activityGuide
	var draft pathPlan
	if err := s.generate(p.instruction(task), req, p.Sources, &draft); err != nil {
		return nil, err
	}
	draft.ID, draft.Sources, draft.Language = p.ID, p.Sources, p.Language
	if len(draft.Lessons) == 0 {
		return nil, errors.New("the tutor returned no lessons. Try refining the goal")
	}
	added := 0
	for i := range draft.Lessons {
		l := &draft.Lessons[i]
		l.Cards, l.Quiz = nil, nil
		if l.Tags == nil {
			l.Tags = []string{}
		}
		old := slices.IndexFunc(p.Lessons, func(o lesson) bool { return l.ID != "" && o.ID == l.ID })
		if old < 0 {
			l.ID = ""
		} else {
			l.Cards, l.Quiz = p.Lessons[old].Cards, p.Lessons[old].Quiz
			if l.Question == p.Lessons[old].Question && l.Check == "" {
				l.Check = p.Lessons[old].Check
			}
			if l.Objective == p.Lessons[old].Objective && l.Activity == "" {
				l.Activity = p.Lessons[old].Activity
			}
		}
		if _, ok := activities[l.Activity]; l.Activity != "" && !ok {
			return nil, errors.New("the tutor suggested an unknown activity. Try revising the draft")
		}
		if l.Activity != "" && (old < 0 || p.Lessons[old].Activity != l.Activity) {
			added++
			if added > 1 {
				return nil, errors.New("the tutor added several activities. Ask for just the most useful one")
			}
		}
	}
	return draft, nil
}

func (s *session) exercises(req idInput) (any, error) {
	p, l := s.lookup(req.ID)
	if l == nil {
		return nil, errors.New("lesson not found")
	}
	const task = `Create 5 focused flashcards and 3 multiple choice questions that test different aspects of this lesson.
Include application in a new situation. Use the reading and supplied sources, give a short explanation of the reasoning.
Return only JSON: {"cards":[{"question":"...","answer":"..."}],
"quiz":[{"question":"...","choices":["...","...","...","..."],"correct":0,"explanation":"..."}]}.
correct is the zero-based index of the right answer. Vary it.`
	var result struct {
		Cards []card     `json:"cards"`
		Quiz  []quizItem `json:"quiz"`
	}
	if err := s.generate(p.instruction(task), l, p.Sources, &result); err != nil {
		return nil, err
	}
	if len(result.Cards) == 0 || len(result.Quiz) == 0 {
		return nil, errors.New("the exercise set was incomplete. Try again")
	}
	l.Cards = append(l.Cards, result.Cards...)
	l.Quiz = append(l.Quiz, result.Quiz...)
	return s.savePath(*p)
}
