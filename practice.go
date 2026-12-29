package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type attempt struct {
	ID       string     `json:"id"`
	Path     string     `json:"path"`
	Lesson   string     `json:"lesson"`
	Mode     string     `json:"mode"`
	Index    int        `json:"index"`
	Question string     `json:"question"`
	Answer   string     `json:"answer"`
	Feedback string     `json:"feedback"`
	Tutor    string     `json:"tutor"`
	Date     time.Time  `json:"date"`
	Rating   string     `json:"rating,omitempty"`
	Review   bool       `json:"review,omitempty"`
	Minutes  int        `json:"minutes,omitempty"`
	Due      *time.Time `json:"due,omitempty"`
}

type submission struct {
	Lesson string `json:"lesson"`
	Mode   string `json:"mode"`
	Index  int    `json:"index"`
	Answer string `json:"answer"`
	Choice *int   `json:"choice"`
	Rating string `json:"rating"`
	Review bool   `json:"review"`
}

func (a attempt) matches(l *lesson) bool {
	if a.Question == "" || a.Index < 0 {
		return false
	}
	switch a.Mode {
	case "teach":
		return a.Index == 0
	case "cards":
		return a.Index < len(l.Cards) && l.Cards[a.Index].Question == a.Question
	case "quiz":
		return a.Index < len(l.Quiz) && l.Quiz[a.Index].Question == a.Question
	}
	return false
}

func (s *session) latest(id, mode string, index int) *attempt {
	for i := len(s.Record.Attempts) - 1; i >= 0; i-- {
		a := &s.Record.Attempts[i]
		if a.Lesson == id && a.Mode == mode && a.Index == index {
			return a
		}
	}
	return nil
}

// Each exercise has its own interval. An incomplete attempt never advances it.
func (s *session) schedule(a *attempt, rating string) error {
	const day = 24 * 60
	previous := 0
	for i := len(s.Record.Attempts) - 1; i >= 0; i-- {
		old := s.Record.Attempts[i]
		if old.ID != a.ID && old.Lesson == a.Lesson && old.Mode == a.Mode && old.Index == a.Index && old.Due != nil {
			previous = old.Minutes
			break
		}
	}
	switch rating {
	case "again":
		a.Minutes = 10
	case "hard":
		a.Minutes = max(day, previous*5/4)
	case "good":
		a.Minutes = max(day, previous*2)
	case "easy":
		a.Minutes = max(day*4, previous*3)
	default:
		return errors.New("choose how well you remembered the answer")
	}
	a.Minutes = min(a.Minutes, 180*day)
	due := time.Now().UTC().Add(time.Duration(a.Minutes) * time.Minute)
	a.Rating, a.Due = rating, &due
	return nil
}

func (s *session) answer(in submission) (any, error) {
	p, l := s.lookup(in.Lesson)
	if l == nil || in.Index < 0 {
		return nil, errors.New("lesson or exercise not found")
	}
	a := attempt{ID: newID(), Path: p.ID, Lesson: l.ID, Mode: in.Mode, Index: in.Index, Review: in.Review,
		Tutor: s.Record.Tutor, Date: time.Now().UTC()}
	switch in.Mode {
	case "teach":
		if strings.TrimSpace(in.Answer) == "" || in.Index != 0 {
			return nil, errors.New("write your explanation before submitting")
		}
		a.Question, a.Answer = l.Question, in.Answer
		if old := s.latest(l.ID, "teach", 0); old != nil && in.Review {
			a.Question = old.Question
		}
		if old := s.latest(l.ID, "teach", 0); old != nil && old.Feedback == "" {
			if old.Answer != "" {
				return nil, errors.New("your answer is saved. Retry its pending feedback")
			}
			// A persisted follow-up already owns this slot.
			old.Answer, old.Date, old.Tutor = a.Answer, a.Date, a.Tutor
			return old.ID, s.saveRecord()
		}
	case "cards":
		if in.Index >= len(l.Cards) {
			return nil, errors.New("card not found")
		}
		card := l.Cards[in.Index]
		a.Question, a.Answer, a.Feedback = card.Question, in.Rating, card.Answer
		if err := s.schedule(&a, in.Rating); err != nil {
			return nil, err
		}
	case "quiz":
		if in.Index >= len(l.Quiz) || in.Choice == nil {
			return nil, errors.New("select an answer")
		}
		q := l.Quiz[in.Index]
		if *in.Choice < 0 || *in.Choice >= len(q.Choices) {
			return nil, errors.New("invalid answer")
		}
		a.Question, a.Answer = q.Question, q.Choices[*in.Choice]
		a.Feedback = q.Choices[*q.Correct] + "\n\n" + q.Explanation
		rating := "again"
		if *in.Choice == *q.Correct {
			rating = "good"
		}
		if err := s.schedule(&a, rating); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("unknown practice mode")
	}
	s.Record.Attempts = append(s.Record.Attempts, a)
	return a.ID, s.saveRecord()
}

