package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const version = "1.0.2"
const defaultInterval = 300

const codexSite = "https://codex-resets.com/"
const claudeSite = "https://claude-resets.com/?lang=en"
const codexAPI = "https://codex-resets.com/api/v1/resets"
const claudeAPI = "https://claude-resets.com/api/resets"
const openaiRSS = "https://openai.com/news/rss.xml"
const anthropicRSS = "https://raw.githubusercontent.com/alan-turing-institute/ai-rss-feeds/refs/heads/main/feeds/anthropic-news.xml"

var client = &http.Client{Timeout: 22 * time.Second}

type Config struct {
	Interval                                             int
	Desktop, Push, News, Regular, Banked, Other, Startup bool
	Server, Topic                                        string
}

func defaults() Config {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return Config{Interval: defaultInterval, Desktop: true, News: true, Regular: true, Banked: true, Other: true, Server: "https://ntfy.sh", Topic: "resetwatch-" + hex.EncodeToString(b)}
}

type Event struct {
	ID, Feed, Provider, Kind, Text, Scope, URL string
	Date, Expiry                               time.Time
}
type State struct {
	Events      map[string]Event
	Seen        map[string]string
	Initialized map[string]bool
	Last        map[string]time.Time
	Schedule    string
}

func newState() State {
	return State{map[string]Event{}, map[string]string{}, map[string]bool{}, map[string]time.Time{}, ""}
}
func dataDir() string {
	p := os.Getenv("LOCALAPPDATA")
	if p == "" {
		p, _ = os.UserConfigDir()
	}
	return filepath.Join(p, "ResetWatch")
}
func load(name string, v any) {
	b, e := os.ReadFile(filepath.Join(dataDir(), name))
	if e == nil {
		_ = json.Unmarshal(b, v)
	}
}
func save(name string, v any) error {
	p := dataDir()
	if e := os.MkdirAll(p, 0700); e != nil {
		return e
	}
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	tmp := filepath.Join(p, name+".tmp")
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, filepath.Join(p, name))
}
func get(u string) ([]byte, error) {
	r, e := http.NewRequest("GET", u, nil)
	if e != nil {
		return nil, e
	}
	r.Header.Set("User-Agent", "ResetWatch/"+version+" (public reset monitoring)")
	r.Header.Set("Accept", "application/json, application/rss+xml, text/html, */*")
	resp, e := client.Do(r)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
func validURL(s string) bool {
	u, e := url.Parse(s)
	return e == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil
}
func date(s string) time.Time {
	for _, layout := range []string{time.RFC3339Nano, time.RFC1123Z, time.RFC1123, time.RFC822Z, "Mon, 2 Jan 2006 15:04:05 -0700", "2006-01-02"} {
		if t, e := time.Parse(layout, s); e == nil {
			return t
		}
	}
	return time.Time{}
}
func digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func (e Event) fingerprint() string {
	return digest(e.Kind + "\n" + e.Text + "\n" + e.Scope + "\n" + e.Expiry.String())
}
func (e Event) title() string { return e.Provider + " - " + e.Kind }
func (e Event) enabled(c Config) bool {
	switch e.Kind {
	case "Usage reset":
		return c.Regular
	case "Banked reset", "Banked expiry reminder":
		return c.Banked
	case "Company news":
		return c.News
	default:
		return c.Other
	}
}
func safeSource(s, fallback string) string {
	if validURL(s) {
		return s
	}
	return fallback
}
func parseCodex(b []byte) ([]Event, string, error) {
	var p struct {
		Data []struct {
			ID     string `json:"id"`
			Type   string `json:"reset_type"`
			Date   string `json:"announced_at"`
			Text   string `json:"text"`
			Source struct {
				URL string `json:"url"`
			} `json:"source"`
		} `json:"data"`
		Pagination struct {
			More   bool   `json:"has_more"`
			Cursor string `json:"next_cursor"`
		} `json:"pagination"`
	}
	if e := json.Unmarshal(b, &p); e != nil {
		return nil, "", e
	}
	if p.Data == nil {
		return nil, "", errors.New("missing data array")
	}
	out := []Event{}
	for _, r := range p.Data {
		if r.ID == "" || date(r.Date).IsZero() {
			continue
		}
		kind := "Announcement"
		switch strings.ToLower(r.Type) {
		case "regular", "reset":
			kind = "Usage reset"
		case "banked":
			kind = "Banked reset"
		}
		out = append(out, Event{ID: "codex:" + r.ID, Feed: "Codex", Provider: "Codex", Kind: kind, Text: r.Text, URL: safeSource(r.Source.URL, codexSite), Date: date(r.Date)})
	}
	if len(p.Data) > 0 && len(out) == 0 {
		return nil, "", errors.New("no valid Codex records")
	}
	if !p.Pagination.More {
		return out, "", nil
	}
	return out, p.Pagination.Cursor, nil
}
func fetchCodex(full bool) ([]Event, error) {
	var out []Event
	cursor := ""
	for i := 0; i < 10; i++ {
		u := codexAPI
		if cursor != "" {
			u += "?cursor=" + url.QueryEscape(cursor)
		}
		b, e := get(u)
		if e != nil {
			return nil, e
		}
		items, next, e := parseCodex(b)
		if e != nil {
			return nil, e
		}
		out = append(out, items...)
		if !full || next == "" || next == cursor {
			break
		}
		cursor = next
	}
	return out, nil
}
func parseClaude(b []byte) ([]Event, error) {
	var p struct {
		Providers map[string]struct {
			Events []struct{ ID, Date, Kind, ResetType, Scope, Note, URL, UsableUntil string }
		}
	}
	if e := json.Unmarshal(b, &p); e != nil {
		return nil, e
	}
	r, ok := p.Providers["claude"]
	if !ok || r.Events == nil {
		return nil, errors.New("missing Claude events")
	}
	out := []Event{}
	for _, x := range r.Events {
		if x.ID == "" || date(x.Date).IsZero() {
			continue
		}
		kind := "Announcement"
		if x.Kind == "reset" {
			kind = "Usage reset"
		}
		if x.ResetType == "banked" {
			kind = "Banked reset"
		}
		if x.Kind == "policy" {
			kind = "Limit change"
		}
		out = append(out, Event{ID: "claude:" + x.ID, Feed: "Claude", Provider: "Claude", Kind: kind, Text: x.Note, Scope: x.Scope, URL: safeSource(x.URL, claudeSite), Date: date(x.Date), Expiry: date(x.UsableUntil)})
	}
	if len(r.Events) > 0 && len(out) == 0 {
		return nil, errors.New("no valid Claude records")
	}
	return out, nil
}

var tags = regexp.MustCompile(`(?s)<[^>]*>`)
var ws = regexp.MustCompile(`\s+`)

func clean(s string) string {
	return strings.TrimSpace(ws.ReplaceAllString(html.UnescapeString(tags.ReplaceAllString(s, " ")), " "))
}

// The schedule is a public page banner. Ignore moving relative countdowns; use the original link and announcement instead.
var heading = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>(.*?)</h[1-6]>`)
var anyHeading = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>`)
var xLink = regexp.MustCompile(`(?i)https?://(?:www\.)?(?:x|twitter)\.com/[A-Za-z0-9_]+/status/[0-9]+`)
var absolute = regexp.MustCompile(`(?i)\b(?:By\s+)?(?:Mon|Tue|Wed|Thu|Fri|Sat|Sun),?\s+[A-Za-z]{3,9}\s+\d{1,2},?\s+\d{1,2}:\d{2}\s+(?:UTC|GMT|PST|PDT|PT)\b`)

