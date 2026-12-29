package main

import (
	"errors"
	"strings"
)

type interview struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Turns   []turn `json:"turns"`
}

type turn struct {
	Question    string `json:"question"`
	Answer      string `json:"answer"`
	Reported    string `json:"reported"`
	Evidence    string `json:"evidence"`
	Gap         string `json:"gap"`
	Explanation string `json:"explanation"`
}

// Give the tutor a compact index across paths as well as examples of recent reasoning.
func (s *session) background() string {
	var out strings.Builder
	for _, chat := range s.Record.Interviews {
		out.WriteString("\nFamiliar subject (self-report): " + chat.Subject)
		for _, t := range chat.Turns {
			if t.Answer != "" {
				out.WriteString("\nReported: " + t.Reported + "; observed: " + t.Evidence + "; open question: " + t.Gap)
			}
		}
	}
	seen := map[string]bool{}
	for i := len(s.Record.Attempts) - 1; i >= 0; i-- {
		a := s.Record.Attempts[i]
		if a.Answer == "" || seen[a.Lesson] {
			continue
		}
		_, l := s.lookup(a.Lesson)
		if l == nil {
			continue
		}
		seen[a.Lesson] = true
		out.WriteString("\nStudied: " + l.Title + " (" + strings.Join(l.Tags, ", ") + ")")
		if len(seen) <= 8 {
			out.WriteString("; " + a.Mode + " response: " + excerpt(a.Answer, 400))
			if a.Mode == "teach" && a.Tutor == "" {
				out.WriteString("; self-rating: " + a.Rating)
			} else {
				out.WriteString("; feedback: " + excerpt(a.Feedback, 400))
			}
		}
	}
	return excerpt(out.String(), 16000)
}

type interviewRequest struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Answer  string `json:"answer"`
}

func (s *session) chat(id string) *interview {
	for i := range s.Record.Interviews {
		if s.Record.Interviews[i].ID == id {
			return &s.Record.Interviews[i]
		}
	}
	return nil
}

func (s *session) nearby(req idInput) (any, error) {
	var topic string
	p, l := s.lookup(req.ID)
	if l != nil {
		topic = l.Title + ": " + l.Objective
	} else if c := s.chat(req.ID); c != nil {
		topic = c.Subject
	} else {
		return nil, errors.New("select an idea on the map")
	}
	var existing []string
	for _, p := range s.Paths {
		for _, l := range p.Lessons {
			existing = append(existing, l.Title)
		}
	}
	const task = `Suggest two related ideas outside the current paths that build on this topic or clarify
a recorded gap. Do not assume missing records mean the learner lacks knowledge.
Return only JSON: [{"title":"short concept name","goal":"a concrete learning goal","reason":"how the two ideas connect"}].`
	var result []struct {
		Title  string `json:"title"`
		Goal   string `json:"goal"`
		Reason string `json:"reason"`
	}
	prompt := task
	if p != nil {
		prompt = p.instruction(task)
	}
	if err := s.generate(prompt, map[string]any{"topic": topic, "existingLessons": existing}, nil, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, errors.New("the tutor found no nearby topics. Try another idea")
	}
	for _, idea := range result {
		if strings.TrimSpace(idea.Title) == "" || strings.TrimSpace(idea.Goal) == "" || strings.TrimSpace(idea.Reason) == "" {
			return nil, errors.New("the tutor returned an incomplete topic. Try again")
		}
	}
	return result, nil
}

func (s *session) interview(req interviewRequest) (any, error) {
	if req.ID == "" {
		subject := strings.TrimSpace(req.Subject)
		if subject == "" {
			return nil, errors.New("name a familiar subject")
		}
		q, err := s.prompt("Start a prior-knowledge interview. Ask one short, concrete question about the learner's experience with this subject. No preamble.", subject, nil, false)
		if err != nil {
			return nil, err
		}
		c := interview{ID: newID(), Subject: subject, Turns: []turn{{Question: q}}}
		s.Record.Interviews = append(s.Record.Interviews, c)
		return c.ID, s.saveRecord()
	}
	c := s.chat(req.ID)
	if c == nil || len(c.Turns) == 0 {
		return nil, errors.New("interview not found")
	}
	last := &c.Turns[len(c.Turns)-1]
	if req.Answer != "" {
		if strings.TrimSpace(req.Answer) == "" || last.Answer != "" {
			return nil, errors.New("answer the open question")
		}
		last.Answer = req.Answer
		return c.ID, s.saveRecord()
	}
	if last.Answer == "" {
		return nil, errors.New("write an answer first")
	}
	const task = `Consider the most recent response in this prior-knowledge interview.
Return only JSON: {"reported":"experience the learner claims","evidence":"specific understanding shown",
"gap":"one specific misconception or gap, only if evident","question":"one concise follow-up based on the response"}.
Use empty strings if there is no evidence for a field. Do not infer a gap from an omission. No explanation yet.`
	var result turn
	if err := s.generate(task, c, nil, &result); err != nil {
		return nil, err
	}
	if strings.TrimSpace(result.Question) == "" {
		return nil, errors.New("the tutor returned no question. Try again")
	}
	last.Reported, last.Evidence, last.Gap = result.Reported, result.Evidence, result.Gap
	c.Turns = append(c.Turns, turn{Question: result.Question})
	return c.ID, s.saveRecord()
}

func (s *session) explain(req struct {
	ID    string `json:"id"`
	Index int    `json:"index"`
}) (any, error) {
	c := s.chat(req.ID)
	if c == nil || req.Index < 0 || req.Index >= len(c.Turns) || c.Turns[req.Index].Gap == "" {
		return nil, errors.New("gap not found")
	}
	t := &c.Turns[req.Index]
	reply, err := s.prompt("Explain this gap briefly using a familiar example. Address the misconception in the learner's answer.", t, nil, false)
	if err != nil {
		return nil, err
	}
	t.Explanation = reply
	return nil, s.saveRecord()
}
