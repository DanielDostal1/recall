package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Keep the catalog separate from starter files: browsing must never populate an existing vault.
//
//go:embed courses/*.json
var courses embed.FS

func course(id string) (pathPlan, error) {
	var p pathPlan
	if !validID.MatchString(id) {
		return p, errors.New("unknown course")
	}
	data, err := courses.ReadFile("courses/" + id + ".json")
	if err != nil {
		return p, errors.New("unknown course")
	}
	if err = decode(data, &p); err != nil {
		return p, err
	}
	if p.ID != id || !languageCode.MatchString(p.Language) {
		return p, fmt.Errorf("check the ID and language of course %s", id)
	}
	return p, (&workspace{}).validate(&p)
}

func catalog() ([]pathPlan, error) {
	files, err := courses.ReadDir("courses")
	if err != nil {
		return nil, err
	}
	plans := make([]pathPlan, 0, len(files))
	for _, file := range files {
		p, err := course(strings.TrimSuffix(file.Name(), ".json"))
		if err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, nil
}

type translation struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Offset   int    `json:"offset"`
}

// Include parenthesized parts of link destinations, e.g. a DOI ending in "(1998)3".
var protectedText = regexp.MustCompile("(?s)```.*?```|`[^`]+`|" + `\]\((?:[^\s()]|\([^\s()]*\))*\)|https?://[^\s)]+`)

func keepsReferences(before, after string) bool {
	return slices.Equal(protectedText.FindAllString(before, -1), protectedText.FindAllString(after, -1))
}

func validTranslation(src, l lesson) bool {
	if l.ID != src.ID || l.Activity != src.Activity || strings.TrimSpace(l.Check) == "" ||
		strings.TrimSpace(l.Question) == "" || strings.TrimSpace(l.Reading) == "" ||
		len(l.Cards) != len(src.Cards) || len(l.Quiz) != len(src.Quiz) || len(l.Tags) != len(src.Tags) ||
		!keepsReferences(src.Title, l.Title) || !keepsReferences(src.Objective, l.Objective) ||
		!keepsReferences(src.Reading, l.Reading) || !keepsReferences(src.Question, l.Question) || !keepsReferences(src.Check, l.Check) {
		return false
	}
	for i, card := range l.Cards {
		if !keepsReferences(src.Cards[i].Question, card.Question) || !keepsReferences(src.Cards[i].Answer, card.Answer) {
			return false
		}
	}
	for i, q := range l.Quiz {
		orig := src.Quiz[i]
		if q.Correct == nil || *q.Correct != *orig.Correct || len(q.Choices) != len(orig.Choices) ||
			!keepsReferences(orig.Question, q.Question) || !keepsReferences(orig.Explanation, q.Explanation) {
			return false
		}
		for j, choice := range q.Choices {
			if !keepsReferences(orig.Choices[j], choice) {
				return false
			}
		}
	}
	return true
}

// Translate a few lessons at a time so long courses fit a tutor response. Only the learner saves the draft.
func (s *session) translate(req translation) (any, error) {
	original, err := course(req.ID)
	if err != nil {
		return nil, err
	}
	if !languageCode.MatchString(req.Language) || req.Language == original.Language {
		return nil, errLanguage
	}
	if req.Offset < 0 || req.Offset >= len(original.Lessons) {
		return nil, errors.New("unknown lesson")
	}
	original.Lessons = original.Lessons[req.Offset:min(req.Offset+3, len(original.Lessons))]
	const task = `Translate this course excerpt faithfully. Return only a JSON object with the same keys and structure.
Translate the title, goal, tags and all lesson prose, including cards, quiz options and explanations. Write naturally.
Preserve every lesson ID, activity ID, Markdown link destination, inline code and fenced code block verbatim.
Keep the order, units, numerical values, names, citations and correct option indexes. Never add or remove exercises.`
	draft := pathPlan{Language: req.Language}
	// A catalog translation needs no personal material, tutor profile or practice history.
	input, err := json.Marshal(original)
	if err != nil {
		return nil, err
	}
	reply, err := s.ask(s.ctx, draft.instruction(task), input, false)
	if err != nil {
		return nil, err
	}
	if err := decodeReply(reply, &draft); err != nil {
		return nil, err
	}
	draft.ID, draft.Language, draft.Sources = original.ID, req.Language, []string{}
	if len(draft.Lessons) != len(original.Lessons) || !keepsReferences(original.Title, draft.Title) ||
		!keepsReferences(original.Goal, draft.Goal) {
		return nil, errors.New("the translation changed the course structure or references. Retry this batch")
	}
	for i := range draft.Lessons {
		l, src := &draft.Lessons[i], original.Lessons[i]
		if !validTranslation(src, *l) {
			return nil, fmt.Errorf("the translation changed the structure, code, references or key of %q. Retry this batch", src.Title)
		}
		// Different language editions have independent practice histories.
		l.ID += "-" + req.Language
	}
	if err := (&workspace{}).validate(&draft); err != nil {
		return nil, err
	}
	draft.ID = ""
	return draft, nil
}
