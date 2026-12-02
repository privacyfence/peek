package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/privacyfence/peek/internal/models"
)

const (
	peopleMinQuery = 2
	peopleMaxQuery = 100
	peopleMax      = 8
)

// handleDashboardPeople suggests existing accounts for the Access dialog's
// share box. Any signed-in account may call it.
func (s *Server) handleDashboardPeople(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		jsonError(w, http.StatusForbidden, "same-origin requests only")
		return
	}
	a, ok := s.webAuth(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if !s.suggestLimiter.allow(fmt.Sprintf("account:%d", a.ID)) {
		rateLimitError(w, r)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if n := len([]rune(q)); n < peopleMinQuery || n > peopleMaxQuery {
		jsonOK(w, map[string]any{"people": []models.AccountSuggestion{}})
		return
	}
	people, err := s.peopleFor(r.Context(), a, q)
	if err != nil {
		slog.Error("people suggest failed", "err", err)
		jsonError(w, http.StatusInternalServerError, "db error")
		return
	}
	jsonOK(w, map[string]any{"people": people})
}

// peopleFor returns up to peopleMax active accounts in the allowed email
// domain that match q, never the caller.
func (s *Server) peopleFor(ctx context.Context, caller *models.Account, q string) ([]models.AccountSuggestion, error) {
	found, err := s.store.SuggestAccounts(ctx, q, s.allowedEmailDomain(ctx), peopleMax+1)
	if err != nil {
		return nil, err
	}
	out := make([]models.AccountSuggestion, 0, peopleMax)
	for _, p := range found {
		if strings.EqualFold(p.Email, caller.Email) {
			continue
		}
		if len(out) == peopleMax {
			break
		}
		out = append(out, p)
	}
	return out, nil
}