func (s *session) selfCheck(req struct {
	ID     string `json:"id"`
	Rating string `json:"rating"`
}) (any, error) {
	for i := range s.Record.Attempts {
		a := &s.Record.Attempts[i]
		if a.ID != req.ID || a.Mode != "teach" || a.Answer == "" || a.Feedback != "" {
			continue
		}
		_, l := s.lookup(a.Lesson)
		// Follow-ups and reviews can ask a different question from the one with a worked answer.
		if l == nil || l.Question != a.Question || l.Check == "" {
			return nil, errors.New("no model answer for this question")
		}
		if err := s.schedule(a, req.Rating); err != nil {
			return nil, err
		}
		a.Feedback, a.Tutor = l.Check, ""
		return a.ID, s.saveRecord()
	}
	return nil, errors.New("choose a saved explanation that still needs feedback")
}

func (s *session) feedback(req idInput) (any, error) {
	for i := range s.Record.Attempts {
		a := &s.Record.Attempts[i]
		if a.ID != req.ID || a.Mode != "teach" || a.Answer == "" {
			continue
		}
		if a.Feedback != "" {
			return a.ID, nil
		}
		p, l := s.lookup(a.Lesson)
		if l == nil {
			return nil, errors.New("restore the lesson to retry feedback")
		}
		const task = `Give short feedback on this specific explanation. Identify one strength, the most important gap
or misconception, and one concrete improvement. Point to a specific passage in the reading or source by name.
Use only the supplied evidence; acknowledge missing context. Do not grade writing style.
Return only JSON: {"feedback":"Markdown, under 150 words","rating":"again|hard|good|easy"}.
Use again for a central misconception, hard for partial recall, good for accurate and easy for transfer.`
		var reply struct {
			Feedback string `json:"feedback"`
			Rating   string `json:"rating"`
		}
		if err := s.generate(p.instruction(task), practiceContext{*l, a}, p.Sources, &reply); err != nil {
			return nil, err
		}
		if strings.TrimSpace(reply.Feedback) == "" {
			return nil, errors.New("the tutor returned empty feedback. Try again")
		}
		if err := s.schedule(a, reply.Rating); err != nil {
			return nil, fmt.Errorf("invalid tutor rating: %w", err)
		}
		a.Feedback, a.Tutor = reply.Feedback, s.Record.Tutor
		return a.ID, s.saveRecord()
	}
	return nil, errors.New("answer not found")
}

type practiceContext struct {
	Lesson lesson   `json:"lesson"`
	Last   *attempt `json:"lastAttempt,omitempty"`
}

func (s *session) followUp(req idInput) (any, error) {
	p, l := s.lookup(req.ID)
	last := s.latest(req.ID, "teach", 0)
	if l == nil || last == nil || last.Feedback == "" {
		return nil, errors.New("finish the current question first")
	}
	const task = `Ask one new teach-back question grounded in the reading.
Explicitly refer to a specific statement or example from the last answer. Probe a gap from the feedback, or ask
the learner to apply their reasoning to a changed situation. No answer or preamble. Use Markdown.`
	q, err := s.prompt(p.instruction(task), practiceContext{*l, last}, p.Sources, false)
	if err != nil {
		return nil, err
	}
	if q == last.Question {
		return nil, errors.New("the tutor repeated the question. Try again")
	}
	a := attempt{ID: newID(), Path: p.ID, Lesson: l.ID, Mode: "teach", Question: q, Date: time.Now().UTC(), Tutor: s.Record.Tutor}
	s.Record.Attempts = append(s.Record.Attempts, a)
	return a.ID, s.saveRecord()
}

func (s *session) hint(req idInput) (any, error) {
	p, l := s.lookup(req.ID)
	if l == nil {
		return nil, errors.New("lesson not found")
	}
	return s.prompt(p.instruction("Give a brief hint. Point to a useful concept without giving the answer."),
		practiceContext{*l, s.latest(req.ID, "teach", 0)}, p.Sources, false)
}

// Questions a learner asks while reading are context, not evidence of recall.
type discussion struct {
	Path     string `json:"path"`
	Lesson   string `json:"lesson"`
	Tutor    string `json:"tutor"`
	Question string `json:"question"`
	Reply    string `json:"reply"`
}

func (s *session) discuss(req struct {
	ID       string `json:"id"`
	Question string `json:"question"`
}) (any, error) {
	p, l := s.lookup(req.ID)
	if l == nil || strings.TrimSpace(req.Question) == "" {
		return nil, errors.New("choose a lesson and ask a question")
	}
	var recent []discussion
	for _, d := range s.Record.Discussions {
		if d.Lesson == l.ID {
			recent = append(recent, d)
		}
	}
	const task = `Answer the learner's question about the current lesson. Ground the explanation in the reading
and refer to a section or page when available. Clearly label any extra background. Use prior knowledge for a
specific comparison if it helps. Prefer a short worked example. Use Markdown.`
	reply, err := s.prompt(p.instruction(task), map[string]any{
		"lesson": l, "question": req.Question, "conversation": recent[max(0, len(recent)-6):],
	}, p.Sources, false)
	if err != nil {
		return nil, err
	}
	s.Record.Discussions = append(s.Record.Discussions, discussion{p.ID, l.ID, s.Record.Tutor, req.Question, reply})
	return nil, s.saveRecord()
}
