package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

//go:embed starter
var starter embed.FS

var validID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,80}$`)

func newID() string { return strings.ToLower(rand.Text()[:12]) }

var separators = regexp.MustCompile(`[^a-z0-9]+`)

func fileID(title string) string {
	slug := separators.ReplaceAllString(strings.ToLower(title), "-")
	slug = strings.Trim(slug[:min(len(slug), 48)], "-")
	if slug == "" {
		return newID()
	}
	return slug + "-" + newID()[:8]
}

type note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	PDF   bool   `json:"pdf,omitempty"`
}

type record struct {
	Tutor       string       `json:"tutor"`
	Attempts    []attempt    `json:"attempts"`
	Interviews  []interview  `json:"interviews"`
	Discussions []discussion `json:"discussions,omitempty"`
}

type workspace struct {
	Name     string     `json:"name"`
	Paths    []pathPlan `json:"paths"`
	Tutors   []note     `json:"tutors"`
	Sources  []note     `json:"sources"`
	Record   record     `json:"record"`
	Revision string     `json:"revision"`
}

// Only a new default vault gets worked examples. Never replace a learner's own files.
func openVault(dir string, examples bool) (*os.Root, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	if err = initialize(root, examples); err != nil {
		root.Close()
		return nil, err
	}
	return root, nil
}

func initialize(root *os.Root, examples bool) error {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return err
	}
	for _, folder := range []string{"paths", "sources", "tutors"} {
		if err := root.MkdirAll(folder, 0700); err != nil {
			return err
		}
	}
	tutors, err := fs.Glob(root.FS(), "tutors/*.md")
	if err != nil {
		return err
	}
	if len(entries) != 0 && len(tutors) != 0 {
		return nil
	}
	return fs.WalkDir(starter, "starter", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		file := strings.TrimPrefix(name, "starter/")
		if (!examples || len(entries) != 0) && !strings.HasPrefix(file, "tutors/") {
			return nil
		}
		data, err := starter.ReadFile(name)
		if err != nil {
			return err
		}
		return replace(root, file, data)
	})
}

// Keep the temporary file on the same filesystem so rename is a single operation.
func replace(root *os.Root, name string, data []byte) error {
	tmp := path.Join(path.Dir(name), ".tmp-"+newID())
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return root.Rename(tmp, name)
}

func saveJSON(root *os.Root, name string, value any) error {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return replace(root, name, append(b, '\n'))
}

func decode(data []byte, target any) error {
	if !utf8.Valid(data) || bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return errors.New("expected a UTF-8 JSON object")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("unexpected trailing data")
	}
	return nil
}

func parseNote(id string, data []byte) note {
	body := strings.TrimSpace(string(data))
	title := id
	if strings.HasPrefix(body, "# ") {
		title, body, _ = strings.Cut(body[2:], "\n")
	}
	return note{ID: id, Title: strings.TrimSpace(title), Body: strings.TrimSpace(body)}
}

// Keep large reading material out of routine state loads. Read the full text only for study and tutor requests.
func sourceTitle(root *os.Root, name string, revision hash.Hash) ([]byte, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(revision, "%d:%d:", info.ModTime().UnixNano(), info.Size())
	return io.ReadAll(io.LimitReader(f, 4096))
}

func load(root *os.Root) (workspace, error) {
	w := workspace{Name: root.Name(), Tutors: []note{}, Sources: []note{}, Paths: []pathPlan{}}
	revision := sha256.New()
	for _, folder := range []string{"tutors", "sources", "paths"} {
		if err := w.readFolder(root, folder, revision); err != nil {
			return w, err
		}
	}
	data, err := root.ReadFile("lesson.json")
	if err == nil {
		revision.Write(data)
		if err := decode(data, &w.Record); err != nil {
			return w, fmt.Errorf("lesson.json: %w", err)
		}
		if err := w.validateRecord(); err != nil {
			return w, fmt.Errorf("lesson.json: %w", err)
		}
	} else if errors.Is(err, os.ErrNotExist) {
		w.Record = record{Attempts: []attempt{}, Interviews: []interview{}}
	} else {
		return w, err
	}
	if len(w.Tutors) == 0 {
		return w, errors.New("add a Markdown profile to tutors/")
	}
	if _, ok := findNote(w.Tutors, w.Record.Tutor); !ok {
		w.Record.Tutor = w.Tutors[0].ID
		if _, ok := findNote(w.Tutors, "sage"); ok {
			w.Record.Tutor = "sage"
		}
	}
	w.Revision = fmt.Sprintf("%x", revision.Sum(nil))
	return w, nil
}

func (w *workspace) readFolder(root *os.Root, folder string, revision hash.Hash) error {
	files, err := fs.ReadDir(root.FS(), folder)
	if err != nil {
		return err
	}
	ext := ".md"
	if folder == "paths" {
		ext = ".json"
	}
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ext)
		if file.IsDir() || !ok {
			continue
		}
		name := folder + "/" + file.Name()
		if !validID.MatchString(id) || !file.Type().IsRegular() {
			return fmt.Errorf("%s: use a regular file with letters, digits, underscores and hyphens", name)
		}
		var data []byte
		if folder == "sources" {
			data, err = sourceTitle(root, name, revision)
		} else {
			data, err = root.ReadFile(name)
		}
		if err != nil {
			return err
		}
		fmt.Fprint(revision, name)
		revision.Write(data)
		switch folder {
		case "paths":
			var plan pathPlan
			if err := decode(data, &plan); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			if plan.ID != id {
				return fmt.Errorf("%s: id must match filename", name)
			}
			if err := w.validate(&plan); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			w.Paths = append(w.Paths, plan)
		case "tutors":
			w.Tutors = append(w.Tutors, parseNote(id, data))
		case "sources":
			n := parseNote(id, data)
			n.Body = ""
			_, err := root.Stat("sources/" + id + ".pdf")
			n.PDF = err == nil
			w.Sources = append(w.Sources, n)
		}
	}
	return nil
}

func (w *workspace) validateRecord() error {
	if w.Record.Attempts == nil || w.Record.Interviews == nil {
		return errors.New("attempts and interviews must be lists")
	}
	for i, c := range w.Record.Interviews {
		if c.ID == "" || c.Subject == "" || len(c.Turns) == 0 {
			return fmt.Errorf("incomplete interview %d", i+1)
		}
	}
	lessons := make(map[string]*lesson)
	for _, p := range w.Paths {
		for i := range p.Lessons {
			lessons[p.ID+"/"+p.Lessons[i].ID] = &p.Lessons[i]
		}
	}
	for i, a := range w.Record.Attempts {
		l := lessons[a.Path+"/"+a.Lesson]
		if a.ID == "" || l == nil || !a.matches(l) {
			return fmt.Errorf("check attempt %d and its lesson %q", i+1, a.Lesson)
		}
	}
	for i, d := range w.Record.Discussions {
		if d.Question == "" || d.Reply == "" || lessons[d.Path+"/"+d.Lesson] == nil {
			return fmt.Errorf("check discussion %d and its lesson %q", i+1, d.Lesson)
		}
	}
	return nil
}

func findNote(notes []note, id string) (note, bool) {
	for _, n := range notes {
		if n.ID == id {
			return n, true
		}
	}
	return note{}, false
}

func writeNote(root *os.Root, folder string, n note) error {
	title, body := strings.TrimSpace(n.Title), strings.TrimSpace(n.Body)
	if !validID.MatchString(n.ID) || title == "" || strings.ContainsAny(title, "\r\n") || body == "" {
		return errors.New("enter a one-line title and some text")
	}
	return replace(root, folder+"/"+n.ID+".md", []byte("# "+title+"\n\n"+body+"\n"))
}
