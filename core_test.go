package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCodex(t *testing.T) {
	b := []byte(`{"data":[{"id":"1","reset_type":"regular","announced_at":"2026-12-02T04:44:12.000Z","text":"done","source":{"url":"https://x.com/a/status/1"}},{"id":"2","reset_type":"banked","announced_at":"2026-11-26T07:26:16.000Z","text":"banked"}],"pagination":{"has_more":true,"next_cursor":"abc"}}`)
	e, c, err := parseCodex(b)
	if err != nil || len(e) != 2 || c != "abc" || e[0].Kind != "Usage reset" || e[1].Kind != "Banked reset" {
		t.Fatalf("%+v %q %v", e, c, err)
	}
}
func TestClaude(t *testing.T) {
	b := []byte(`{"providers":{"claude":{"events":[{"id":"1","date":"2026-11-10T01:00:00Z","kind":"reset","resetType":"banked","scope":"Pro","note":"credit","url":"https://x.com/a/status/1","usableUntil":"2026-12-10T22:00:00Z"},{"id":"2","date":"2026-11-11T01:00:00Z","kind":"policy","note":"new limit"}]},"codex":{"events":[]}}}`)
	e, err := parseClaude(b)
	if err != nil || len(e) != 2 || e[0].Kind != "Banked reset" || e[0].Expiry.IsZero() || e[1].Kind != "Limit change" {
		t.Fatalf("%+v %v", e, err)
	}
}
func TestRSS(t *testing.T) {
	e, err := parseRSS([]byte(`<rss><channel><item><title>New &amp; better</title><link>https://example.org/news</link><pubDate>Tue, 01 Dec 2026 22:45:14 +0000</pubDate></item></channel></rss>`), "news", "OpenAI")
	if err != nil || len(e) != 1 || e[0].Text != "New & better" {
		t.Fatalf("%+v %v", e, err)
	}
}
func TestSchedule(t *testing.T) {
	a := `<h1>Codex Resets</h1><h2><span>Reset scheduled</span></h2><p>Within about 18 hours By Thu, Dec 3, 08:00 UTC</p><a href="https://x.com/a/status/1">View announcement</a><h2>History</h2>`
	e, err := parseSchedule([]byte(a))
	if err != nil || len(e) != 1 || e[0].Text != "Reset scheduled - By Thu, Dec 3, 08:00 UTC" {
		t.Fatalf("%+v %v", e, err)
	}
	e, err = parseSchedule([]byte(`<h1>Codex Resets</h1><h2>History</h2>`))
	if err != nil || len(e) != 0 {
		t.Fatal(e, err)
	}
}
func TestDedup(t *testing.T) {
	s := newState()
	c := defaults()
	now := time.Now()
	e := Event{ID: "1", Feed: "Codex", Kind: "Usage reset", Text: "one"}
	r := FeedResult{Name: "Codex", Events: []Event{e}}
	if len(s.apply(r, c, now)) != 0 {
		t.Fatal("first sync must be quiet")
	}
	if len(s.apply(r, c, now)) != 0 {
		t.Fatal("duplicate")
	}
	e.Text = "edited"
	r.Events[0] = e
	if len(s.apply(r, c, now)) != 1 {
		t.Fatal("edit missed")
	}
	r.Events = append(r.Events, Event{ID: "2", Feed: "Codex", Kind: "Banked reset"})
	if len(s.apply(r, c, now)) != 1 {
		t.Fatal("new event missed")
	}
	if len(s.apply(r, c, now)) != 0 {
		t.Fatal("repeat")
	}
}
func TestExpiry(t *testing.T) {
	s := newState()
	c := defaults()
	now := time.Now()
	s.Events["x"] = Event{ID: "x", Kind: "Banked reset", Expiry: now.Add(23 * time.Hour)}
	if len(s.reminders(c, now)) != 1 || len(s.reminders(c, now)) != 0 || len(s.reminders(c, now.Add(22*time.Hour+time.Minute))) != 1 || len(s.reminders(c, now.Add(22*time.Hour+time.Minute))) != 0 {
		t.Fatal("incorrect expiry reminder dedup")
	}
}
func TestNtfy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		err := json.NewDecoder(r.Body).Decode(&p)
		if err != nil || r.Method != "POST" || p["topic"] != "test" || p["click"] != "https://example.org" {
			t.Errorf("bad request %+v %v", p, err)
		}
		w.WriteHeader(200)
	}))
	defer server.Close()
	c := defaults()
	c.Server = server.URL
	c.Topic = "test"
	if e := sendPush(c, "Title", "Body", "https://example.org"); e != nil {
		t.Fatal(e)
	}
}

