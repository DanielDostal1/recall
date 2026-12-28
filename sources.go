package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html"
)

func (s *server) readSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID.MatchString(id) {
		http.NotFound(w, r)
		return
	}
	b, err := s.root.ReadFile("sources/" + id + ".md")
	respond(w, parseNote(id, b), err)
}

func (s *server) pdf(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID.MatchString(id) {
		http.NotFound(w, r)
		return
	}
	f, err := s.root.Open("sources/" + id + ".pdf")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/pdf")
	http.ServeContent(w, r, id+".pdf", time.Time{}, f)
}

type sourceRequest struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	PDF   []byte `json:"pdf"`
}

func (s *session) saveSource(in sourceRequest) (any, error) {
	n := note{ID: in.ID, Title: strings.TrimSpace(in.Title), Body: in.Body}
	if _, ok := findNote(s.Sources, n.ID); n.ID != "" && (!ok || in.PDF != nil || in.URL != "") {
		return nil, errors.New("only the title and text of an existing source can be edited")
	}
	if in.URL != "" {
		body, title, err := fetch(s.ctx, in.URL)
		if err != nil {
			return nil, err
		}
		if n.Title == "" {
			n.Title = title
		}
		if bytes.HasPrefix(body, []byte("%PDF-")) {
			in.PDF = body
		} else {
			n.Body = string(body)
		}
	}
	if in.PDF != nil {
		if !bytes.HasPrefix(in.PDF, []byte("%PDF-")) {
			return nil, errors.New("choose a valid PDF")
		}
		text, err := pdfText(s.ctx, in.PDF)
		if err != nil {
			return nil, err
		}
		n.Body = text
	}
	if !utf8.ValidString(n.Body) || strings.ContainsRune(n.Body, 0) || strings.TrimSpace(n.Body) == "" {
		return nil, errors.New("use a text-based PDF or UTF-8 notes with readable text")
	}
	if in.URL != "" {
		n.Body = "Source: <" + in.URL + ">\n\n" + n.Body
	}
	if n.ID == "" {
		n.ID = fileID(n.Title)
	}
	if in.PDF != nil {
		if err := replace(s.root, "sources/"+n.ID+".pdf", in.PDF); err != nil {
			return nil, err
		}
	}
	if err := writeNote(s.root, "sources", n); err != nil {
		if in.PDF != nil {
			s.root.Remove("sources/" + n.ID + ".pdf")
		}
		return nil, err
	}
	return n.ID, nil
}

func pdfText(ctx context.Context, data []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pdftotext", "-enc", "UTF-8", "-", "-")
	cmd.Stdin = bytes.NewReader(data)
	b, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("install Poppler's pdftotext to read PDFs")
	}
	if err != nil {
		return "", errors.New("could not read this PDF. Check that it opens without a password")
	}
	var out strings.Builder
	for i, text := range strings.Split(string(b), "\f") {
		if t := strings.TrimSpace(text); t != "" {
			fmt.Fprintf(&out, "## Page %d\n\n%s\n\n", i+1, t)
		}
	}
	return out.String(), nil
}

func checkURL(u *url.URL) error {
	if (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil ||
		(u.Port() != "" && u.Port() != "80" && u.Port() != "443") {
		return errors.New("use a public HTTP or HTTPS link")
	}
	return nil
}

// Inspect the address actually dialed, including after DNS resolution and redirects.
func publicDial(network, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	ip := ap.Addr().Unmap()
	if err != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() ||
		netip.MustParsePrefix("100.64.0.0/10").Contains(ip) || netip.MustParsePrefix("0.0.0.0/8").Contains(ip) ||
		netip.MustParsePrefix("64:ff9b::/96").Contains(ip) {
		return errors.New("local and private addresses cannot be imported")
	}
	return nil
}

func fetch(ctx context.Context, link string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", link, nil)
	if err != nil || checkURL(req.URL) != nil {
		return nil, "", errors.New("use a public HTTP or HTTPS link")
	}
	dialer := &net.Dialer{Control: publicDial}
	client := &http.Client{Timeout: 20 * time.Second,
		Transport: &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true},
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 5 {
				return errors.New("too many redirects")
			}
			return checkURL(r.URL)
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("could not fetch page: %s", resp.Status)
	}
	const limit = 16 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(b) > limit {
		return nil, "", errors.New("could not read page (16 MB maximum)")
	}
	title := req.URL.Hostname()
	if strings.Contains(resp.Header.Get("Content-Type"), "html") {
		text, heading, err := pageText(b)
		if heading != "" {
			title = heading
		}
		return []byte(text), title, err
	}
	return b, title, nil
}

func pageText(b []byte) (string, string, error) {
	doc, err := html.Parse(bytes.NewReader(b))
	if err != nil {
		return "", "", err
	}
	root, title := doc, ""
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "title" && n.FirstChild != nil {
			title = strings.Join(strings.Fields(n.FirstChild.Data), " ")
		}
		if n.Data == "main" || n.Data == "article" {
			root = n
			break
		}
	}
	var text strings.Builder
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
			return
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "head", "noscript", "style", "nav", "footer", "svg", "form", "aside":
				return
			case "h1", "h2", "h3", "h4":
				text.WriteString("\n\n## ")
			case "pre":
				text.WriteString("\n\n```\n")
			case "p", "div", "li", "br", "tr":
				text.WriteString("\n\n")
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
		if n.Type == html.ElementNode && n.Data == "pre" {
			text.WriteString("\n```\n\n")
		}
	}
	visit(root)
	var lines []string
	for _, line := range strings.Split(text.String(), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line != "" || (len(lines) > 0 && lines[len(lines)-1] != "") {
			lines = append(lines, line)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n")), title, nil
}

type link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func (s *session) search(req struct {
	Query string `json:"query"`
}) (any, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("describe the material you need")
	}
	const task = `Use web search to find 3 reliable, publicly readable primary learning resources for this topic.
Only include actual URLs you checked. Respond only with a JSON array of {"title":"...","url":"https://..."} objects.`
	reply, err := s.prompt(task, req.Query, nil, true)
	if err != nil {
		return nil, err
	}
	var links []link
	if err := json.Unmarshal([]byte(reply), &links); err != nil || len(links) == 0 {
		return nil, errors.New("no usable results. Try a more specific topic")
	}
	for _, l := range links {
		u, err := url.Parse(l.URL)
		if err != nil || checkURL(u) != nil {
			return nil, errors.New("a source had an invalid link. Try again")
		}
	}
	return links, nil
}