func parseSchedule(b []byte) ([]Event, error) {
	s := string(b)
	if !strings.Contains(strings.ToLower(s), "codex reset") {
		return nil, errors.New("unexpected Codex page")
	}
	var m []int
	var label string
	for _, candidate := range heading.FindAllStringSubmatchIndex(s, -1) {
		text := clean(s[candidate[2]:candidate[3]])
		switch strings.ToLower(text) {
		case "reset scheduled", "reset watch", "reset incoming":
			m = candidate
			label = text
		}
		if m != nil {
			break
		}
	}
	if m == nil {
		return []Event{}, nil
	}
	section := s[m[1]:]
	if n := anyHeading.FindStringIndex(section); n != nil {
		section = section[:n[0]]
	}
	if len(section) > 15000 {
		section = section[:15000]
	}
	link := xLink.FindString(section)
	if link == "" {
		return nil, errors.New("schedule banner has no source link")
	}
	body := clean(section)
	if deadline := absolute.FindString(body); deadline != "" {
		body = label + " - " + deadline
	} else {
		body = label + " - see original announcement for timing."
	}
	return []Event{{ID: "schedule:" + link, Feed: "Schedule", Provider: "Codex", Kind: "Upcoming reset", Text: body, URL: link, Date: time.Now()}}, nil
}

