package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/privacyfence/peek/internal/models"
)

func peopleGet(t *testing.T, s *Server, accountID int64, q string, opts ...func(*http.Request)) (int, http.Header, string) {
	t.Helper()
	all := append([]func(*http.Request){asSession(s, accountID)}, opts...)
	rec := doRequest(t, s, http.MethodGet, "/dashboard/people?q="+q, nil, all...)
	return rec.Code, rec.Header(), rec.Body.String()
}

func peopleEmails(t *testing.T, body string) []string {
	t.Helper()
	var out struct {
		People []models.AccountSuggestion `json:"people"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	if out.People == nil {
		t.Fatalf("people is null: %s", body)
	}
	var emails []string
	for _, p := range out.People {
		emails = append(emails, p.Email)
	}
	return emails
}

func newPeopleAccount(t *testing.T, s *Server, email, name string) *models.Account {
	t.Helper()
	a, err := s.store.CreateAccount(context.Background(), email, name, false)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestDashboardPeopleSignedOut(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	rec := doRequest(t, s, http.MethodGet, "/dashboard/people?q=ab", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("cache-control = %q", rec.Header().Get("Cache-Control"))
	}
}

func TestDashboardPeopleSecFetchSite(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	me := newPeopleAccount(t, s, "me@example.test", "Me")
	newPeopleAccount(t, s, "zed@example.test", "Zed")
	set := func(v string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", v) }
	}
	if code, _, _ := peopleGet(t, s, me.ID, "zed", set("cross-site")); code != http.StatusForbidden {
		t.Fatalf("cross-site status = %d", code)
	}
	code, hdr, body := peopleGet(t, s, me.ID, "zed", set("same-origin"))
	if code != http.StatusOK || hdr.Get("Cache-Control") != "no-store" {
		t.Fatalf("same-origin status = %d, cc = %q", code, hdr.Get("Cache-Control"))
	}
	if got := peopleEmails(t, body); len(got) != 1 || got[0] != "zed@example.test" {
		t.Fatalf("emails = %v", got)
	}
	if !strings.Contains(body, `"email"`) || !strings.Contains(body, `"name"`) {
		t.Fatalf("body keys = %s", body)
	}
}

func TestDashboardPeopleQueryLength(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	me := newPeopleAccount(t, s, "me@example.test", "Me")
	newPeopleAccount(t, s, "zed@example.test", "Zed")
	for name, q := range map[string]string{"short": "z", "long": strings.Repeat("z", 101)} {
		t.Run(name, func(t *testing.T) {
			code, _, body := peopleGet(t, s, me.ID, q)
			if code != http.StatusOK || strings.TrimSpace(body) != `{"people":[]}` {
				t.Fatalf("status = %d, body = %s", code, body)
			}
		})
	}
}

func TestDashboardPeopleMatchesNameAndEmail(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	me := newPeopleAccount(t, s, "me@example.test", "Me")
	newPeopleAccount(t, s, "zed@example.test", "Quentin Tarantino")
	for name, q := range map[string]string{"email": "ZED", "name": "tarant"} {
		t.Run(name, func(t *testing.T) {
			_, _, body := peopleGet(t, s, me.ID, q)
			if got := peopleEmails(t, body); len(got) != 1 || got[0] != "zed@example.test" {
				t.Fatalf("emails = %v", got)
			}
		})
	}
	t.Run("no match is an empty array", func(t *testing.T) {
		_, _, body := peopleGet(t, s, me.ID, "nobody")
		if got := peopleEmails(t, body); len(got) != 0 {
			t.Fatalf("emails = %v", got)
		}
	})
}

func TestDashboardPeopleExcludesCaller(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	me := newPeopleAccount(t, s, "Match.Me@example.test", "Match")
	newPeopleAccount(t, s, "match.other@example.test", "Match")
	_, _, body := peopleGet(t, s, me.ID, "match")
	if got := peopleEmails(t, body); len(got) != 1 || got[0] != "match.other@example.test" {
		t.Fatalf("emails = %v", got)
	}
}

func TestDashboardPeopleCapsAtEight(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	me := newPeopleAccount(t, s, "me@example.test", "Me")
	for i := 0; i < 12; i++ {
		newPeopleAccount(t, s, fmt.Sprintf("team%02d@example.test", i), "Team")
	}
	_, _, body := peopleGet(t, s, me.ID, "team")
	got := peopleEmails(t, body)
	if len(got) != 8 || got[0] != "team00@example.test" {
		t.Fatalf("emails = %v", got)
	}
}

func TestDashboardPeopleHonoursAllowedDomain(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	me := newPeopleAccount(t, s, "me@example.test", "Me")
	newPeopleAccount(t, s, "in@example.test", "Team")
	newPeopleAccount(t, s, "out@elsewhere.test", "Team")
	setAllowedDomainForTest(t, s, "example.test")
	_, _, body := peopleGet(t, s, me.ID, "team")
	if got := peopleEmails(t, body); len(got) != 1 || got[0] != "in@example.test" {
		t.Fatalf("emails = %v", got)
	}
}

func TestDashboardPeopleRateLimitPerAccount(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	a := newPeopleAccount(t, s, "a@example.test", "A")
	b := newPeopleAccount(t, s, "b@example.test", "B")
	json := func(r *http.Request) { r.Header.Set("Accept", "application/json") }
	for i := 0; i < 120; i++ {
		if code, _, _ := peopleGet(t, s, a.ID, "x", json); code != http.StatusOK {
			t.Fatalf("request %d status = %d", i+1, code)
		}
	}
	code, hdr, body := peopleGet(t, s, a.ID, "x", json)
	if code != http.StatusTooManyRequests || !strings.Contains(body, `"error"`) || hdr.Get("Cache-Control") != "no-store" {
		t.Fatalf("status = %d, cc = %q, body = %s", code, hdr.Get("Cache-Control"), body)
	}
	if code, _, _ := peopleGet(t, s, b.ID, "x", json); code != http.StatusOK {
		t.Fatalf("second account status = %d", code)
	}
}

func TestDashboardPeopleForReturnsStoreError(t *testing.T) {
	s, _ := newHandlerTestServer(t)
	me := newPeopleAccount(t, s, "me@example.test", "Me")
	_ = s.store.Close()
	if _, err := s.peopleFor(context.Background(), me, "me"); err == nil {
		t.Fatal("expected error from closed store")
	}
}