func TestNewsHeadlineAndLinkChanges(t *testing.T) {
	s := newState()
	c := defaults()
	now := time.Now()
	feed := "OpenAI news"
	e := Event{Feed: feed, Provider: "OpenAI", Kind: "Company news", Text: "Retell uses OpenAI models to help power 100M monthly calls", URL: "https://openai.com/index/retell-ai/"}
	// Start with an initialized but empty feed so the next article is new.
	s.apply(FeedResult{Name: feed}, c, now)
	apply := func(events ...Event) []Event { return s.apply(FeedResult{Name: feed, Events: events}, c, now) }
	variant := e
	variant.URL = "http://www.openai.com/index/retell-ai?utm_source=rss&fbclid=test#top"
	variant.Text = "Retell uses OpenAI models to help power 100 million monthly calls"
	if a := apply(e, variant); len(a) != 1 {
		t.Fatalf("expected one alert, got %d", len(a))
	}
	for i := 0; i < 5; i++ {
		if a := apply(variant, e); len(a) != 0 {
			t.Fatal("repeated edited article", a)
		}
		if a := apply(e); len(a) != 0 {
			t.Fatal("repeated original article", a)
		}
	}
	if len(s.Events) != 1 {
		t.Fatal("duplicate article in history", s.Events)
	}
	another := e
	another.URL = "https://openai.com/index/another-article/"
	if a := apply(another); len(a) != 1 {
		t.Fatal("new article suppressed", a)
	}
}

func TestNewsLegacyMigrationAndRestart(t *testing.T) {
	s := newState()
	c := defaults()
	now := time.Now()
	feed := "OpenAI news"
	old := Event{Feed: feed, Provider: "OpenAI", Kind: "Company news", Text: "Old headline", URL: "https://openai.com/index/retell-ai/?utm_medium=rss"}
	old.ID = feed + ":" + digest(old.URL) // identity used in v1.0.1
	s.Events[old.ID] = old
	s.Seen[old.ID] = old.fingerprint()
	s.Initialized[feed] = true
	updated := old
	updated.URL = "https://openai.com/index/retell-ai"
	updated.Text = "Edited headline"
	updated.ID = newsID(feed, updated.URL)
	r := FeedResult{Name: feed, Events: []Event{updated}}
	if a := s.apply(r, c, now); len(a) != 0 {
		t.Fatal("legacy article replayed", a)
	}
	if len(s.Events) != 1 || s.Events[updated.ID].Text != updated.Text {
		t.Fatal("history was not migrated", s.Events)
	}
	if _, ok := s.Seen[old.ID]; ok {
		t.Fatal("legacy ID retained")
	}
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if err := save("state.json", s); err != nil {
		t.Fatal(err)
	}
	// Exercise replacement of the existing file too.
	if err := save("state.json", s); err != nil {
		t.Fatal(err)
	}
	restored := newState()
	load("state.json", &restored)
	if a := restored.apply(r, c, now); len(a) != 0 {
		t.Fatal("news replayed after restart", a)
	}
}

func TestDuplicateResetRows(t *testing.T) {
	s := newState()
	c := defaults()
	now := time.Now()
	s.apply(FeedResult{Name: "Codex"}, c, now)
	e := Event{ID: "codex:one", Feed: "Codex", Kind: "Usage reset", Text: "New reset"}
	r := FeedResult{Name: "Codex", Events: []Event{e, e}}
	if a := s.apply(r, c, now); len(a) != 1 {
		t.Fatal("duplicate reset alerts", a)
	}
	if a := s.apply(r, c, now); len(a) != 0 {
		t.Fatal("repeat reset alerts", a)
	}
}

func TestNewsIDPreservesMeaningfulQuery(t *testing.T) {
	if newsID("feed", "https://example.org/article?id=1&utm_source=rss") == newsID("feed", "https://example.org/article?id=2") {
		t.Fatal("different articles merged")
	}
}