// News is identified by its article URL, not the mutable RSS headline.
// Strip common tracking parameters and equivalent URL variants, while
// retaining query parameters that may actually identify different articles.
func newsID(feed, link string) string {
	u, err := url.Parse(link)
	if err != nil || !validURL(link) {
		return feed + ":" + digest(link)
	}
	u.Scheme = "https"
	u.Host = strings.ToLower(u.Host)
	if u.Host == "www.openai.com" || u.Host == "www.anthropic.com" {
		u.Host = strings.TrimPrefix(u.Host, "www.")
	}
	u.Fragment = ""
	u.RawFragment = ""
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = strings.TrimRight(u.RawPath, "/")
	q := u.Query()
	for key := range q {
		k := strings.ToLower(key)
		if strings.HasPrefix(k, "utm_") || k == "fbclid" || k == "gclid" || k == "msclkid" {
			q.Del(key)
		}
	}
	u.RawQuery = q.Encode()
	u.ForceQuery = false
	return feed + ":" + digest(u.String())
}

func parseRSS(b []byte, feed, provider string) ([]Event, error) {
	var p struct {
		Channel struct {
			Items []struct {
				Title   string `xml:"title"`
				Link    string `xml:"link"`
				GUID    string `xml:"guid"`
				PubDate string `xml:"pubDate"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if e := xml.Unmarshal(b, &p); e != nil {
		return nil, e
	}
	if p.Channel.Items == nil {
		return nil, errors.New("RSS has no items")
	}
	out := []Event{}
	for _, x := range p.Channel.Items {
		if !validURL(x.Link) || x.Title == "" || date(x.PubDate).IsZero() {
			continue
		}
		out = append(out, Event{ID: newsID(feed, x.Link), Feed: feed, Provider: provider, Kind: "Company news", Text: clean(x.Title), URL: x.Link, Date: date(x.PubDate)})
	}
	if len(out) == 0 {
		return nil, errors.New("no valid RSS items")
	}
	return out, nil
}

type FeedResult struct {
	Name   string
	Events []Event
	Err    error
}

func fetchAll(c Config, full bool) []FeedResult {
	jobs := map[string]func() ([]Event, error){"Codex": func() ([]Event, error) { return fetchCodex(full) }, "Claude": func() ([]Event, error) {
		b, e := get(claudeAPI)
		if e != nil {
			return nil, e
		}
		return parseClaude(b)
	}, "Schedule": func() ([]Event, error) {
		b, e := get(codexSite)
		if e != nil {
			return nil, e
		}
		return parseSchedule(b)
	}}
	if c.News {
		jobs["OpenAI news"] = func() ([]Event, error) {
			b, e := get(openaiRSS)
			if e != nil {
				return nil, e
			}
			return parseRSS(b, "OpenAI news", "OpenAI")
		}
		jobs["Anthropic news"] = func() ([]Event, error) {
			b, e := get(anthropicRSS)
			if e != nil {
				return nil, e
			}
			return parseRSS(b, "Anthropic news", "Anthropic")
		}
	}
	ch := make(chan FeedResult, len(jobs))
	var wg sync.WaitGroup
	for n, f := range jobs {
		wg.Add(1)
		go func(n string, f func() ([]Event, error)) {
			defer wg.Done()
			items, e := f()
			ch <- FeedResult{n, items, e}
		}(n, f)
	}
	wg.Wait()
	close(ch)
	out := []FeedResult{}
	for r := range ch {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Upgrade saved news from v1.0/v1.0.1 without replaying already seen articles.
// Keep the canonical record if it exists; otherwise migrate a cached record.
func (s *State) migrateNews(feed string) {
	for id, e := range s.Events {
		if e.Kind != "Company news" || e.Feed != feed || !validURL(e.URL) {
			continue
		}
		canonical := newsID(e.Feed, e.URL)
		if id == canonical {
			continue
		}
		e.ID = canonical
		if existing, ok := s.Events[canonical]; !ok || existing.Date.Before(e.Date) {
			s.Events[canonical] = e
		}
		s.Seen[canonical] = s.Events[canonical].fingerprint()
		delete(s.Events, id)
		delete(s.Seen, id)
	}
}

func (s *State) apply(r FeedResult, c Config, now time.Time) []Event {
	if r.Err != nil {
		return nil
	}
	alerts := []Event{}
	s.Last[r.Name] = now
	// Migrate only the relevant feed, and process each identity once per poll.
	for _, e := range r.Events {
		if e.Kind == "Company news" {
			s.migrateNews(r.Name)
			break
		}
	}
	processed := make(map[string]bool, len(r.Events))
	for _, e := range r.Events {
		if e.Kind == "Company news" && validURL(e.URL) {
			e.ID = newsID(e.Feed, e.URL)
		}
		if processed[e.ID] {
			continue
		}
		processed[e.ID] = true
		old, exists := s.Seen[e.ID]
		fp := e.fingerprint()
		// Headline edits are not new articles. Reset and schedule edits still
		// matter, for example when a banked reset expiry changes.
		changed := !exists || (e.Kind != "Company news" && old != fp)
		if s.Initialized[r.Name] && changed && e.enabled(c) {
			alerts = append(alerts, e)
		}
		if e.Feed == "Schedule" && exists {
			e.Date = s.Events[e.ID].Date
			if e.Date.IsZero() {
				e.Date = now
			}
		}
		s.Seen[e.ID] = fp
		s.Events[e.ID] = e
	}
	if r.Name == "Schedule" {
		s.Schedule = ""
		if len(r.Events) > 0 {
			s.Schedule = r.Events[0].ID
		}
	}
	s.Initialized[r.Name] = true
	return alerts
}
func (s *State) reminders(c Config, now time.Time) []Event {
	var out []Event
	if !c.Banked {
		return out
	}
	for _, e := range s.Events {
		if e.Kind != "Banked reset" || e.Expiry.IsZero() {
			continue
		}
		left := e.Expiry.Sub(now)
		if left <= 0 || left > 24*time.Hour {
			continue
		}
		for _, h := range []int{1, 24} {
			if left > time.Duration(h)*time.Hour {
				continue
			}
			id := fmt.Sprintf("expiry:%s:%d:%s", e.ID, h, e.Expiry.UTC().Format(time.RFC3339))
			if _, ok := s.Seen[id]; ok {
				break
			}
			s.Seen[id] = "sent"
			if h == 1 {
				s.Seen[fmt.Sprintf("expiry:%s:%d:%s", e.ID, 24, e.Expiry.UTC().Format(time.RFC3339))] = "sent"
			}
			out = append(out, Event{Provider: e.Provider, Kind: "Banked expiry reminder", Text: fmt.Sprintf("A publicly announced banked reset expires %s. Check whether you still have it.", e.Expiry.Local().Format("2 Jan 15:04 MST")), URL: e.URL})
			break
		}
	}
	return out
}

var topicRE = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func validatePush(c Config) error {
	if !validURL(c.Server) || !topicRE.MatchString(c.Topic) {
		return errors.New("Enter a valid HTTP(S) ntfy server and topic (letters, numbers, _ or -; max 64).")
	}
	u, _ := url.Parse(c.Server)
	if u.RawQuery != "" || u.Fragment != "" {
		return errors.New("ntfy server must not contain query or fragment")
	}
	return nil
}
func sendPush(c Config, title, body, link string) error {
	if e := validatePush(c); e != nil {
		return e
	}
	m := map[string]any{"topic": c.Topic, "title": title, "message": body, "priority": 4}
	if validURL(link) {
		m["click"] = link
	}
	b, _ := json.Marshal(m)
	r, e := http.NewRequest("POST", strings.TrimRight(c.Server, "/")+"/", bytes.NewReader(b))
	if e != nil {
		return e
	}
	r.Header.Set("Content-Type", "application/json")
	resp, e := client.Do(r)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy HTTP %d", resp.StatusCode)
	}
	return nil
}
